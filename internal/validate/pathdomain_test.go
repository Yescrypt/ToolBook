// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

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

func TestDataFileNamesAreNotDomains(t *testing.T) {
	for _, f := range []string{"bettercap -pcap test.cap", "go tool pprof cpu.prof", "tinja -r request.raw -o items.jsonl", "wapiti --scenario login.side"} {
		if got := FindDisallowedDomains(f, nil); len(got) != 0 {
			t.Errorf("%q: unexpected %v", f, got)
		}
	}
}

func TestMobileFileNamesAreNotDomains(t *testing.T) {
	for _, s := range []string{"framework-res.apk", "classes.dex", "release.keystore", "app.ipa", "my.jks", "target.apk"} {
		if got := FindDisallowedDomains("apktool d "+s, nil); len(got) != 0 {
			t.Errorf("%s flagged: %v", s, got)
		}
	}
}
