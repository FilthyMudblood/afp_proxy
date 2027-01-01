package child

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"afp-proxy/internal/jsonrpc"
)

type Pool struct {
	mu      sync.Mutex
	workers []*Host
	busy    []bool
}

func NewPool(argv []string, size int) *Pool {
	if size <= 0 {
		size = 1
	}
	p := &Pool{
		workers: make([]*Host, size),
		busy:    make([]bool, size),
	}
	for i := 0; i < size; i++ {
		p.workers[i] = New(argv)
	}
	return p
}

func (p *Pool) Size() int { return len(p.workers) }

func (p *Pool) Start() error {
	for _, w := range p.workers {
		if err := w.Start(); err != nil {
			return err
		}
	}
	return nil
}

func (p *Pool) Close() error {
	var first error
	for _, w := range p.workers {
		if err := w.Close(); err != nil && first == nil {
			first = err
		}
	}
	return first
}

func (p *Pool) InitResult() json.RawMessage {
	if len(p.workers) == 0 {
		return nil
	}
	return p.workers[0].InitResult()
}

func (p *Pool) Occupancy() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	busy := 0
	for _, b := range p.busy {
		if b {
			busy++
		}
	}
	return float64(busy) / float64(len(p.workers))
}

func (p *Pool) InFlight() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	n := 0
	for _, b := range p.busy {
		if b {
			n++
		}
	}
	return n
}

func (p *Pool) Acquire() (*Host, int, error) {
	return p.acquire()
}

func (p *Pool) Release(i int) { p.release(i) }

func (p *Pool) acquire() (*Host, int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i, b := range p.busy {
		if !b {
			p.busy[i] = true
			return p.workers[i], i, nil
		}
	}
	return nil, -1, fmt.Errorf("no idle worker")
}

func (p *Pool) release(i int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if i >= 0 && i < len(p.busy) {
		p.busy[i] = false
	}
}

func (p *Pool) Call(method string, params any, ceiling time.Duration, grace time.Duration) (CallResult, error) {
	w, i, err := p.acquire()
	if err != nil {
		return CallResult{}, err
	}
	defer p.release(i)
	return w.Call(method, params, ceiling, grace)
}

func (p *Pool) Forward(method string, params json.RawMessage, timeout time.Duration) (jsonrpc.Message, error) {
	w, i, err := p.acquire()
	if err != nil {
		// tools/list can wait briefly for a worker
		deadline := time.Now().Add(timeout)
		for time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
			w, i, err = p.acquire()
			if err == nil {
				break
			}
		}
		if err != nil {
			return jsonrpc.Message{}, err
		}
	}
	defer p.release(i)
	return w.Forward(method, params, timeout)
}

func (p *Pool) Alive() bool {
	for _, w := range p.workers {
		if w.Alive() {
			return true
		}
	}
	return false
}
