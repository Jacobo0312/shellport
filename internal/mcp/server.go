package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// HandleRequest processes a single JSON-RPC request.
// Returns nil for notifications (no response expected).
func HandleRequest(req Request) *Response {
	switch req.Method {
	case "initialize":
		return &Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: InitializeResult{
				ProtocolVersion: "2024-11-05",
				ServerInfo:      ServerInfo{Name: "shellport", Version: "1.0.0"},
				Capabilities:    Caps{Tools: map[string]any{}, Prompts: map[string]any{}},
			},
		}

	case "notifications/initialized":
		return nil

	case "tools/list":
		return &Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  ToolsListResult{Tools: ToolDefs()},
		}

	case "prompts/list":
		return &Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  PromptsListResult{Prompts: PromptDefs()},
		}

	case "prompts/get":
		var params GetPromptParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return &Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &RPCError{Code: -32602, Message: "Invalid params"},
			}
		}
		result, err := HandleGetPrompt(params.Name, params.Arguments)
		if err != nil {
			return &Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &RPCError{Code: -32602, Message: err.Error()},
			}
		}
		return &Response{JSONRPC: "2.0", ID: req.ID, Result: result}

	case "tools/call":
		var params ToolCallParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return &Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &RPCError{Code: -32602, Message: "Invalid params"},
			}
		}

		var result ToolResult
		switch params.Name {
		case "terminal_get_session":
			result = HandleTerminalGetSession()
		case "terminal_get_output":
			result = HandleTerminalGetOutput(params.Arguments)
		case "terminal_get_history":
			result = HandleTerminalGetHistory(params.Arguments)
		case "hosts_list":
			result = HandleHostsList(params.Arguments)
		case "hosts_get":
			result = HandleHostsGet(params.Arguments)
		default:
			result = ErrResult(fmt.Sprintf("Unknown tool: %s", params.Name))
		}
		return &Response{JSONRPC: "2.0", ID: req.ID, Result: result}

	default:
		if req.ID != nil {
			return &Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &RPCError{Code: -32601, Message: "Method not found"},
			}
		}
		return nil
	}
}

// WriteResponse marshals and writes a single JSON-RPC response.
func WriteResponse(w io.Writer, resp *Response) error {
	data, err := json.Marshal(resp)
	if err != nil {
		return fmt.Errorf("marshaling response: %w", err)
	}
	_, err = fmt.Fprintln(w, string(data))
	return err
}

// Serve reads JSON-RPC requests from r and writes responses to w.
func Serve(r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		var req Request
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			resp := &Response{
				JSONRPC: "2.0",
				Error:   &RPCError{Code: -32700, Message: "Parse error"},
			}
			if err := WriteResponse(w, resp); err != nil {
				return fmt.Errorf("writing parse error response: %w", err)
			}
			continue
		}

		resp := HandleRequest(req)
		if resp == nil {
			continue
		}
		if err := WriteResponse(w, resp); err != nil {
			return fmt.Errorf("writing response: %w", err)
		}
	}
	return scanner.Err()
}
