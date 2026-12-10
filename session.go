package main

import (
	"context"
	"strings"
)

type accountKey struct{}

// sessions maps bearer tokens to account IDs. A real service would look
// these up in a session store.
var sessions = map[string]string{
	"tok_acme":    "acct_acme",
	"tok_initech": "acct_initech",
}

func sessionAccount(header string) (string, bool) {
	token, ok := strings.CutPrefix(header, "Bearer ")
	if !ok {
		return "", false
	}
	acct, ok := sessions[token]
	return acct, ok
}

func withAccount(ctx context.Context, acct string) context.Context {
	return context.WithValue(ctx, accountKey{}, acct)
}

func accountFrom(ctx context.Context) string {
	acct, _ := ctx.Value(accountKey{}).(string)
	return acct
}
