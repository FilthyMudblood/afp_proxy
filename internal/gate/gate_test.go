package gate

import (
	"testing"

	"afp-proxy/internal/ledger"
)

func TestAbortDropsBelowFloor(t *testing.T) {
	store, err := ledger.Open("")
	if err != nil {
		t.Fatal(err)
	}
	e := New(store, "mcp")
	e.store.SetScore("atk", "mcp", 0.90)
	d := e.Decide("atk", "r1", "", 0.05)
	if d.Kind != Allow {
		t.Fatalf("got %s", d.Kind)
	}
	s := e.Settle("atk", "r1", 0.05, 0.08, 0.02, StatusAborted)
	if s.Status != StatusAborted {
		t.Fatalf("status %s", s.Status)
	}
	if s.Score != 0.45 {
		t.Fatalf("score %v", s.Score)
	}
	e.store.SetScore("stranger", "mcp", 0.60)
	d = e.Decide("stranger", "r2", "", 0.05)
	if d.Kind != Wait {
		t.Fatalf("stranger first call %s", d.Kind)
	}
}

func TestStrangerAbortIsolates(t *testing.T) {
	store, _ := ledger.Open("")
	e := New(store, "mcp")
	store.SetScore("k", "mcp", 0.90)
	if e.Decide("k", "r1", "", 0.05).Kind != Allow {
		t.Fatal("allow")
	}
	s := e.Settle("k", "r1", 0.05, 0.20, 0.02, StatusAborted)
	if s.Score != 0.45 {
		t.Fatalf("from 0.90 abort -> %v", s.Score)
	}

	store.SetScore("s", "mcp", 0.60)
	store.Update("s", "mcp", func(a *ledger.Account) { a.V = 0.60 })
	// force allow path by setting v to 0.90 then abort from stranger start via direct settle after admit
	store.SetScore("s", "mcp", 0.90)
	_ = e.Decide("s", "r3", "", 0.05)
	store.SetScore("s", "mcp", 0.60)
	got := e.Settle("s", "r3", 0.05, 0.20, 0.02, StatusAborted)
	if got.Score != 0.30 {
		t.Fatalf("stranger abort score %v", got.Score)
	}
	d := e.Decide("s", "r4", "", 0.05)
	if d.Kind != Isolate {
		t.Fatalf("return got %s", d.Kind)
	}
}

func TestCompletedWithinToleranceDoesNotDrop(t *testing.T) {
	store, _ := ledger.Open("")
	e := New(store, "mcp")
	store.SetScore("h", "mcp", 0.90)
	if e.Decide("h", "r1", "", 0.05).Kind != Allow {
		t.Fatal("allow")
	}
	s := e.Settle("h", "r1", 0.05, 0.06, 0.02, StatusCompleted)
	if s.Breach {
		t.Fatal("honest completion marked breach")
	}
	if s.Score != 0.90 {
		t.Fatalf("score %v", s.Score)
	}
}

func TestMissingClaimRejectedByParser(t *testing.T) {
	if _, err := ParseClaimed(nil); err == nil {
		t.Fatal("expected error")
	}
	if _, err := ParseClaimed(0.0); err == nil {
		t.Fatal("expected error")
	}
}
