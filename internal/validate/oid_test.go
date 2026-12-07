// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package validate

import "testing"

func TestFindDisallowedIPsIgnoresOIDs(t *testing.T) {
	for _, s := range []string{
		"braa public@10.0.0.1:.1.3.6.1.2.1.1.5.0",
		"snmpwalk -v2c -c public 10.0.0.1 1.3.6.1.2.1.25.4.2.1.2",
	} {
		if got := FindDisallowedIPs(s); len(got) != 0 {
			t.Errorf("%q: unexpected IPs %v", s, got)
		}
	}
	if got := FindDisallowedIPs("ping 8.8.8.8 and 1.2.3.4"); len(got) != 2 {
		t.Errorf("real addresses must still be flagged, got %v", got)
	}
}
