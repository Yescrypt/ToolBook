// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
)

// This file is the only place where ToolBook fetches something from a URL the
// user typed (an icon image, once, on request). The fetch is locked down so it
// cannot be used to reach machines inside the user's network (SSRF):
// https only, the connection itself refuses non-public addresses (checked on
// the resolved IP at dial time, so DNS tricks and redirects cannot bypass it),
// no proxy, few redirects, short timeouts and a hard size cap.

const (
	maxIconURLLen   = 2048
	maxIconRedirect = 3
)

var cgnat = netip.MustParsePrefix("100.64.0.0/10")

// blockedIP reports whether ip is not a plain public internet address.
func blockedIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	return !ip.IsValid() || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsInterfaceLocalMulticast() || ip.IsMulticast() ||
		ip.IsUnspecified() || cgnat.Contains(ip)
}

// parseIconURL validates the user-supplied address before any network I/O.
func parseIconURL(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > maxIconURLLen {
		return nil, errors.New("enter an image address (https://…)")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return nil, errors.New("not a valid address")
	}
	if u.Scheme != "https" {
		return nil, errors.New("only https:// addresses are allowed")
	}
	if u.User != nil {
		return nil, errors.New("addresses with a username or password are not allowed")
	}
	return u, nil
}

// newIconClient builds the locked-down HTTP client described above.
func newIconClient() *http.Client {
	dialer := &net.Dialer{
		Timeout: 5 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			ip, err := netip.ParseAddr(host)
			if err != nil || blockedIP(ip) {
				return errors.New("address is not a public internet host")
			}
			return nil
		},
	}
	return &http.Client{
		Timeout: 12 * time.Second,
		Transport: &http.Transport{
			Proxy:                 nil, // never route through an environment proxy: it would bypass the dial check
			DialContext:           dialer.DialContext,
			TLSHandshakeTimeout:   5 * time.Second,
			ResponseHeaderTimeout: 8 * time.Second,
			DisableKeepAlives:     true,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxIconRedirect {
				return errors.New("too many redirects")
			}
			if req.URL.Scheme != "https" {
				return errors.New("redirect to a non-https address refused")
			}
			return nil
		},
	}
}

// fetchIcon downloads at most maxIconUpload bytes from the address.
func fetchIcon(ctx context.Context, client *http.Client, u *url.URL) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "ToolBook")
	req.Header.Set("Accept", "image/png,image/webp,image/svg+xml,image/jpeg,image/gif,*/*;q=0.5")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("could not download the image: %w", unwrapURLError(err))
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the server answered %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxIconUpload+1))
	if err != nil {
		return nil, errors.New("the download was interrupted")
	}
	if len(data) > maxIconUpload {
		return nil, errors.New("the image is larger than 256 KB")
	}
	return data, nil
}

func unwrapURLError(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}
