package proxy

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"afp-proxy/internal/child"
	"afp-proxy/internal/config"
	"afp-proxy/internal/gate"
	"afp-proxy/internal/identity"
	"afp-proxy/internal/jsonrpc"
	"afp-proxy/internal/ledger"
	"afp-proxy/internal/mint"
)

type Server struct {
	cfg        config.Config
	pool       *child.Pool
	gate       *gate.Engine
	store      *ledger.Store
	ungoverned bool
	flight     sync.Mutex
	admit      sync.Mutex
	sessions   sync.Mutex
	live       map[string]bool
	mints      *mint.Store
	replay     *identity.Replay
	logf       func(string, ...any)
}

func New(cfg config.Config, store *ledger.Store, ungoverned bool) *Server {
	s := &Server{
		cfg:        cfg,
		pool:       child.NewPool(cfg.Child, cfg.PoolSize),
		gate:       gate.New(store, cfg.Class),
		store:      store,
		ungoverned: ungoverned,
		live:       map[string]bool{},
		mints:      mint.Open(time.Duration(cfg.MintCostMS)*time.Millisecond, store),
		replay:     identity.NewReplay(),
		logf:       log.Printf,
	}
	s.replay.Load(store.Nonces())
	return s
}

func (s *Server) StartChild() error { return s.pool.Start() }

func (s *Server) Close() error {
	err := s.pool.Close()
	out, derr := exec.Command("docker", "ps", "-q", "--filter", "label=afp.stage7.worker=1").Output()
	if derr == nil {
		for _, id := range strings.Fields(string(out)) {
			_ = exec.Command("docker", "rm", "-f", id).Run()
		}
	}
	return err
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/mcp", s.serveMCP)
	mux.HandleFunc("/mint", s.serveMint)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	return mux
}

