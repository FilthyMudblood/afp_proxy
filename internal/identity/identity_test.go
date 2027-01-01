package identity

import (
	"net/http"
	"strconv"
	"testing"
	"time"
)

func TestSignVerifyAndReplay(t *testing.T) {
	s, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	claimed := FormatClaimed(0.2)
	ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
	nonce := "n1"
	sig := Sign(s.Private, "tools/call", "list_directory", claimed, ts, nonce)
	req, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1/mcp", nil)
	req.Header.Set("X-AFP-Peer-Key", KeyID(s.Public))
	req.Header.Set("X-AFP-Timestamp", ts)
	req.Header.Set("X-AFP-Nonce", nonce)
	req.Header.Set("X-AFP-Signature", sig)
	replay := NewReplay()
	got, err := VerifyRequest(req, "tools/call", "list_directory", claimed, replay)
	if err != nil {
		t.Fatal(err)
	}
	if got.Key != KeyID(s.Public) {
		t.Fatalf("key %s", got.Key)
	}
	if _, err := VerifyRequest(req, "tools/call", "list_directory", claimed, replay); err == nil {
		t.Fatal("replay accepted")
	}
}

func TestForgedSignatureRejected(t *testing.T) {
	honest, _ := Generate()
	attacker, _ := Generate()
	claimed := FormatClaimed(0.05)
	ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
	sig := Sign(attacker.Private, "tools/call", "hang", claimed, ts, "n2")
	req, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1/mcp", nil)
	req.Header.Set("X-AFP-Peer-Key", KeyID(honest.Public))
	req.Header.Set("X-AFP-Timestamp", ts)
	req.Header.Set("X-AFP-Nonce", "n2")
	req.Header.Set("X-AFP-Signature", sig)
	if _, err := VerifyRequest(req, "tools/call", "hang", claimed, NewReplay()); err == nil {
		t.Fatal("forged signature accepted")
	}
}
