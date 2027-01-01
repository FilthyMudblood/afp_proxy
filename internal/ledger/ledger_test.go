package ledger

import "testing"

func TestSeenAndIsolated(t *testing.T) {
	s, err := Open("")
	if err != nil {
		t.Fatal(err)
	}
	if s.Seen("a", "mcp") {
		t.Fatal("fresh key should be unseen")
	}
	s.SetScore("a", "mcp", 0.30)
	if !s.Seen("a", "mcp") {
		t.Fatal("set score should mark seen")
	}
	if !s.AnyIsolated("mcp", 0.40) {
		t.Fatal("expected isolation")
	}
	s.Pardon("a", "mcp")
	if s.AnyIsolated("mcp", 0.40) {
		t.Fatal("pardon should lift isolation")
	}
}
