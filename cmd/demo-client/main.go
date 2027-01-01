package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"afp-proxy/internal/identity"
	"afp-proxy/internal/jsonrpc"
)

func main() {
	mode := flag.String("mode", "http", "http or stdio")
	url := flag.String("url", "http://127.0.0.1:8787/mcp", "proxy url")
	server := flag.String("server", "./demo-server", "stdio server")
	key := flag.String("key", "", "peer key")
	claimed := flag.Float64("claimed", 0, "claimed seconds")
	tool := flag.String("tool", "ping", "tool name")
	ms := flag.Int("ms", 0, "work milliseconds")
	session := flag.String("session", "", "reuse or print session")
	timeout := flag.Duration("timeout", 5*time.Second, "http timeout")
	stdioHangThenPing := flag.Bool("stdio-hang-then-ping", false, "baseline: hang then ping on one stdio server")
	doMint := flag.Bool("mint", false, "request a mint receipt before tools/call")
	mintWait := flag.Bool("mint-wait", true, "wait for mint maturity")
	priv := flag.String("priv", "", "ed25519 private key hex")
	argsJSON := flag.String("args", "", "tools/call arguments JSON")
	forgeKey := flag.String("forge-key", "", "present this public key while signing with --priv")
	reuseNonce := flag.String("reuse-nonce", "", "reuse a nonce to test replay")
	receiptFlag := flag.String("receipt", "", "existing mint receipt")
	flag.Parse()

	if *stdioHangThenPing {
		if err := runStdioBaseline(*server, *timeout); err != nil {
			fmt.Fprintf(os.Stderr, "baseline_error %v\n", err)
			os.Exit(1)
		}
		return
	}
	if *mode == "stdio" {
		if err := runStdioCall(*server, *tool, *ms, *timeout); err != nil {
			fmt.Fprintf(os.Stderr, "stdio_error %v\n", err)
			os.Exit(1)
		}
		return
	}
	if err := runHTTP(*url, *key, *claimed, *tool, *ms, *session, *timeout, *doMint, *mintWait, *priv, *argsJSON, *forgeKey, *reuseNonce, *receiptFlag); err != nil {
		fmt.Fprintf(os.Stderr, "http_error %v\n", err)
		os.Exit(1)
	}
}

func runStdioBaseline(server string, timeout time.Duration) error {
	cmd := exec.Command(server)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	defer func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}()
	r := bufio.NewReader(stdout)
	if err := stdioInit(stdin, r); err != nil {
		return err
	}
	fmt.Println("baseline_hang_sent")
	if err := writeRPC(stdin, 3, "tools/call", map[string]any{"name": "hang", "arguments": map[string]any{}}); err != nil {
		return err
	}
	time.Sleep(100 * time.Millisecond)
	fmt.Println("baseline_ping_sent")
	if err := writeRPC(stdin, 4, "tools/call", map[string]any{"name": "ping", "arguments": map[string]any{}}); err != nil {
		return err
	}
	done := make(chan jsonrpc.Message, 2)
	go func() {
		for {
			line, err := r.ReadBytes('\n')
			if err != nil {
				return
			}
			msg, err := jsonrpc.Parse(bytes.TrimSpace(line))
			if err != nil {
				continue
			}
			done <- msg
		}
	}()
	deadline := time.After(timeout)
	gotPing := false
	for {
		select {
		case msg := <-done:
			fmt.Printf("baseline_recv id=%s error=%v\n", string(msg.ID), msg.Error != nil)
			if string(msg.ID) == "4" {
				gotPing = true
			}
		case <-deadline:
			fmt.Printf("baseline_ping_completed %v\n", gotPing)
			if gotPing {
				return fmt.Errorf("honest ping completed while hang was running")
			}
			fmt.Println("baseline_host_blocked true")
			return nil
		}
	}
}

