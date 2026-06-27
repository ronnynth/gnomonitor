package gno

import (
	"sort"
	"strings"
	"time"
)

const (
	StatusSigned   = "signed"
	StatusMissed   = "missed"
	StatusProposed = "proposed"
	StatusNotInSet = "not_in_set"
)

var SigningStatuses = []string{StatusSigned, StatusMissed, StatusProposed, StatusNotInSet}

type SigningObservation struct {
	Height    int64
	Status    string
	Timestamp time.Time
}

type SigningWindow struct {
	limit int
	items []SigningObservation
}

func NewSigningWindow(limit int) *SigningWindow {
	if limit <= 0 {
		limit = 50
	}
	return &SigningWindow{limit: limit, items: make([]SigningObservation, 0, limit)}
}

func (w *SigningWindow) Append(obs SigningObservation) {
	if len(w.items) > 0 && w.items[len(w.items)-1].Height == obs.Height {
		w.items[len(w.items)-1] = obs
		return
	}
	w.items = append(w.items, obs)
	if len(w.items) > w.limit {
		w.items = append([]SigningObservation{}, w.items[len(w.items)-w.limit:]...)
	}
}

func (w *SigningWindow) Counts() map[string]int {
	counts := map[string]int{
		StatusSigned:   0,
		StatusMissed:   0,
		StatusProposed: 0,
		StatusNotInSet: 0,
	}
	for _, item := range w.items {
		counts[item.Status]++
	}
	return counts
}

func (w *SigningWindow) UptimeRatio() float64 {
	counts := w.Counts()
	success := counts[StatusSigned] + counts[StatusProposed]
	denominator := success + counts[StatusMissed]
	if denominator == 0 {
		return 0
	}
	return float64(success) / float64(denominator)
}

func (w *SigningWindow) SlotsNewestFirst() []SigningObservation {
	out := make([]SigningObservation, 0, len(w.items))
	for i := len(w.items) - 1; i >= 0; i-- {
		out = append(out, w.items[i])
	}
	return out
}

func MergeValidatorAddresses(configured []string, discovered string) []string {
	seen := make(map[string]bool)
	out := make([]string, 0, len(configured)+1)

	for _, addr := range configured {
		addr = strings.TrimSpace(addr)
		if addr == "" || seen[addr] {
			continue
		}
		seen[addr] = true
		out = append(out, addr)
	}

	discovered = strings.TrimSpace(discovered)
	if discovered != "" && !seen[discovered] {
		out = append(out, discovered)
	}

	return out
}

func ClassifySigningStatus(validator string, proposer string, validators map[string]bool, precommits map[string]time.Time) string {
	if !validators[validator] {
		return StatusNotInSet
	}
	if validator == proposer {
		return StatusProposed
	}
	if _, ok := precommits[validator]; ok {
		return StatusSigned
	}
	return StatusMissed
}

func ValidatorSetMap(validators []Validator) map[string]bool {
	out := make(map[string]bool, len(validators))
	for _, validator := range validators {
		if validator.Address != "" {
			out[validator.Address] = true
		}
	}
	return out
}

func PrecommitMap(precommits []Precommit) map[string]time.Time {
	out := make(map[string]time.Time, len(precommits))
	for _, precommit := range precommits {
		if precommit.ValidatorAddress == "" {
			continue
		}
		ts, err := time.Parse(time.RFC3339Nano, precommit.Timestamp)
		if err != nil {
			ts = time.Time{}
		}
		out[precommit.ValidatorAddress] = ts
	}
	return out
}

func SortedStatuses() []string {
	statuses := append([]string{}, SigningStatuses...)
	sort.Strings(statuses)
	return statuses
}
