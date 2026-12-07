// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package sync

import (
	"context"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestTokenKeyring(t *testing.T) {
	keyring.MockInit() // never touch the real OS keyring in tests
	t.Cleanup(DisableGHFallbackForTest())

	if HasToken() {
		t.Fatal("expected no token before SetToken")
	}
	if _, err := GetToken(context.Background()); err != ErrNoToken {
		t.Fatalf("GetToken before set: %v", err)
	}
	if err := SetToken("ghp_fake123"); err != nil {
		t.Fatal(err)
	}
	if !HasToken() {
		t.Fatal("expected a token after SetToken")
	}
	tok, err := GetToken(context.Background())
	if err != nil || tok != "ghp_fake123" {
		t.Fatalf("GetToken = %q, %v", tok, err)
	}
	if err := ClearToken(); err != nil {
		t.Fatal(err)
	}
	if HasToken() {
		t.Fatal("expected no token after ClearToken")
	}
	// clearing an already-clear token is not an error.
	if err := ClearToken(); err != nil {
		t.Fatalf("ClearToken on empty: %v", err)
	}
}
