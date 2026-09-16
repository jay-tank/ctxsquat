package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
)

// contextDeriveFuncs are context package constructors that create a child
// context carrying forward whatever ancestor state (values, deadline,
// cancellation) the parent already accumulated.
var contextDeriveFuncs = map[string]bool{
	"WithValue": true, "WithCancel": true, "WithTimeout": true, "WithDeadline": true,
}

// ctxField is one context.Context-typed field found on a struct type.
type ctxField struct {
	StructName string
	FieldName  string
	Line       int
}

// CheckGoFile scans one Go source file for struct fields of type
// context.Context whose enclosing struct instance shows evidence of
// outliving the request/operation that created the context. See
// DETAILS.md for why this is a narrower, evidence-based signal than "any
// struct field of type context.Context" (which go vet's containedctx-style
// checks already cover, at a much higher false-positive cost for
// legitimately short-lived helper structs).
func CheckGoFile(path string, ignores IgnoreSet) ([]Finding, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	lines := strings.Split(string(src), "\n")

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, 0)
	if err != nil {
		// A file that doesn't parse as Go is skipped rather than failing the
		// whole run — best-effort static scanning, not a Go compiler.
		return nil, nil
	}

	contextPkgName := importedName(f, "context")
	if contextPkgName == "" {
		return nil, nil
	}

	fields := findContextFields(f, fset, contextPkgName)
	if len(fields) == 0 {
		return nil, nil
	}
	byStruct := map[string][]ctxField{}
	for _, cf := range fields {
		byStruct[cf.StructName] = append(byStruct[cf.StructName], cf)
	}

	globalVars := findGlobalVarNames(f)
	evidence := findOutlivesEvidence(f, byStruct, globalVars)
	derives := findDerivedContextCalls(f, byStruct, contextPkgName)

	var findings []Finding
	for structName, cfs := range byStruct {
		ev, ok := evidence[structName]
		if !ok {
			continue
		}
		for _, cf := range cfs {
			line := cf.Line
			lineText := ""
			if line-1 >= 0 && line-1 < len(lines) {
				lineText = lines[line-1]
			}
			if HasInlineIgnore(lineText) || ignores.Ignored(path, line) {
				continue
			}

			msg := fmt.Sprintf(
				"struct %q stores a context.Context in field %q, and %s — the stored context (and its Done()/deadline) will silently keep reflecting whichever operation first created it, not whatever operation is running when this struct is next used",
				structName, cf.FieldName, ev,
			)
			if derives[structName] {
				msg += fmt.Sprintf("; %s also derives new contexts (context.With*) from this stale field, so each derived context accumulates ancestor state from an operation that may already be finished or canceled", structName)
			}

			findings = append(findings, Finding{
				Code:     "CTX001",
				Severity: Blocker,
				File:     path,
				Line:     line,
				Object:   fmt.Sprintf("type %s struct field %s", structName, cf.FieldName),
				Message:  msg,
			})
		}
	}

	sortFindings(findings)
	return findings, nil
}

// importedName returns the local name a file uses to refer to importPath
// ("" if it isn't imported at all). It honors explicit import aliases.
func importedName(f *ast.File, importPath string) string {
	for _, imp := range f.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		if path != importPath {
			continue
		}
		if imp.Name != nil {
			if imp.Name.Name == "_" || imp.Name.Name == "." {
				return "" // dot/blank imports aren't handled
			}
			return imp.Name.Name
		}
		return importPath // default local name equals the last path element
	}
	return ""
}

// findContextFields returns every struct field (named or embedded) typed
// exactly <contextPkgName>.Context, across every top-level type declaration
// in the file.
func findContextFields(f *ast.File, fset *token.FileSet, contextPkgName string) []ctxField {
	var out []ctxField
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok || st.Fields == nil {
				continue
			}
			for _, field := range st.Fields.List {
				if !isContextType(field.Type, contextPkgName) {
					continue
				}
				line := fset.Position(field.Pos()).Line
				if len(field.Names) == 0 {
					// Embedded `context.Context` field — the field name Go
					// gives it is the type's own name, "Context".
					out = append(out, ctxField{StructName: ts.Name.Name, FieldName: "Context", Line: line})
					continue
				}
				for _, n := range field.Names {
					out = append(out, ctxField{StructName: ts.Name.Name, FieldName: n.Name, Line: line})
				}
			}
		}
	}
	return out
}

// isContextType reports whether e is the selector expression
// <contextPkgName>.Context.
func isContextType(e ast.Expr, contextPkgName string) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Context" {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == contextPkgName
}

// findGlobalVarNames returns the set of identifiers declared as
// package-level `var`s (not `const`, not function-local).
func findGlobalVarNames(f *ast.File) map[string]bool {
	names := map[string]bool{}
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, n := range vs.Names {
				names[n.Name] = true
			}
		}
	}
	return names
}

