// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api

import (
	"context"
	"net/netip"
	"testing"
)

func TestBlockedIP(t *testing.T) {
	for ip, want := range map[string]bool{
		"127.0.0.1": true, "10.1.2.3": true, "192.168.0.5": true, "172.16.0.1": true,
		"169.254.169.254": true, "100.64.0.1": true, "0.0.0.0": true, "::1": true,
		"fd00::1": true, "fe80::1": true, "::ffff:127.0.0.1": true, "224.0.0.1": true,
		"8.8.8.8": false, "93.184.216.34": false, "2606:4700:4700::1111": false,
	} {
		if got := blockedIP(netip.MustParseAddr(ip)); got != want {
			t.Errorf("blockedIP(%s) = %v, want %v", ip, got, want)
		}
	}
}

func TestParseIconURL(t *testing.T) {
	for raw, ok := range map[string]bool{
		"https://example.com/logo.png":      true,
		"https://example.com:443/logo.png":  true,
		"  https://example.com/a.svg  ":     true,
		"http://example.com/logo.png":       false,
		"https://example.com:8443/logo.png": true,
		"https://user:pw@example.com/x.png": false,
		"ftp://example.com/x.png":           false,
		"file:///etc/passwd":                false,
		"javascript:alert(1)":               false,
		"":                                  false,
		"https://":                          false,
	} {
		_, err := parseIconURL(raw)
		if (err == nil) != ok {
			t.Errorf("parseIconURL(%q) err=%v, want ok=%v", raw, err, ok)
		}
	}
}

func TestDefaultClientRefusesLoopbackAndPrivateHosts(t *testing.T) {
	u, _ := parseIconURL("https://127.0.0.1/logo.png")
	if _, err := fetchIcon(context.Background(), newIconClient(), u); err == nil {
		t.Fatal("the default client must not connect to loopback")
	}
	u, _ = parseIconURL("https://192.168.1.1/logo.png")
	if _, err := fetchIcon(context.Background(), newIconClient(), u); err == nil {
		t.Fatal("the default client must not connect to private addresses")
	}
}
