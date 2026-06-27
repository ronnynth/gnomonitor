package gno

import (
	"testing"
	"time"
)

func TestMergeValidatorAddresses(t *testing.T) {
	got := MergeValidatorAddresses([]string{"g1a", "", "g1b", "g1a"}, "g1c")
	want := []string{"g1a", "g1b", "g1c"}
	if len(got) != len(want) {
		t.Fatalf("len(got) = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestSigningWindowCountsAndUptime(t *testing.T) {
	w := NewSigningWindow(3)
	now := time.Unix(100, 0)

	w.Append(SigningObservation{Height: 1, Status: StatusSigned, Timestamp: now})
	w.Append(SigningObservation{Height: 2, Status: StatusMissed, Timestamp: now.Add(time.Second)})
	w.Append(SigningObservation{Height: 3, Status: StatusProposed, Timestamp: now.Add(2 * time.Second)})
	w.Append(SigningObservation{Height: 4, Status: StatusNotInSet, Timestamp: now.Add(3 * time.Second)})

	counts := w.Counts()
	if counts[StatusSigned] != 0 {
		t.Fatalf("signed count = %d, want 0 after trim", counts[StatusSigned])
	}
	if counts[StatusMissed] != 1 {
		t.Fatalf("missed count = %d, want 1", counts[StatusMissed])
	}
	if counts[StatusProposed] != 1 {
		t.Fatalf("proposed count = %d, want 1", counts[StatusProposed])
	}
	if counts[StatusNotInSet] != 1 {
		t.Fatalf("not_in_set count = %d, want 1", counts[StatusNotInSet])
	}

	if got := w.UptimeRatio(); got != 0.5 {
		t.Fatalf("uptime = %.2f, want 0.50", got)
	}
}

func TestClassifySigningStatus(t *testing.T) {
	validators := map[string]bool{"g1a": true}
	precommits := map[string]time.Time{"g1a": time.Unix(100, 0)}

	if got := ClassifySigningStatus("g1a", "g1b", validators, precommits); got != StatusSigned {
		t.Fatalf("status = %s, want signed", got)
	}
	if got := ClassifySigningStatus("g1a", "g1a", validators, precommits); got != StatusProposed {
		t.Fatalf("status = %s, want proposed", got)
	}
	if got := ClassifySigningStatus("g1b", "g1a", validators, precommits); got != StatusNotInSet {
		t.Fatalf("status = %s, want not_in_set", got)
	}
	if got := ClassifySigningStatus("g1a", "g1b", validators, map[string]time.Time{}); got != StatusMissed {
		t.Fatalf("status = %s, want missed", got)
	}
}