// findOutlivesEvidence looks for the concrete patterns that mark a
// struct-with-a-context instance as long-lived rather than a short-lived,
// per-request helper:
//
//   - it is itself declared as a package-level `var` (a singleton by
//     construction), with or without an initializer;
//   - an instance of it is assigned into a package-level identifier
//     anywhere in the file (covers the common `var svc *Service` at
//     package scope + `svc = &Service{...}` inside `init`/a constructor
//     called once at startup);
//   - an instance of it is assigned into a package-level map/slice
//     (a cache or registry keyed by request/tenant/connection id — the
//     struct outlives the single operation that populated that entry).
//
// It deliberately does NOT flag a struct built and used only inside a
// single function's local variables — that's the short-lived,
// legitimate-helper shape this tool is designed to leave alone.
func findOutlivesEvidence(f *ast.File, byStruct map[string][]ctxField, globalVars map[string]bool) map[string]string {
	evidence := map[string]string{}

	// Pass 1: package-level `var` declarations of a tracked struct type
	// (by name or by pointer), with or without a composite-literal value.
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			if name := structNameFromTypeExpr(vs.Type); name != "" {
				if _, tracked := byStruct[name]; tracked {
					recordEvidence(evidence, name, "it is declared as a package-level var (a singleton by construction)")
				}
			}
			for _, val := range vs.Values {
				if name := structNameFromCompositeValue(val); name != "" {
					if _, tracked := byStruct[name]; tracked {
						recordEvidence(evidence, name, "it is declared as a package-level var (a singleton by construction)")
					}
				}
			}
		}
	}

	// Pass 2: any assignment anywhere in the file whose left-hand side
	// resolves to a package-level identifier (directly, or through an
	// index into a package-level map/slice), and whose right-hand side
	// constructs a tracked struct.
	ast.Inspect(f, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || len(as.Lhs) != len(as.Rhs) {
			return true
		}
		for i, rhs := range as.Rhs {
			name := structNameFromCompositeValue(rhs)
			if name == "" {
				continue
			}
			if _, tracked := byStruct[name]; !tracked {
				continue
			}
			switch lhs := as.Lhs[i].(type) {
			case *ast.Ident:
				if globalVars[lhs.Name] {
					recordEvidence(evidence, name, fmt.Sprintf("an instance is assigned into package-level var %q", lhs.Name))
				}
			case *ast.IndexExpr:
				if base, ok := lhs.X.(*ast.Ident); ok && globalVars[base.Name] {
					recordEvidence(evidence, name, fmt.Sprintf("an instance is stored into package-level map/registry %q, keyed per request/tenant/connection — each cached entry outlives the operation that created it", base.Name))
				}
			case *ast.SelectorExpr:
				if base, ok := lhs.X.(*ast.Ident); ok && globalVars[base.Name] {
					recordEvidence(evidence, name, fmt.Sprintf("an instance is assigned onto package-level singleton %q", base.Name))
				}
			}
		}
		return true
	})

	return evidence
}

func recordEvidence(evidence map[string]string, structName, reason string) {
	if _, exists := evidence[structName]; exists {
		return
	}
	evidence[structName] = reason
}

// structNameFromTypeExpr returns the local struct type name named by e,
// unwrapping a single pointer indirection ("*Service" -> "Service").
func structNameFromTypeExpr(e ast.Expr) string {
	if e == nil {
		return ""
	}
	if star, ok := e.(*ast.StarExpr); ok {
		e = star.X
	}
	if id, ok := e.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// structNameFromCompositeValue returns the local struct type name of a
// composite literal expression, unwrapping a single leading "&".
func structNameFromCompositeValue(e ast.Expr) string {
	if e == nil {
		return ""
	}
	if unary, ok := e.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		e = unary.X
	}
	cl, ok := e.(*ast.CompositeLit)
	if !ok {
		return ""
	}
	id, ok := cl.Type.(*ast.Ident)
	if !ok {
		return ""
	}
	return id.Name
}

// findDerivedContextCalls reports, per tracked struct, whether a method
// with that struct as its receiver calls context.With{Value,Cancel,
// Timeout,Deadline} passing the struct's own stored context field as the
// parent — the "derived contexts accumulate stale ancestor state" half of
// the bug this tool targets.
func findDerivedContextCalls(f *ast.File, byStruct map[string][]ctxField, contextPkgName string) map[string]bool {
	fieldsByStruct := map[string]map[string]bool{}
	for structName, cfs := range byStruct {
		set := map[string]bool{}
		for _, cf := range cfs {
			set[cf.FieldName] = true
		}
		fieldsByStruct[structName] = set
	}

	derives := map[string]bool{}
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Recv == nil || len(fd.Recv.List) != 1 || fd.Body == nil {
			continue
		}
		recvField := fd.Recv.List[0]
		structName := structNameFromTypeExpr(recvField.Type)
		fieldSet, tracked := fieldsByStruct[structName]
		if !tracked || len(recvField.Names) == 0 {
			continue
		}
		recvName := recvField.Names[0].Name

		ast.Inspect(fd.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || !contextDeriveFuncs[sel.Sel.Name] {
				return true
			}
			pkgID, ok := sel.X.(*ast.Ident)
			if !ok || pkgID.Name != contextPkgName {
				return true
			}
			if len(call.Args) == 0 {
				return true
			}
			argSel, ok := call.Args[0].(*ast.SelectorExpr)
			if !ok {
				return true
			}
			argRecv, ok := argSel.X.(*ast.Ident)
			if !ok || argRecv.Name != recvName {
				return true
			}
			if fieldSet[argSel.Sel.Name] {
				derives[structName] = true
			}
			return true
		})
	}
	return derives
}
