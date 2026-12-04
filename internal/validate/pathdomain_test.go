// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 outis (Yescrypt). MIT License.

package validate

import "testing"

func TestFileNamesInPathsAreNotDomains(t *testing.T) {
	for _, ok := range []string{
		"skipfish -W /usr/share/skipfish/dictionaries/complete.wl -o /tmp/out https://example.com",
		"tool --sig /etc/skipfish/skipfish.sig",
	} {
		if got := FindDisallowedDomains(ok, nil); len(got) != 0 {
			t.Errorf("%q: unexpected %v", ok, got)
		}
	}
	for _, bad := range []string{"curl https://evil-corp.io/x", "ping real-host.net", "x //cdn.real-site.org/a"} {
		if got := FindDisallowedDomains(bad, nil); len(got) == 0 {
			t.Errorf("%q: a real domain must still be flagged", bad)
		}
	}
}
