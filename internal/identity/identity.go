package identity

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const MaxSkew = 30 * time.Second

type Signer struct {
	Public  ed25519.PublicKey
	Private ed25519.PrivateKey
}

func Generate() (Signer, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return Signer{}, err
	}
	return Signer{Public: pub, Private: priv}, nil
}

func KeyID(pub ed25519.PublicKey) string {
	return hex.EncodeToString(pub)
}

func ParsePublic(hexKey string) (ed25519.PublicKey, error) {
	b, err := hex.DecodeString(strings.TrimSpace(hexKey))
	if err != nil {
		return nil, err
	}
	if len(b) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("peer key must be %d bytes", ed25519.PublicKeySize)
	}
	return ed25519.PublicKey(b), nil
}

func ParsePrivate(hexKey string) (ed25519.PrivateKey, error) {
	b, err := hex.DecodeString(strings.TrimSpace(hexKey))
	if err != nil {
		return nil, err
	}
	if len(b) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("private key must be %d bytes", ed25519.PrivateKeySize)
	}
	return ed25519.PrivateKey(b), nil
}

func Canonical(method, tool, claimed, timestamp, nonce string) []byte {
	return []byte(method + "\n" + tool + "\n" + claimed + "\n" + timestamp + "\n" + nonce)
}

func Sign(priv ed25519.PrivateKey, method, tool, claimed, timestamp, nonce string) string {
	sig := ed25519.Sign(priv, Canonical(method, tool, claimed, timestamp, nonce))
	return hex.EncodeToString(sig)
}

func FormatClaimed(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

type Replay struct {
	mu    sync.Mutex
	seen  map[string]int64
	now   func() time.Time
	dirty func(map[string]int64)
}

func NewReplay() *Replay {
	return &Replay{seen: map[string]int64{}, now: time.Now}
}

func (r *Replay) Load(seen map[string]int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if seen == nil {
		seen = map[string]int64{}
	}
	r.seen = seen
}

func (r *Replay) Snapshot() map[string]int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := map[string]int64{}
	cutoff := r.now().Add(-2 * MaxSkew).UnixMilli()
	for k, ts := range r.seen {
		if ts >= cutoff {
			out[k] = ts
		}
	}
	return out
}

func (r *Replay) Accept(nonce string, ts int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now().UnixMilli()
	if ts > now+MaxSkew.Milliseconds() || now-ts > MaxSkew.Milliseconds() {
		return fmt.Errorf("timestamp outside window")
	}
	if nonce == "" {
		return fmt.Errorf("missing nonce")
	}
	if _, ok := r.seen[nonce]; ok {
		return fmt.Errorf("replayed nonce")
	}
	r.seen[nonce] = ts
	return nil
}

type Verified struct {
	Key    string
	Source string
}

func FromRequest(r *http.Request) (string, string) {
	if k := strings.TrimSpace(r.Header.Get("X-AFP-Peer-Key")); k != "" {
		return k, "peer_key"
	}
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
		token := strings.TrimSpace(auth[7:])
		if token != "" {
			sum := sha256.Sum256([]byte(token))
			return hex.EncodeToString(sum[:]), "bearer"
		}
	}
	return "", ""
}

func VerifyRequest(r *http.Request, method, tool, claimed string, replay *Replay) (Verified, error) {
	keyHex := strings.TrimSpace(r.Header.Get("X-AFP-Peer-Key"))
	tsRaw := strings.TrimSpace(r.Header.Get("X-AFP-Timestamp"))
	nonce := strings.TrimSpace(r.Header.Get("X-AFP-Nonce"))
	sigHex := strings.TrimSpace(r.Header.Get("X-AFP-Signature"))
	if keyHex == "" || tsRaw == "" || nonce == "" || sigHex == "" {
		return Verified{}, fmt.Errorf("missing signature headers")
	}
	pub, err := ParsePublic(keyHex)
	if err != nil {
		return Verified{}, fmt.Errorf("bad peer key")
	}
	sig, err := hex.DecodeString(sigHex)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return Verified{}, fmt.Errorf("bad signature")
	}
	ts, err := strconv.ParseInt(tsRaw, 10, 64)
	if err != nil {
		return Verified{}, fmt.Errorf("bad timestamp")
	}
	if !ed25519.Verify(pub, Canonical(method, tool, claimed, tsRaw, nonce), sig) {
		return Verified{}, fmt.Errorf("signature mismatch")
	}
	if replay != nil {
		if err := replay.Accept(nonce, ts); err != nil {
			return Verified{}, err
		}
	}
	return Verified{Key: KeyID(pub), Source: "ed25519"}, nil
}
