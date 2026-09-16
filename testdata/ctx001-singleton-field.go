package testdata

import "context"

// Client is assigned onto a package-level singleton's field rather than
// directly into a bare var — still a global, still long-lived.
type Client struct {
	ctx context.Context
}

type appState struct {
	client *Client
}

var app appState

func Configure(ctx context.Context) {
	app.client = &Client{ctx: ctx}
}