func runStdioCall(server, tool string, ms int, timeout time.Duration) error {
	cmd := exec.Command(server)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	defer func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}()
	r := bufio.NewReader(stdout)
	if err := stdioInit(stdin, r); err != nil {
		return err
	}
	args := map[string]any{}
	if tool == "work" {
		args["ms"] = ms
	}
	if err := writeRPC(stdin, 3, "tools/call", map[string]any{"name": tool, "arguments": args}); err != nil {
		return err
	}
	msg, err := readRPC(r, timeout)
	if err != nil {
		return err
	}
	fmt.Printf("stdio_result %s\n", must(msg))
	return nil
}

func stdioInit(stdin io.Writer, r *bufio.Reader) error {
	if err := writeRPC(stdin, 1, "initialize", map[string]any{
		"protocolVersion": "2025-03-26",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "demo-client", "version": "0.1.0"},
	}); err != nil {
		return err
	}
	if _, err := readRPC(r, 3*time.Second); err != nil {
		return err
	}
	note, _ := json.Marshal(jsonrpc.Message{JSONRPC: "2.0", Method: "notifications/initialized"})
	_, err := stdin.Write(append(note, '\n'))
	return err
}

func mintURL(mcpURL string) string {
	if strings.HasSuffix(mcpURL, "/mcp") {
		return strings.TrimSuffix(mcpURL, "/mcp") + "/mint"
	}
	return mcpURL + "/mint"
}

