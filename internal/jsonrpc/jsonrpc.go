package jsonrpc

import (
	"encoding/json"
	"fmt"
)

type Message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *Error          `json:"error,omitempty"`
}

type Error struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

func (m Message) IsNotification() bool {
	return m.Method != "" && len(m.ID) == 0
}

func (m Message) IsRequest() bool {
	return m.Method != "" && len(m.ID) > 0
}

func IDKey(id json.RawMessage) string {
	if len(id) == 0 {
		return ""
	}
	return string(id)
}

func Encode(v any) ([]byte, error) {
	return json.Marshal(v)
}

func Result(id json.RawMessage, result any) Message {
	b, _ := json.Marshal(result)
	return Message{JSONRPC: "2.0", ID: id, Result: b}
}

func Fail(id json.RawMessage, code int, message string, data any) Message {
	var raw json.RawMessage
	if data != nil {
		raw, _ = json.Marshal(data)
	}
	return Message{JSONRPC: "2.0", ID: id, Error: &Error{Code: code, Message: message, Data: raw}}
}

func Parse(b []byte) (Message, error) {
	var m Message
	if err := json.Unmarshal(b, &m); err != nil {
		return m, err
	}
	if m.JSONRPC != "" && m.JSONRPC != "2.0" {
		return m, fmt.Errorf("unsupported jsonrpc version")
	}
	m.JSONRPC = "2.0"
	return m, nil
}
