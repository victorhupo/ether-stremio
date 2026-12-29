package livetv

import "testing"

// resolver.TestStremioChannelOpensTheViewersLanguage uses this same limit.
func TestStremioFirstCopyLimit(t *testing.T) {
	for _, hardware := range []bool{false, true} {
		if kbps := firstCopyKbps(hardware); kbps != 30000 {
			t.Fatalf("hardware=%v: the first copy may have %d kbps", hardware, kbps)
		}
	}
}
