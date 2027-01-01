package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"time"

	"afp-proxy/internal/jsonrpc"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	for {
		line, err := in.ReadBytes('\n')
		if err != nil {
			return
		}
		msg, err := jsonrpc.Parse(trim(line))
		if err != nil {
			continue
		}
		if msg.IsNotification() {
			continue
		}
		if !msg.IsRequest() {
			continue
		}
		resp := handle(msg)
		b, _ := json.Marshal(resp)
		fmt.Fprintf(os.Stdout, "%s\n", b)
	}
}

func handle(msg jsonrpc.Message) jsonrpc.Message {
	switch msg.Method {
	case "initialize":
		return jsonrpc.Result(msg.ID, map[string]any{
			"protocolVersion": "2025-03-26",
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "afp-demo-server", "version": "0.1.0"},
		})
	case "ping":
		return jsonrpc.Result(msg.ID, map[string]any{})
	case "tools/list":
		return jsonrpc.Result(msg.ID, map[string]any{
			"tools": []map[string]any{
				{"name": "ping", "description": "return immediately", "inputSchema": map[string]any{"type": "object"}},
				{"name": "work", "description": "sleep for ms", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"ms": map[string]any{"type": "integer"}}}},
				{"name": "hang", "description": "block until the process is killed", "inputSchema": map[string]any{"type": "object"}},
				{"name": "oom", "description": "allocate until the memory limit", "inputSchema": map[string]any{"type": "object"}},
				{"name": "cpu", "description": "spin until stopped", "inputSchema": map[string]any{"type": "object"}},
				{"name": "forkbomb", "description": "spawn children until the pids limit", "inputSchema": map[string]any{"type": "object"}},
			},
		})
	case "tools/call":
		return call(msg)
	default:
		return jsonrpc.Fail(msg.ID, -32601, "method not found", nil)
	}
}

func call(msg jsonrpc.Message) jsonrpc.Message {
	var params struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	_ = json.Unmarshal(msg.Params, &params)
	switch params.Name {
	case "ping":
		return toolText(msg.ID, "pong")
	case "work":
		ms := 0
		if params.Arguments != nil {
			switch v := params.Arguments["ms"].(type) {
			case float64:
				ms = int(v)
			}
		}
		if ms < 0 {
			ms = 0
		}
		time.Sleep(time.Duration(ms) * time.Millisecond)
		return toolText(msg.ID, fmt.Sprintf("slept %d ms", ms))
	case "hang":
		for {
			time.Sleep(time.Hour)
		}
	case "oom":
		var hold [][]byte
		for {
			chunk := make([]byte, 8<<20)
			for i := 0; i < len(chunk); i += 4096 {
				chunk[i] = 1
			}
			hold = append(hold, chunk)
		}
	case "cpu":
		for {
		}
	case "forkbomb":
		for {
			cmd := exec.Command("sleep", "30")
			_ = cmd.Start()
		}
	default:
		return jsonrpc.Fail(msg.ID, -32602, "unknown tool", nil)
	}
}

func toolText(id json.RawMessage, text string) jsonrpc.Message {
	return jsonrpc.Result(id, map[string]any{
		"content": []map[string]any{{"type": "text", "text": text}},
	})
}

func trim(b []byte) []byte {
	for len(b) > 0 && (b[len(b)-1] == '\n' || b[len(b)-1] == '\r') {
		b = b[:len(b)-1]
	}
	return b
}