func (s *Server) serveMint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	k, _ := identity.FromRequest(r)
	if k == "" {
		var body struct {
			Key string `json:"key"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		k = strings.TrimSpace(body.Key)
	}
	if k == "" {
		http.Error(w, "missing identity", http.StatusBadRequest)
		return
	}
	rec := s.mints.Issue(k)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"receipt":      rec.ID,
		"key":          rec.Key,
		"ready_at":     rec.ReadyAt.UTC().Format(time.RFC3339Nano),
		"mint_cost_ms": s.cfg.MintCostMS,
	})
}

func (s *Server) serveMCP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		http.Error(w, "standalone SSE not offered", http.StatusMethodNotAllowed)
	case http.MethodDelete:
		sid := r.Header.Get("Mcp-Session-Id")
		s.sessions.Lock()
		delete(s.live, sid)
		s.sessions.Unlock()
		w.WriteHeader(http.StatusOK)
	case http.MethodPost:
		s.servePOST(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) servePOST(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read body", http.StatusBadRequest)
		return
	}
	msg, err := jsonrpc.Parse(body)
	if err != nil {
		http.Error(w, "invalid json-rpc", http.StatusBadRequest)
		return
	}

	if msg.Method == "initialize" {
		s.handleInitialize(w, msg)
		return
	}

	sid := r.Header.Get("Mcp-Session-Id")
	if sid == "" || !s.hasSession(sid) {
		http.Error(w, "missing or unknown Mcp-Session-Id", http.StatusBadRequest)
		return
	}

	if msg.IsNotification() {
		w.WriteHeader(http.StatusAccepted)
		return
	}

	switch msg.Method {
	case "ping":
		writeJSON(w, sid, jsonrpc.Result(msg.ID, map[string]any{}))
	case "tools/list":
		resp, err := s.pool.Forward("tools/list", msg.Params, 5*time.Second)
		if err != nil {
			writeJSON(w, sid, jsonrpc.Fail(msg.ID, -32000, err.Error(), nil))
			return
		}
		resp.ID = msg.ID
		writeJSON(w, sid, resp)
	case "tools/call":
		s.handleCall(w, r, sid, msg)
	default:
		resp, err := s.pool.Forward(msg.Method, msg.Params, 10*time.Second)
		if err != nil {
			writeJSON(w, sid, jsonrpc.Fail(msg.ID, -32000, err.Error(), nil))
			return
		}
		resp.ID = msg.ID
		writeJSON(w, sid, resp)
	}
}

func (s *Server) handleInitialize(w http.ResponseWriter, msg jsonrpc.Message) {
	if err := s.pool.Start(); err != nil {
		writeJSON(w, "", jsonrpc.Fail(msg.ID, -32000, err.Error(), nil))
		return
	}
	sid := newSession()
	s.sessions.Lock()
	s.live[sid] = true
	s.sessions.Unlock()

	result := map[string]any{
		"protocolVersion": "2025-03-26",
		"capabilities":    map[string]any{"tools": map[string]any{}},
		"serverInfo":      map[string]any{"name": "afp-proxy", "version": "0.1.0"},
	}
	if raw := s.pool.InitResult(); len(raw) > 0 {
		var childInit map[string]any
		if json.Unmarshal(raw, &childInit) == nil {
			if caps, ok := childInit["capabilities"]; ok {
				result["capabilities"] = caps
			}
		}
	}
	writeJSON(w, sid, jsonrpc.Result(msg.ID, result))
}

func (s *Server) handleCall(w http.ResponseWriter, r *http.Request, sid string, msg jsonrpc.Message) {
	var params map[string]any
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		writeJSON(w, sid, jsonrpc.Fail(msg.ID, -32602, "invalid params", nil))
		return
	}
	tool, _ := params["name"].(string)

	if s.ungoverned {
		resp, err := s.pool.Forward("tools/call", msg.Params, 30*time.Second)
		if err != nil {
			writeJSON(w, sid, jsonrpc.Fail(msg.ID, -32000, err.Error(), nil))
			return
		}
		resp.ID = msg.ID
		writeJSON(w, sid, resp)
		return
	}

	if !s.cfg.DeltaFrozen {
		writeJSON(w, sid, jsonrpc.Fail(msg.ID, -32010, "delta is not frozen; run calibrate", nil))
		return
	}

	claimed, err := claimedFrom(r, params)
	if err != nil {
		writeJSON(w, sid, jsonrpc.Fail(msg.ID, -32012, err.Error(), map[string]any{"reason": "missing_claimed"}))
		return
	}

	var k, src string
	if s.cfg.RequirePeerSig {
		ver, err := identity.VerifyRequest(r, "tools/call", tool, identity.FormatClaimed(claimed), s.replay)
		if err != nil {
			s.logf("refuse bad_signature tool=%s entered_child=false err=%s", tool, err.Error())
			writeJSON(w, sid, jsonrpc.Fail(msg.ID, -32013, "bad_signature", map[string]any{
				"kind": "bad_signature", "reason": err.Error(), "entered_child": false,
			}))
			return
		}
		s.store.PutNonces(s.replay.Snapshot())
		k, src = ver.Key, ver.Source
	} else {
		k, src = identity.FromRequest(r)
		if k == "" {
			writeJSON(w, sid, jsonrpc.Fail(msg.ID, -32011, "missing identity", map[string]any{"reason": "missing_identity"}))
			return
		}
	}

	ticket := r.Header.Get("X-AFP-Ticket")
	if ticket == "" {
		ticket = metaTicket(params)
	}
	reqID := sid + "/" + jsonrpc.IDKey(msg.ID)

	s.admit.Lock()

	needMint := false
	receipt := strings.TrimSpace(r.Header.Get("X-AFP-Mint"))
	if s.cfg.UnseenFreezeOnIsolation && !s.store.Seen(k, s.cfg.Class) && s.store.AnyIsolated(s.cfg.Class, gate.Theta) {
		s.logf("refuse remint_freeze key=%s session=%s tool=%s entered_child=false", k, sid, tool)
		writeJSON(w, sid, jsonrpc.Fail(msg.ID, -32007, "remint_freeze", map[string]any{
			"kind": "remint_freeze", "reason": "unseen_during_isolation", "entered_child": false,
		}))
		s.admit.Unlock()
		return
	}
	if s.cfg.MintOnIsolation && !s.store.Seen(k, s.cfg.Class) && s.store.AnyIsolated(s.cfg.Class, gate.Theta) {
		if err := s.mints.Check(receipt, k); err != nil {
			s.logf("refuse mint_required key=%s session=%s tool=%s entered_child=false err=%s", k, sid, tool, err.Error())
			writeJSON(w, sid, jsonrpc.Fail(msg.ID, -32008, "mint_required", map[string]any{
				"kind": "mint_required", "reason": err.Error(), "entered_child": false, "mint_cost_ms": s.cfg.MintCostMS,
			}))
			s.admit.Unlock()
			return
		}
		needMint = true
	}

	occ := s.pool.Occupancy()
	s.gate.ObserveOccupied(occ)

	dec := s.gate.Decide(k, reqID, ticket, claimed)
	switch dec.Kind {
	case gate.Wait:
		writeJSON(w, sid, jsonrpc.Fail(msg.ID, -32001, "wait", map[string]any{
			"kind": "wait", "wait_ms": dec.WaitMS, "ticket": dec.Ticket, "score": dec.Score,
		}))
		s.admit.Unlock()
		return
	case gate.Isolate:
		s.logf("refuse isolate key=%s session=%s tool=%s score=%.4f", k, sid, tool, dec.Score)
		writeJSON(w, sid, jsonrpc.Fail(msg.ID, -32003, "isolate", map[string]any{
			"kind": "isolate", "reason": dec.Reason, "score": dec.Score, "entered_child": false,
		}))
		s.admit.Unlock()
		return
	case gate.RefuseCapacity:
		writeJSON(w, sid, jsonrpc.Fail(msg.ID, -32004, "refuse_capacity", map[string]any{
			"kind": "refuse_capacity", "reason": dec.Reason, "score": dec.Score, "occupied": occ,
		}))
		s.admit.Unlock()
		return
	case gate.DelayCapacity:
		writeJSON(w, sid, jsonrpc.Fail(msg.ID, -32005, "delay_capacity", map[string]any{
			"kind": "delay_capacity", "reason": dec.Reason, "score": dec.Score, "occupied": occ,
		}))
		s.admit.Unlock()
		return
	case gate.Allow:
	default:
		writeJSON(w, sid, jsonrpc.Fail(msg.ID, -32000, "deny", map[string]any{"kind": dec.Kind, "reason": dec.Reason}))
		s.admit.Unlock()
		return
	}

	if needMint {
		if err := s.mints.Spend(receipt, k); err != nil {
			writeJSON(w, sid, jsonrpc.Fail(msg.ID, -32008, "mint_required", map[string]any{
				"kind": "mint_required", "reason": err.Error(), "entered_child": false,
			}))
			s.admit.Unlock()
			return
		}
	}
	worker, workerID, acqErr := s.pool.Acquire()
	s.admit.Unlock()
	if acqErr != nil {
		writeJSON(w, sid, jsonrpc.Fail(msg.ID, -32004, "refuse_capacity", map[string]any{
			"kind": "refuse_capacity", "reason": "no_idle_worker", "entered_child": false,
		}))
		return
	}
	defer s.pool.Release(workerID)
	ceiling := time.Duration((claimed + s.cfg.Delta) * float64(time.Second))
	grace := time.Duration(s.cfg.GraceMS) * time.Millisecond
	s.logf("admit key=%s src=%s session=%s tool=%s claimed=%.4f ceiling=%.4f worker=%d", k, src, sid, tool, claimed, claimed+s.cfg.Delta, workerID)

	callParams := map[string]any{"name": tool, "arguments": params["arguments"]}
	if meta, ok := params["_meta"]; ok {
		callParams["_meta"] = meta
	}
	res, err := worker.Call("tools/call", callParams, ceiling, grace)
	status := gate.StatusCompleted
	if res.Aborted {
		status = gate.StatusAborted
	}
	settled := s.gate.Settle(k, reqID, claimed, res.Measured, s.cfg.Delta, status)
	s.gate.ObserveOccupied(s.pool.Occupancy())
	s.logf("settle key=%s status=%s measured=%.4f score=%.4f killed=%v", k, settled.Status, settled.Measured, settled.Score, res.Killed)

	if res.Aborted {
		writeJSON(w, sid, jsonrpc.Fail(msg.ID, -32006, "aborted_at_ceiling", map[string]any{
			"kind":     "aborted",
			"status":   gate.StatusAborted,
			"claimed":  claimed,
			"delta":    s.cfg.Delta,
			"measured": res.Measured,
			"score":    settled.Score,
			"killed":   res.Killed,
		}))
		return
	}
	if err != nil {
		writeJSON(w, sid, jsonrpc.Fail(msg.ID, -32000, err.Error(), nil))
		return
	}
	out := res.Msg
	out.ID = msg.ID
	writeJSON(w, sid, out)
}

func claimedFrom(r *http.Request, params map[string]any) (float64, error) {
	var headerClaim *float64
	if h := strings.TrimSpace(r.Header.Get("X-AFP-Claimed")); h != "" {
		v, err := strconv.ParseFloat(h, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid X-AFP-Claimed")
		}
		headerClaim = &v
	}
	var metaClaim *float64
	if meta, ok := params["_meta"].(map[string]any); ok {
		if afp, ok := meta["afp"].(map[string]any); ok {
			if v, err := gate.ParseClaimed(afp["claimed"]); err == nil {
				metaClaim = &v
			} else if afp["claimed"] != nil {
				return 0, err
			}
		}
	}
	switch {
	case headerClaim != nil && metaClaim != nil:
		if *headerClaim != *metaClaim {
			return 0, fmt.Errorf("claimed header and _meta disagree")
		}
		return gate.ParseClaimed(*headerClaim)
	case headerClaim != nil:
		return gate.ParseClaimed(*headerClaim)
	case metaClaim != nil:
		return *metaClaim, nil
	default:
		return 0, fmt.Errorf("missing claimed")
	}
}

func metaTicket(params map[string]any) string {
	meta, _ := params["_meta"].(map[string]any)
	if meta == nil {
		return ""
	}
	afp, _ := meta["afp"].(map[string]any)
	if afp == nil {
		return ""
	}
	t, _ := afp["ticket"].(string)
	return t
}

func (s *Server) hasSession(sid string) bool {
	s.sessions.Lock()
	defer s.sessions.Unlock()
	return s.live[sid]
}

func newSession() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func writeJSON(w http.ResponseWriter, sid string, msg jsonrpc.Message) {
	if sid != "" {
		w.Header().Set("Mcp-Session-Id", sid)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(msg)
}

