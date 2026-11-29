package mcp

import "encoding/json"

const (
	ParseError     = -32700
	InvalidRequest = -32600
	MethodNotFound = -32601
	InvalidParams  = -32602
	InternalError  = -32603
)

type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

func (r *Request) IsNotification() bool {
	return r.ID == nil || string(r.ID) == "" || string(r.ID) == "null"
}

type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

type RPCError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

func NewResponse(id json.RawMessage, result any) Response {
	data, _ := json.Marshal(result)
	return Response{
		JSONRPC: "2.0",
		ID:      id,
		Result:  data,
	}
}

func NewError(id json.RawMessage, code int, msg string) Response {
	return Response{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &RPCError{Code: code, Message: msg},
	}
}

func NewErrorWithData(id json.RawMessage, code int, msg string, data any) Response {
	d, _ := json.Marshal(data)
	return Response{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &RPCError{Code: code, Message: msg, Data: d},
	}
}

func NewNotification(method string, params any) Request {
	var p json.RawMessage
	if params != nil {
		p, _ = json.Marshal(params)
	}
	return Request{
		JSONRPC: "2.0",
		Method:  method,
		Params:  p,
	}
}
