package base

import "testing"

func TestLabelValues(t *testing.T) {
	checker := BaseChecker{
		ChainName:    "gno-test13",
		HostName:     "node-a",
		ChainId:      "test-13",
		NodeVersion:  "v1.0.0-rc.0",
		ProtocolName: "gno",
	}

	got := checker.LabelValues("extra")
	want := []string{"gno-test13", "node-a", "test-13", "v1.0.0-rc.0", "extra"}
	if len(got) != len(want) {
		t.Fatalf("len(got) = %d, want %d", len(got), len(want))
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("got[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}
