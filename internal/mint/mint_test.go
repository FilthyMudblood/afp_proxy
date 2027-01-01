package mint

import (
	"testing"
	"time"
)

func TestMatureAndSpend(t *testing.T) {
	s := New(20 * time.Millisecond)
	r := s.Issue("k")
	if err := s.Check(r.ID, "k"); err == nil {
		t.Fatal("immature receipt accepted")
	}
	time.Sleep(25 * time.Millisecond)
	if err := s.Spend(r.ID, "k"); err != nil {
		t.Fatal(err)
	}
	if err := s.Spend(r.ID, "k"); err == nil {
		t.Fatal("spent receipt reused")
	}
}
