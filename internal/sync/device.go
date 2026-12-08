// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package sync

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// ClientID is the public client id of ToolBook's GitHub OAuth App (device
// flow enabled). It is not a secret. The release build may override it with
// -ldflags "-X .../sync.ClientID=…"; TOOLBOOK_GITHUB_CLIENT_ID overrides both
// (dev, or a fork that registers its own app).
var ClientID = "Ov23liB85F56wTJNbvPc"

// deviceScope: repo = create the private backup repo, fork and open a PR;
// workflow = sync a fork whose upstream changed .github/workflows (GitHub
// refuses that to an OAuth token without it).
const deviceScope = "repo workflow"

// deviceBase is github.com (device-flow endpoints are not on the API host);
// tests point it at an httptest server.
var deviceBase = "https://github.com"

// LoginConfigured reports whether "Connect GitHub" can work in this build.
func LoginConfigured() bool { return clientID() != "" }

func clientID() string {
	if v := strings.TrimSpace(os.Getenv("TOOLBOOK_GITHUB_CLIENT_ID")); v != "" {
		return v
	}
	return ClientID
}

// DeviceCode is what the user sees: a short code to type at VerificationURI.
type DeviceCode struct {
	UserCode        string    `json:"user_code"`
	VerificationURI string    `json:"verification_uri"`
	ExpiresAt       time.Time `json:"expires_at"`

	deviceCode string
	interval   time.Duration
}

func postForm(ctx context.Context, path string, form url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, deviceBase+path, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "ToolBook-sync")
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return fmt.Errorf("github login: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("github login: %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// startDevice asks GitHub for a new device/user code pair.
func startDevice(ctx context.Context) (*DeviceCode, error) {
	id := clientID()
	if id == "" {
		return nil, errors.New("GitHub login is not configured in this build")
	}
	var r struct {
		DeviceCode      string `json:"device_code"`
		UserCode        string `json:"user_code"`
		VerificationURI string `json:"verification_uri"`
		ExpiresIn       int    `json:"expires_in"`
		Interval        int    `json:"interval"`
		Error           string `json:"error_description"`
	}
	if err := postForm(ctx, "/login/device/code", url.Values{"client_id": {id}, "scope": {deviceScope}}, &r); err != nil {
		return nil, err
	}
	if r.DeviceCode == "" {
		return nil, fmt.Errorf("github login: %s", r.Error)
	}
	if r.Interval < 1 {
		r.Interval = 5
	}
	return &DeviceCode{
		UserCode: r.UserCode, VerificationURI: r.VerificationURI,
		ExpiresAt:  time.Now().Add(time.Duration(r.ExpiresIn) * time.Second),
		deviceCode: r.DeviceCode, interval: time.Duration(r.Interval) * time.Second,
	}, nil
}

// errDeviceDenied: the user pressed Cancel on GitHub's page, or the code expired.
var errDeviceDenied = errors.New("login was cancelled or the code expired; try again")

// pollDevice waits until the user approves the code and returns the token.
func pollDevice(ctx context.Context, dc *DeviceCode) (string, error) {
	interval := dc.interval
	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(interval):
		}
		if time.Now().After(dc.ExpiresAt) {
			return "", errDeviceDenied
		}
		var r struct {
			AccessToken string `json:"access_token"`
			Error       string `json:"error"`
			Interval    int    `json:"interval"`
		}
		err := postForm(ctx, "/login/oauth/access_token", url.Values{
			"client_id":   {clientID()},
			"device_code": {dc.deviceCode},
			"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
		}, &r)
		if err != nil {
			continue // transient network error: keep waiting until expiry
		}
		switch r.Error {
		case "":
			if r.AccessToken != "" {
				return r.AccessToken, nil
			}
		case "authorization_pending":
		case "slow_down":
			interval = time.Duration(r.Interval) * time.Second
			if interval < dc.interval+5*time.Second {
				interval = dc.interval + 5*time.Second
			}
		case "expired_token", "access_denied":
			return "", errDeviceDenied
		default:
			return "", fmt.Errorf("github login: %s", r.Error)
		}
	}
}
