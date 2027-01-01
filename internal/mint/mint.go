package mint

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"afp-proxy/internal/ledger"
)

type Receipt struct {
	ID      string    `json:"receipt"`
	Key     string    `json:"key"`
	ReadyAt time.Time `json:"ready_at"`
	Spent   bool      `json:"spent"`
}

type Store struct {
	mu     sync.Mutex
	cost   time.Duration
	items  map[string]*Receipt
	now    func() time.Time
	ledger *ledger.Store
}

func New(cost time.Duration) *Store {
	if cost <= 0 {
		cost = 200 * time.Millisecond
	}
	return &Store{cost: cost, items: map[string]*Receipt{}, now: time.Now}
}

func Open(cost time.Duration, store *ledger.Store) *Store {
	s := New(cost)
	s.ledger = store
	if store != nil {
		for id, r := range store.Mints() {
			cp := Receipt{ID: r.ID, Key: r.Key, ReadyAt: r.ReadyAt, Spent: r.Spent}
			s.items[id] = &cp
		}
	}
	return s
}

func (s *Store) Cost() time.Duration { return s.cost }

func (s *Store) persistLocked(r *Receipt) {
	if s.ledger == nil || r == nil {
		return
	}
	s.ledger.PutMint(ledger.MintReceipt{ID: r.ID, Key: r.Key, ReadyAt: r.ReadyAt, Spent: r.Spent})
}

func (s *Store) Issue(key string) Receipt {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := newID()
	r := &Receipt{ID: id, Key: key, ReadyAt: s.now().Add(s.cost)}
	s.items[id] = r
	s.persistLocked(r)
	return *r
}

func (s *Store) Check(id, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.items[id]
	if r == nil {
		return fmt.Errorf("unknown mint receipt")
	}
	if r.Spent {
		return fmt.Errorf("mint receipt already spent")
	}
	if r.Key != key {
		return fmt.Errorf("mint receipt key mismatch")
	}
	if s.now().Before(r.ReadyAt) {
		return fmt.Errorf("mint receipt not mature")
	}
	return nil
}

func (s *Store) Spend(id, key string) error {
	if err := s.Check(id, key); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.items[id]
	if r == nil || r.Spent {
		return fmt.Errorf("mint receipt unavailable")
	}
	r.Spent = true
	s.persistLocked(r)
	return nil
}

func newID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
