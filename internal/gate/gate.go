package gate

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"sync"
	"time"

	"afp-proxy/internal/ledger"
)

const (
	Theta       = 0.40
	Phi         = 0.90
	V0          = 0.60
	Beta        = 0.05
	GammaAbort  = 0.50
	GammaBreach = 0.75
	GammaCost   = 0.50
	Lambda      = 100
	EWarn       = 0.75
	ESafe       = 0.40
	ERefuse     = 0.95
	Grant       = 1.0

	StatusCompleted = "COMPLETED_WITHIN_BUDGET"
	StatusAborted   = "ABORTED_AT_CEILING"
)

type Kind string

const (
	Allow          Kind = "allow"
	Wait           Kind = "wait"
	Isolate        Kind = "isolate"
	RefuseCapacity Kind = "refuse_capacity"
	DelayCapacity  Kind = "delay_capacity"
	Deny           Kind = "deny"
)

type Decision struct {
	Kind      Kind
	Reason    string
	WaitMS    int64
	Ticket    string
	Score     float64
	Claimed   float64
}

type waitSlot struct {
	Ticket    string
	NotBefore time.Time
	Spent     bool
}

type Engine struct {
	mu       sync.Mutex
	store    *ledger.Store
	class    string
	occupied float64
	latched  bool
	waits    map[string]*waitSlot
	admitted map[string]float64
	now      func() time.Time
}

func New(store *ledger.Store, class string) *Engine {
	if class == "" {
		class = "mcp"
	}
	return &Engine{
		store:    store,
		class:    class,
		waits:    map[string]*waitSlot{},
		admitted: map[string]float64{},
		now:      time.Now,
	}
}

func (e *Engine) SetNow(now func() time.Time) { e.now = now }

func (e *Engine) ObserveOccupied(p float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.occupied = p
	if p >= EWarn {
		e.latched = true
	}
	if e.latched && p < ESafe {
		e.latched = false
	}
}

func (e *Engine) Occupied() float64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.occupied
}

func (e *Engine) Score(k string) float64 {
	return e.store.Account(k, e.class).V
}

func ceilLambda(v float64) int64 {
	x := float64(Lambda) * (1 - v)
	n := int64(x)
	if float64(n) < x {
		n++
	}
	return n
}

func drop(v, gamma float64) float64 { return (1 - gamma) * v }

func newTicket() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func (e *Engine) Decide(k, reqID, ticket string, claimed float64) Decision {
	e.mu.Lock()
	defer e.mu.Unlock()

	a := e.store.Account(k, e.class)
	if a.V < Theta {
		return Decision{Kind: Isolate, Reason: "floor", Score: a.V, Claimed: claimed}
	}

	proj := e.occupied
	if proj >= ERefuse {
		return Decision{Kind: RefuseCapacity, Reason: "pressure", Score: a.V, Claimed: claimed}
	}
	if e.latched || proj >= EWarn {
		return Decision{Kind: DelayCapacity, Reason: "pressure", Score: a.V, Claimed: claimed}
	}

	if a.V < Phi {
		slot := e.waits[k]
		now := e.now()
		mature := slot != nil && !slot.Spent && ticket == slot.Ticket && !now.Before(slot.NotBefore)
		if !mature {
			if slot == nil || slot.Spent {
				wait := ceilLambda(a.V)
				slot = &waitSlot{Ticket: newTicket(), NotBefore: now.Add(time.Duration(wait) * time.Millisecond)}
				e.waits[k] = slot
			}
			remain := slot.NotBefore.Sub(now).Milliseconds()
			if remain < 0 {
				remain = 0
			}
			return Decision{Kind: Wait, Reason: "stranger_wait", WaitMS: remain, Ticket: slot.Ticket, Score: a.V, Claimed: claimed}
		}
		slot.Spent = true
	}

	e.store.Update(k, e.class, func(acc *ledger.Account) {
		acc.N++
		acc.Seen = true
	})
	if reqID != "" {
		e.admitted[reqID] = claimed
	}
	return Decision{Kind: Allow, Score: e.store.Account(k, e.class).V, Claimed: claimed}
}

type Settlement struct {
	Key      string
	ReqID    string
	Claimed  float64
	Measured float64
	Status   string
	Delta    float64
	Score    float64
	Breach   bool
}

func (e *Engine) Settle(k, reqID string, claimed, measured, delta float64, status string) Settlement {
	e.mu.Lock()
	defer e.mu.Unlock()

	out := Settlement{Key: k, ReqID: reqID, Claimed: claimed, Measured: measured, Status: status, Delta: delta}
	e.store.Update(k, e.class, func(a *ledger.Account) {
		if a.N > 0 {
			a.N--
		}
		a.S += measured
		if status == StatusAborted {
			a.X = true
			a.V = drop(a.V, GammaAbort)
			out.Breach = true
			delete(e.waits, k)
			return
		}
		limit := claimed + delta
		if _, ok := e.admitted[reqID]; ok {
			limit = e.admitted[reqID] + delta
		}
		if measured > limit {
			a.X = true
			a.V = drop(a.V, GammaBreach)
			out.Breach = true
			delete(e.waits, k)
		} else if a.S > Grant && !a.X {
			a.X = true
			a.V = drop(a.V, GammaCost)
			out.Breach = true
		}
		if measured > 0 && a.S <= Grant {
			a.Settled = true
		}
	})
	delete(e.admitted, reqID)
	out.Score = e.store.Account(k, e.class).V
	return out
}

func ParseClaimed(v any) (float64, error) {
	switch n := v.(type) {
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) || n <= 0 {
			return 0, fmt.Errorf("claimed must be a finite number > 0")
		}
		return n, nil
	case int:
		if n <= 0 {
			return 0, fmt.Errorf("claimed must be a finite number > 0")
		}
		return float64(n), nil
	default:
		return 0, fmt.Errorf("claimed missing")
	}
}