func requestMint(client *http.Client, mcpURL, key string, wait bool) (string, error) {
	body, _ := json.Marshal(map[string]any{"key": key})
	req, _ := http.NewRequest(http.MethodPost, mintURL(mcpURL), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("X-AFP-Peer-Key", key)
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("mint status %d: %s", resp.StatusCode, raw)
	}
	var out struct {
		Receipt    string `json:"receipt"`
		MintCostMS int    `json:"mint_cost_ms"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", err
	}
	fmt.Printf("mint receipt=%s cost_ms=%d wait=%v\n", out.Receipt, out.MintCostMS, wait)
	if wait {
		time.Sleep(time.Duration(out.MintCostMS+20) * time.Millisecond)
	}
	return out.Receipt, nil
}

func runHTTP(url, key string, claimed float64, tool string, ms int, session string, timeout time.Duration, doMint, mintWait bool, privHex, argsJSON, forgeKey, reuseNonce, givenReceipt string) error {
	client := &http.Client{Timeout: timeout}
	sid := session
	if sid == "" {
		initBody := rpc(1, "initialize", map[string]any{
			"protocolVersion": "2025-03-26",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "demo-client", "version": "0.1.0"},
		})
		req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(initBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if key != "" {
			req.Header.Set("X-AFP-Peer-Key", key)
		}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		sid = resp.Header.Get("Mcp-Session-Id")
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Printf("session %s\n", sid)
		fmt.Printf("initialize %s\n", bytes.TrimSpace(body))
		note := rpcNotify("notifications/initialized")
		nreq, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(note))
		nreq.Header.Set("Content-Type", "application/json")
		nreq.Header.Set("Accept", "application/json, text/event-stream")
		nreq.Header.Set("Mcp-Session-Id", sid)
		nresp, err := client.Do(nreq)
		if err != nil {
			return err
		}
		nresp.Body.Close()
	} else {
		fmt.Printf("session %s\n", sid)
	}

	receipt := givenReceipt
	if doMint {
		var err error
		receipt, err = requestMint(client, url, key, mintWait)
		if err != nil {
			return err
		}
	}

	args := map[string]any{}
	if tool == "work" {
		args["ms"] = ms
	}
	if strings.TrimSpace(argsJSON) != "" {
		if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
			return err
		}
	}
	claimedText := identity.FormatClaimed(claimed)
	params := map[string]any{
		"name":      tool,
		"arguments": args,
		"_meta":     map[string]any{"afp": map[string]any{"claimed": claimed}},
	}

	var last jsonrpc.Message
	for attempt := 0; attempt < 4; attempt++ {
		body := rpc(10+attempt, "tools/call", params)
		req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		req.Header.Set("Mcp-Session-Id", sid)
		peer := key
		if forgeKey != "" {
			peer = forgeKey
		}
		if peer != "" {
			req.Header.Set("X-AFP-Peer-Key", peer)
		}
		if claimed > 0 {
			req.Header.Set("X-AFP-Claimed", claimedText)
		}
		if privHex != "" {
			priv, err := identity.ParsePrivate(privHex)
			if err != nil {
				return err
			}
			ts := fmt.Sprintf("%d", time.Now().UnixMilli())
			nonce := reuseNonce
			if nonce == "" {
				nonce = fmt.Sprintf("%d-%d", time.Now().UnixNano(), attempt)
			}
			sig := identity.Sign(priv, "tools/call", tool, claimedText, ts, nonce)
			req.Header.Set("X-AFP-Timestamp", ts)
			req.Header.Set("X-AFP-Nonce", nonce)
			req.Header.Set("X-AFP-Signature", sig)
			fmt.Printf("signed nonce=%s\n", nonce)
		}
		if receipt != "" {
			req.Header.Set("X-AFP-Mint", receipt)
		}
		if t := ticketOf(last); t != "" {
			req.Header.Set("X-AFP-Ticket", t)
			meta := params["_meta"].(map[string]any)
			afp := meta["afp"].(map[string]any)
			afp["ticket"] = t
			params["_meta"] = meta
		}
		start := time.Now()
		resp, err := client.Do(req)
		elapsed := time.Since(start).Seconds()
		if err != nil {
			fmt.Printf("call_error elapsed=%.4f err=%v\n", elapsed, err)
			return err
		}
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		msg, err := jsonrpc.Parse(bytes.TrimSpace(raw))
		if err != nil {
			return fmt.Errorf("parse %s: %w", raw, err)
		}
		last = msg
		fmt.Printf("call_http status=%d elapsed=%.4f body=%s\n", resp.StatusCode, elapsed, bytes.TrimSpace(raw))
		if msg.Error != nil && msg.Error.Message == "wait" {
			wait := waitMS(msg)
			time.Sleep(time.Duration(wait+5) * time.Millisecond)
			continue
		}
		if msg.Error != nil {
			fmt.Printf("call_refused message=%s\n", msg.Error.Message)
			return nil
		}
		fmt.Println("call_completed true")
		return nil
	}
	return fmt.Errorf("wait retries exhausted")
}

func ticketOf(msg jsonrpc.Message) string {
	if msg.Error == nil || len(msg.Error.Data) == 0 {
		return ""
	}
	var data map[string]any
	if json.Unmarshal(msg.Error.Data, &data) != nil {
		return ""
	}
	t, _ := data["ticket"].(string)
	return t
}

func waitMS(msg jsonrpc.Message) int64 {
	var data map[string]any
	_ = json.Unmarshal(msg.Error.Data, &data)
	switch v := data["wait_ms"].(type) {
	case float64:
		return int64(v)
	default:
		return 40
	}
}

func rpc(id int, method string, params any) []byte {
	raw, _ := json.Marshal(params)
	idb, _ := json.Marshal(id)
	b, _ := json.Marshal(jsonrpc.Message{JSONRPC: "2.0", ID: idb, Method: method, Params: raw})
	return b
}

func rpcNotify(method string) []byte {
	b, _ := json.Marshal(jsonrpc.Message{JSONRPC: "2.0", Method: method})
	return b
}

func writeRPC(w io.Writer, id int, method string, params any) error {
	_, err := w.Write(append(rpc(id, method, params), '\n'))
	return err
}

func readRPC(r *bufio.Reader, timeout time.Duration) (jsonrpc.Message, error) {
	type out struct {
		msg jsonrpc.Message
		err error
	}
	ch := make(chan out, 1)
	go func() {
		line, err := r.ReadBytes('\n')
		if err != nil {
			ch <- out{err: err}
			return
		}
		msg, err := jsonrpc.Parse(bytes.TrimSpace(line))
		ch <- out{msg: msg, err: err}
	}()
	select {
	case got := <-ch:
		return got.msg, got.err
	case <-time.After(timeout):
		return jsonrpc.Message{}, fmt.Errorf("timeout")
	}
}

func must(msg jsonrpc.Message) string {
	b, _ := json.Marshal(msg)
	return string(b)
}
