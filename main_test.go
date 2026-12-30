package main

import "testing"

func TestAllowedRequiresAllApprovals(t *testing.T) {
	approved := []Event{{"evaluation", true}, {"risk", true}, {"human", true}}
	if !allowed(approved) {
		t.Fatal("complete approvals rejected")
	}
	for i := range approved {
		partial := append([]Event{}, approved[:i]...)
		partial = append(partial, approved[i+1:]...)
		if allowed(partial) {
			t.Fatalf("missing gate %d accepted", i)
		}
	}
	if allowed(append(approved, Event{"risk", false})) {
		t.Fatal("rejected event accepted")
	}
}

func TestSeededTrials(t *testing.T) {
	for _, seed := range []int64{0, 17, 2026} {
		if count := checkTrials(seed, 10000); count != 0 {
			t.Errorf("seed %d: %d violations", seed, count)
		}
	}
}
