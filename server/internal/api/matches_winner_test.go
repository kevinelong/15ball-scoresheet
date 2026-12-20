package api

import (
	"testing"
)

// TestListMatchesWinnerEntrantID scores W1M1 in a 4-player double-elim and
// asserts that a subsequent GET of the match list reports winnerEntrantId equal
// to the scored winner, and that unfinished matches report a nil winner.
func TestListMatchesWinnerEntrantID(t *testing.T) {
	e := newTestEnv(t)
	tid := e.startDoubleElim(t, 4)

	// Find W1M1 and score entrant A as the winner.
	var mid, a, b string
	for _, m := range e.matches(t, tid) {
		if str(m["matchLabel"]) == "W1M1" {
			mid = m["id"].(string)
			a, _ = m["entrantAId"].(string)
			b, _ = m["entrantBId"].(string)
			break
		}
	}
	if mid == "" || a == "" || b == "" {
		t.Fatalf("W1M1 not found or missing entrants (mid=%q a=%q b=%q)", mid, a, b)
	}
	e.playMatch(t, tid, mid, a, b)

	// Re-fetch via GET and assert the winner is attached to the completed match
	// while another (unfinished) match reports no winner.
	sawScored, sawUnfinished := false, false
	for _, m := range e.matches(t, tid) {
		if m["id"].(string) == mid {
			if got, _ := m["winnerEntrantId"].(string); got != a {
				t.Fatalf("W1M1 winnerEntrantId: want %q, got %v", a, m["winnerEntrantId"])
			}
			sawScored = true
			continue
		}
		if m["winnerEntrantId"] == nil {
			sawUnfinished = true
		}
	}
	if !sawScored {
		t.Fatalf("scored match %s not present in list", mid)
	}
	if !sawUnfinished {
		t.Fatalf("expected at least one unfinished match with nil winnerEntrantId")
	}
}

// TestCurrentResultVersionWinsAfterResubmit reproduces submit v1 -> reopen ->
// submit v2 and asserts GET /matches reports the v2 winner while history keeps
// both versions (v1 marked supersededBy v2).
func TestCurrentResultVersionWinsAfterResubmit(t *testing.T) {
	e := newTestEnv(t)
	tid := e.startDoubleElim(t, 4)

	var mid, a, b string
	for _, m := range e.matches(t, tid) {
		if str(m["matchLabel"]) == "W1M1" {
			mid = m["id"].(string)
			a, _ = m["entrantAId"].(string)
			b, _ = m["entrantBId"].(string)
			break
		}
	}
	if mid == "" || a == "" || b == "" {
		t.Fatalf("W1M1 not found or missing entrants (mid=%q a=%q b=%q)", mid, a, b)
	}

	e.playMatch(t, tid, mid, a, b) // v1: a wins
	e.reopenMatch(t, tid, mid, "cw-reopen-1", "wrong winner reported")
	e.scoreMatch(t, tid, mid, b, a, "cw-res-2") // v2: b wins

	var gotWinner string
	found := false
	for _, m := range e.matches(t, tid) {
		if m["id"].(string) == mid {
			gotWinner, _ = m["winnerEntrantId"].(string)
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("match %s missing from listMatches", mid)
	}
	if gotWinner != b {
		t.Fatalf("winnerEntrantId after re-submit: want v2 winner %q, got %q", b, gotWinner)
	}

	vers := e.resultVersions(t, tid, mid)
	if len(vers) != 2 {
		t.Fatalf("history should keep both result versions, got %d", len(vers))
	}
	v1 := vers[0].(map[string]interface{})
	v2 := vers[1].(map[string]interface{})
	if str(v1["winnerEntrantId"]) != a || str(v2["winnerEntrantId"]) != b {
		t.Fatalf("history winners: want [%q %q], got [%q %q]", a, b, str(v1["winnerEntrantId"]), str(v2["winnerEntrantId"]))
	}
	if got, want := str(v1["supersededBy"]), str(v2["id"]); got != want {
		t.Fatalf("v1 supersededBy: want %q, got %q", want, got)
	}
	if got := str(v2["supersededBy"]); got != "" {
		t.Fatalf("v2 should be the current version, got supersededBy %q", got)
	}
}
