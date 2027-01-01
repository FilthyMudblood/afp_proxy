package child

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"afp-proxy/internal/jsonrpc"
)

type Host struct {
	mu      sync.Mutex
	argv    []string
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	nextID  int
	pending map[string]chan jsonrpc.Message
	alive   bool
	initRes json.RawMessage
}

func New(argv []string) *Host {
	return &Host{argv: argv, pending: map[string]chan jsonrpc.Message{}}
}

func (h *Host) InitResult() json.RawMessage {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append(json.RawMessage(nil), h.initRes...)
}

func (h *Host) Alive() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.alive
}

func (h *Host) Start() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.startLocked()
}

func (h *Host) startLocked() error {
	if h.alive {
		return nil
	}
	if len(h.argv) == 0 {
		return fmt.Errorf("empty child command")
	}
	cmd := exec.Command(h.argv[0], h.argv[1:]...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Stderr = os.Stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	h.cmd = cmd
	h.stdin = stdin
	h.pending = map[string]chan jsonrpc.Message{}
	h.alive = true
	go h.readLoop(cmd, bufio.NewReader(stdout))
	if err := h.handshakeLocked(); err != nil {
		_ = h.killLocked()
		return err
	}
	return nil
}

func (h *Host) handshakeLocked() error {
	id := h.nextLocked()
	params := map[string]any{
		"protocolVersion": "2025-03-26",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "afp-proxy", "version": "0.1.0"},
	}
	msg, err := h.roundTripLocked(id, "initialize", params, 30*time.Second)
	if err != nil {
		return err
	}
	if msg.Error != nil {
		return fmt.Errorf("initialize: %s", msg.Error.Message)
	}
	h.initRes = msg.Result
	note := jsonrpc.Message{JSONRPC: "2.0", Method: "notifications/initialized"}
	return h.writeLocked(note)
}

func (h *Host) nextLocked() json.RawMessage {
	h.nextID++
	b, _ := json.Marshal(h.nextID)
	return b
}

func (h *Host) writeLocked(msg jsonrpc.Message) error {
	if h.stdin == nil {
		return fmt.Errorf("child stdin closed")
	}
	b, err := jsonrpc.Encode(msg)
	if err != nil {
		return err
	}
	_, err = h.stdin.Write(append(b, '\n'))
	return err
}

func (h *Host) readLoop(cmd *exec.Cmd, r *bufio.Reader) {
	for {
		line, err := r.ReadBytes('\n')
		if err != nil {
			h.mu.Lock()
			if h.cmd == cmd {
				h.failPendingLocked(err)
				h.alive = false
			}
			h.mu.Unlock()
			return
		}
		msg, err := jsonrpc.Parse(trimNL(line))
		if err != nil {
			continue
		}
		if msg.Method != "" && len(msg.ID) == 0 {
			continue
		}
		key := jsonrpc.IDKey(msg.ID)
		h.mu.Lock()
		ch := h.pending[key]
		h.mu.Unlock()
		if ch != nil {
			select {
			case ch <- msg:
			default:
			}
		}
	}
}

func trimNL(b []byte) []byte {
	for len(b) > 0 && (b[len(b)-1] == '\n' || b[len(b)-1] == '\r') {
		b = b[:len(b)-1]
	}
	return b
}

func (h *Host) failPendingLocked(err error) {
	for id, ch := range h.pending {
		select {
		case ch <- jsonrpc.Fail(json.RawMessage(id), -32000, err.Error(), nil):
		default:
		}
		delete(h.pending, id)
	}
}

func (h *Host) register(id json.RawMessage) chan jsonrpc.Message {
	ch := make(chan jsonrpc.Message, 1)
	h.pending[jsonrpc.IDKey(id)] = ch
	return ch
}

func (h *Host) unregister(id json.RawMessage) {
	delete(h.pending, jsonrpc.IDKey(id))
}

