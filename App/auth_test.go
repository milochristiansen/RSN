package main

import (
	"testing"
)

func TestAuthContextIsNotCanceled(t *testing.T) {
	if err := AuthData.Context.Err(); err != nil {
		t.Fatalf("AuthData.Context is already done: %v", err)
	}
	if _, ok := AuthData.Context.Deadline(); ok {
		t.Fatal("AuthData.Context must not have a deadline; go-oidc keeps it for later JWKS fetches")
	}
}
