package ledger

import (
	"encoding/json"
	"os"
	"sync"
	"time"
)

type Account struct {
	K       string  `json:"k"`
	C       string  `json:"c"`
	V       float64 `json:"v"`
	S       float64 `json:"s"`
	X       bool    `json:"x"`
	N       int     `json:"n"`
	Settled bool    `json:"settled"`
	Seen    bool    `json:"seen"`
}

type MintReceipt struct {
	ID      string    `json:"receipt"`
	Key     string    `json:"key"`
	ReadyAt time.Time `json:"ready_at"`
	Spent   bool      `json:"spent"`
}

type State struct {
	Epoch    int64                   `json:"epoch"`
	Accounts map[string]*Account     `json:"accounts"`
	Mints    map[string]*MintReceipt `json:"mints,omitempty"`
	Nonces   map[string]int64        `json:"nonces,omitempty"`
}

type Store struct {
	mu    sync.Mutex
	path  string
	state State
}

func key(k, c string) string { return k + "\x00" + c }

func Open(path string) (*Store, error) {
	s := &Store{
		path: path,
		state: State{
			Accounts: map[string]*Account{},
			Mints:    map[string]*MintReceipt{},
			Nonces:   map[string]int64{},
		},
	}
	if path == "" {
		return s, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	if len(b) == 0 {
		return s, nil
	}
	if err := json.Unmarshal(b, &s.state); err != nil {
		return nil, err
	}
	if s.state.Accounts == nil {
		s.state.Accounts = map[string]*Account{}
	}
	if s.state.Mints == nil {
		s.state.Mints = map[string]*MintReceipt{}
	}
	if s.state.Nonces == nil {
		s.state.Nonces = map[string]int64{}
	}
	return s, nil
}

func (s *Store) Snapshot() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := State{Epoch: s.state.Epoch, Accounts: map[string]*Account{}}
	for k, a := range s.state.Accounts {
		cp := *a
		out.Accounts[k] = &cp
	}
	return out
}

func (s *Store) Account(k, c string) Account {
	s.mu.Lock()
	defer s.mu.Unlock()
	return *s.accountLocked(k, c)
}

func (s *Store) Seen(k, c string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.state.Accounts[key(k, c)]
	return a != nil && a.Seen
}

func (s *Store) AnyIsolated(c string, theta float64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, a := range s.state.Accounts {
		if a.C == c && a.V < theta {
			return true
		}
	}
	return false
}

func (s *Store) accountLocked(k, c string) *Account {
	id := key(k, c)
	a := s.state.Accounts[id]
	if a == nil {
		a = &Account{K: k, C: c, V: 0.60}
		s.state.Accounts[id] = a
	}
	return a
}

func (s *Store) Update(k, c string, fn func(*Account)) Account {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.accountLocked(k, c)
	fn(a)
	_ = s.saveLocked()
	return *a
}

func (s *Store) SetScore(k, c string, v float64) {
	s.Update(k, c, func(a *Account) {
		a.V = v
		a.Seen = true
		a.X = v < 0.40
	})
}

func (s *Store) Pardon(k, c string) Account {
	return s.Update(k, c, func(a *Account) {
		a.V = 0.60
		a.S = 0
		a.X = false
		a.N = 0
		a.Settled = false
		a.Seen = true
	})
}

func (s *Store) EndEpoch(beta float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Epoch++
	for _, a := range s.state.Accounts {
		if a.N > 0 {
			continue
		}
		if !a.X {
			a.V = a.V + beta*(1-a.V)
			if !a.Settled && a.V > 0.60 {
				a.V = 0.60
			}
		}
		a.S = 0
		a.X = false
	}
	_ = s.saveLocked()
}

func (s *Store) Mints() map[string]MintReceipt {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]MintReceipt{}
	for k, r := range s.state.Mints {
		out[k] = *r
	}
	return out
}

func (s *Store) PutMint(r MintReceipt) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := r
	s.state.Mints[r.ID] = &cp
	_ = s.saveLocked()
}

func (s *Store) Nonces() map[string]int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]int64{}
	for k, v := range s.state.Nonces {
		out[k] = v
	}
	return out
}

func (s *Store) PutNonces(nonces map[string]int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Nonces = map[string]int64{}
	for k, v := range nonces {
		s.state.Nonces[k] = v
	}
	_ = s.saveLocked()
}

func (s *Store) saveLocked() error {
	if s.path == "" {
		return nil
	}
	b, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