func (h *Host) roundTripLocked(id json.RawMessage, method string, params any, timeout time.Duration) (jsonrpc.Message, error) {
	raw, err := json.Marshal(params)
	if err != nil {
		return jsonrpc.Message{}, err
	}
	ch := h.register(id)
	req := jsonrpc.Message{JSONRPC: "2.0", ID: id, Method: method, Params: raw}
	if err := h.writeLocked(req); err != nil {
		h.unregister(id)
		return jsonrpc.Message{}, err
	}
	h.mu.Unlock()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	var msg jsonrpc.Message
	var waitErr error
	select {
	case msg = <-ch:
	case <-timer.C:
		waitErr = fmt.Errorf("timeout")
	}
	h.mu.Lock()
	h.unregister(id)
	if waitErr != nil {
		return jsonrpc.Message{}, waitErr
	}
	return msg, nil
}

type CallResult struct {
	Msg      jsonrpc.Message
	Measured float64
	Aborted  bool
	Killed   bool
}

func (h *Host) Call(method string, params any, ceiling time.Duration, grace time.Duration) (CallResult, error) {
	h.mu.Lock()
	if !h.alive {
		if err := h.startLocked(); err != nil {
			h.mu.Unlock()
			return CallResult{}, err
		}
	}
	id := h.nextLocked()
	raw, err := json.Marshal(params)
	if err != nil {
		h.mu.Unlock()
		return CallResult{}, err
	}
	ch := h.register(id)
	start := time.Now()
	req := jsonrpc.Message{JSONRPC: "2.0", ID: id, Method: method, Params: raw}
	if err := h.writeLocked(req); err != nil {
		h.unregister(id)
		h.mu.Unlock()
		return CallResult{}, err
	}
	h.mu.Unlock()

	timer := time.NewTimer(ceiling)
	defer timer.Stop()
	select {
	case msg := <-ch:
		return h.finishCall(id, start, msg)
	case <-timer.C:
	}

	go func() {
		note := jsonrpc.Message{
			JSONRPC: "2.0",
			Method:  "notifications/cancelled",
			Params:  mustJSON(map[string]any{"requestId": json.RawMessage(id), "reason": "claimed_ceiling"}),
		}
		h.mu.Lock()
		_ = h.writeLocked(note)
		h.mu.Unlock()
	}()

	graceTimer := time.NewTimer(grace)
	defer graceTimer.Stop()
	select {
	case msg := <-ch:
		return h.finishCall(id, start, msg)
	case <-graceTimer.C:
	}

	h.mu.Lock()
	h.unregister(id)
	_ = h.killLocked()
	measured := time.Since(start).Seconds()
	err = h.startLocked()
	h.mu.Unlock()
	return CallResult{Measured: measured, Aborted: true, Killed: true}, err
}

func (h *Host) finishCall(id json.RawMessage, start time.Time, msg jsonrpc.Message) (CallResult, error) {
	h.mu.Lock()
	h.unregister(id)
	dead := !h.alive
	var restartErr error
	if dead {
		restartErr = h.startLocked()
	}
	h.mu.Unlock()
	res := CallResult{Msg: msg, Measured: time.Since(start).Seconds()}
	if dead {
		res.Aborted = true
		res.Killed = true
		return res, restartErr
	}
	return res, nil
}

func mustJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

func (h *Host) Forward(method string, params json.RawMessage, timeout time.Duration) (jsonrpc.Message, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.alive {
		if err := h.startLocked(); err != nil {
			return jsonrpc.Message{}, err
		}
	}
	id := h.nextLocked()
	var p any = map[string]any{}
	if len(params) > 0 {
		p = json.RawMessage(params)
	}
	return h.roundTripLocked(id, method, p, timeout)
}

func (h *Host) killLocked() error {
	if h.cmd == nil || h.cmd.Process == nil {
		h.alive = false
		return nil
	}
	pid := h.cmd.Process.Pid
	_ = syscall.Kill(-pid, syscall.SIGKILL)
	_, _ = h.cmd.Process.Wait()
	if h.stdin != nil {
		_ = h.stdin.Close()
	}
	h.failPendingLocked(fmt.Errorf("killed"))
	h.alive = false
	h.cmd = nil
	h.stdin = nil
	return nil
}

func (h *Host) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.killLocked()
}
