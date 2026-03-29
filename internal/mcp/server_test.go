package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Jacobo0312/shellport/internal/model"
	"github.com/Jacobo0312/shellport/internal/store"
)

func setup(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	store.DataDir = dir
	return dir
}

func writeSession(t *testing.T, dir string, s model.Session) {
	t.Helper()
	data, _ := json.MarshalIndent(s, "", "  ")
	os.WriteFile(filepath.Join(dir, "session.json"), data, 0600)
}

func writeHosts(t *testing.T, dir string, hosts []model.Host) {
	t.Helper()
	data, _ := json.MarshalIndent(model.HostsFile{Hosts: hosts}, "", "  ")
	os.WriteFile(filepath.Join(dir, "hosts.json"), data, 0600)
}

func activeSession() model.Session {
	return model.Session{
		Active:      true,
		ConnectedAt: time.Date(2025, 6, 15, 10, 0, 0, 0, time.UTC),
		Host:        "10.0.1.1",
		User:        "deploy",
		Port:        "22",
		SSHCommand:  "ssh deploy@10.0.1.1",
		OutputLines: []string{"line1", "line2", "line3", "line4", "line5"},
		CommandHistory: []model.Command{
			{Cmd: "ls -la", At: time.Date(2025, 6, 15, 10, 1, 0, 0, time.UTC)},
			{Cmd: "cd /var/log", At: time.Date(2025, 6, 15, 10, 2, 0, 0, time.UTC)},
			{Cmd: "tail -f app.log", At: time.Date(2025, 6, 15, 10, 3, 0, 0, time.UTC)},
		},
		CurrentDir:  "/var/log",
		LastCommand: "tail -f app.log",
	}
}

func sampleHosts() []model.Host {
	return []model.Host{
		{ID: "prod-web", Label: "Production Web", Host: "10.0.1.1", User: "deploy", Port: "22",
			IdentityFile: "/key", Tags: []string{"prod", "web"}, Note: "Main", CreatedAt: "2025-01-01"},
		{ID: "staging-db", Label: "Staging DB", Host: "10.0.2.1", User: "admin", Port: "2222",
			Tags: []string{"staging"}},
		{ID: "dev-box", Label: "Dev Box", Host: "192.168.1.100", User: "dev", Port: "22"},
	}
}

// --- ToolDefs ---

func TestToolDefs(t *testing.T) {
	defs := ToolDefs()
	if len(defs) != 5 {
		t.Fatalf("expected 5 tools, got %d", len(defs))
	}
}

// --- ErrResult ---

func TestErrResult(t *testing.T) {
	r := ErrResult("fail")
	if !r.IsError || r.Content[0].Text != "fail" {
		t.Error("unexpected result")
	}
}

// --- HandleTerminalGetSession ---

func TestGetSession_Active(t *testing.T) {
	dir := setup(t)
	writeSession(t, dir, activeSession())
	NowFunc = func() time.Time { return time.Date(2025, 6, 15, 11, 0, 0, 0, time.UTC) }
	defer func() { NowFunc = time.Now }()

	r := HandleTerminalGetSession()
	if r.IsError {
		t.Fatalf("error: %s", r.Content[0].Text)
	}
	if !strings.Contains(r.Content[0].Text, "10.0.1.1") {
		t.Error("missing host")
	}
}

func TestGetSession_Inactive(t *testing.T) {
	dir := setup(t)
	s := activeSession()
	s.Active = false
	writeSession(t, dir, s)

	r := HandleTerminalGetSession()
	if !r.IsError {
		t.Error("expected error")
	}
}

func TestGetSession_NoFile(t *testing.T) {
	setup(t)
	r := HandleTerminalGetSession()
	if !r.IsError {
		t.Error("expected error")
	}
}

// --- HandleTerminalGetOutput ---

func TestGetOutput_Default(t *testing.T) {
	dir := setup(t)
	writeSession(t, dir, activeSession())
	r := HandleTerminalGetOutput(nil)
	if r.IsError {
		t.Fatalf("error: %s", r.Content[0].Text)
	}
	if !strings.Contains(r.Content[0].Text, "line1") {
		t.Error("missing lines")
	}
}

func TestGetOutput_Limited(t *testing.T) {
	dir := setup(t)
	writeSession(t, dir, activeSession())
	r := HandleTerminalGetOutput(json.RawMessage(`{"lines":2}`))
	if strings.Contains(r.Content[0].Text, "line1") {
		t.Error("should not have line1")
	}
}

func TestGetOutput_ExceedsMax(t *testing.T) {
	dir := setup(t)
	writeSession(t, dir, activeSession())
	r := HandleTerminalGetOutput(json.RawMessage(`{"lines":999}`))
	if r.IsError {
		t.Error("unexpected error")
	}
}

func TestGetOutput_Inactive(t *testing.T) {
	dir := setup(t)
	s := activeSession()
	s.Active = false
	writeSession(t, dir, s)
	if !HandleTerminalGetOutput(nil).IsError {
		t.Error("expected error")
	}
}

func TestGetOutput_NoFile(t *testing.T) {
	setup(t)
	if !HandleTerminalGetOutput(nil).IsError {
		t.Error("expected error")
	}
}

func TestGetOutput_InvalidArgs(t *testing.T) {
	dir := setup(t)
	writeSession(t, dir, activeSession())
	r := HandleTerminalGetOutput(json.RawMessage(`{"lines":"bad"}`))
	if r.IsError {
		t.Error("should fallback, not error")
	}
}

// --- HandleTerminalGetHistory ---

func TestGetHistory_Default(t *testing.T) {
	dir := setup(t)
	writeSession(t, dir, activeSession())
	r := HandleTerminalGetHistory(nil)
	if !strings.Contains(r.Content[0].Text, "ls -la") {
		t.Error("missing cmd")
	}
}

func TestGetHistory_Limited(t *testing.T) {
	dir := setup(t)
	writeSession(t, dir, activeSession())
	r := HandleTerminalGetHistory(json.RawMessage(`{"limit":1}`))
	if strings.Contains(r.Content[0].Text, "ls -la") {
		t.Error("should not have first cmd")
	}
}

func TestGetHistory_Empty(t *testing.T) {
	dir := setup(t)
	s := activeSession()
	s.CommandHistory = nil
	writeSession(t, dir, s)
	r := HandleTerminalGetHistory(nil)
	if r.Content[0].Text != "No commands recorded yet." {
		t.Errorf("got: %s", r.Content[0].Text)
	}
}

func TestGetHistory_ExceedsMax(t *testing.T) {
	dir := setup(t)
	writeSession(t, dir, activeSession())
	r := HandleTerminalGetHistory(json.RawMessage(`{"limit":999}`))
	if r.IsError {
		t.Error("unexpected error")
	}
}

func TestGetHistory_Inactive(t *testing.T) {
	dir := setup(t)
	s := activeSession()
	s.Active = false
	writeSession(t, dir, s)
	if !HandleTerminalGetHistory(nil).IsError {
		t.Error("expected error")
	}
}

func TestGetHistory_NoFile(t *testing.T) {
	setup(t)
	if !HandleTerminalGetHistory(nil).IsError {
		t.Error("expected error")
	}
}

func TestGetHistory_InvalidArgs(t *testing.T) {
	dir := setup(t)
	writeSession(t, dir, activeSession())
	r := HandleTerminalGetHistory(json.RawMessage(`{"limit":"bad"}`))
	if r.IsError {
		t.Error("should fallback")
	}
}

// --- HandleHostsList ---

func TestHostsList_All(t *testing.T) {
	dir := setup(t)
	writeHosts(t, dir, sampleHosts())
	r := HandleHostsList(nil)
	if !strings.Contains(r.Content[0].Text, "Production Web") {
		t.Error("missing host")
	}
}

func TestHostsList_TagFilter(t *testing.T) {
	dir := setup(t)
	writeHosts(t, dir, sampleHosts())
	r := HandleHostsList(json.RawMessage(`{"tag":"prod"}`))
	if strings.Contains(r.Content[0].Text, "Staging") {
		t.Error("should not have staging")
	}
}

func TestHostsList_TagCaseInsensitive(t *testing.T) {
	dir := setup(t)
	writeHosts(t, dir, sampleHosts())
	r := HandleHostsList(json.RawMessage(`{"tag":"PROD"}`))
	if !strings.Contains(r.Content[0].Text, "Production") {
		t.Error("case insensitive failed")
	}
}

func TestHostsList_NoMatch(t *testing.T) {
	dir := setup(t)
	writeHosts(t, dir, sampleHosts())
	r := HandleHostsList(json.RawMessage(`{"tag":"nope"}`))
	if r.Content[0].Text != "No hosts found." {
		t.Errorf("got: %s", r.Content[0].Text)
	}
}

func TestHostsList_Empty(t *testing.T) {
	dir := setup(t)
	writeHosts(t, dir, nil)
	r := HandleHostsList(nil)
	if r.Content[0].Text != "No hosts found." {
		t.Errorf("got: %s", r.Content[0].Text)
	}
}

func TestHostsList_NoFile(t *testing.T) {
	setup(t)
	if !HandleHostsList(nil).IsError {
		t.Error("expected error")
	}
}

func TestHostsList_Note(t *testing.T) {
	dir := setup(t)
	writeHosts(t, dir, sampleHosts())
	r := HandleHostsList(nil)
	if !strings.Contains(r.Content[0].Text, "Main") {
		t.Error("missing note")
	}
}

func TestHostsList_InvalidArgs(t *testing.T) {
	dir := setup(t)
	writeHosts(t, dir, sampleHosts())
	r := HandleHostsList(json.RawMessage(`{"tag":123}`))
	if r.IsError {
		t.Error("should ignore bad args")
	}
}

// --- HandleHostsGet ---

func TestShellQuote(t *testing.T) {
	cases := []struct{ in, want string }{
		{"simple", "'simple'"},
		{"/path/to/key", "'/path/to/key'"},
		{"it's a test", `'it'\''s a test'`},
		{"has spaces", "'has spaces'"},
		{"semi;colon", "'semi;colon'"},
	}
	for _, tc := range cases {
		got := shellQuote(tc.in)
		if got != tc.want {
			t.Errorf("shellQuote(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestHostsGet_Found(t *testing.T) {
	dir := setup(t)
	writeHosts(t, dir, sampleHosts())
	r := HandleHostsGet(json.RawMessage(`{"id":"prod-web"}`))
	if r.IsError {
		t.Fatalf("error: %s", r.Content[0].Text)
	}
	if !strings.Contains(r.Content[0].Text, "Production Web") {
		t.Error("missing label")
	}
}

func TestHostsGet_CustomPort(t *testing.T) {
	dir := setup(t)
	writeHosts(t, dir, sampleHosts())
	r := HandleHostsGet(json.RawMessage(`{"id":"staging-db"}`))
	if !strings.Contains(r.Content[0].Text, "-p 2222") {
		t.Error("missing port")
	}
}

func TestHostsGet_NotFound(t *testing.T) {
	dir := setup(t)
	writeHosts(t, dir, sampleHosts())
	r := HandleHostsGet(json.RawMessage(`{"id":"nope"}`))
	if !r.IsError || !strings.Contains(r.Content[0].Text, "not found") {
		t.Error("expected not found")
	}
}

func TestHostsGet_NilArgs(t *testing.T) {
	if !HandleHostsGet(nil).IsError {
		t.Error("expected error")
	}
}

func TestHostsGet_EmptyID(t *testing.T) {
	if !HandleHostsGet(json.RawMessage(`{"id":""}`)).IsError {
		t.Error("expected error")
	}
}

func TestHostsGet_InvalidJSON(t *testing.T) {
	if !HandleHostsGet(json.RawMessage(`{bad}`)).IsError {
		t.Error("expected error")
	}
}

func TestHostsGet_NoFile(t *testing.T) {
	setup(t)
	if !HandleHostsGet(json.RawMessage(`{"id":"x"}`)).IsError {
		t.Error("expected error")
	}
}

func TestHostsGet_DefaultPort(t *testing.T) {
	dir := setup(t)
	writeHosts(t, dir, sampleHosts())
	r := HandleHostsGet(json.RawMessage(`{"id":"dev-box"}`))
	if strings.Contains(r.Content[0].Text, "-p 22") {
		t.Error("should not show -p 22")
	}
}

// --- HandleRequest ---

func TestHandleRequest_Initialize(t *testing.T) {
	resp := HandleRequest(Request{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "initialize"})
	if resp == nil || resp.Error != nil {
		t.Error("bad response")
	}
}

func TestHandleRequest_Notification(t *testing.T) {
	resp := HandleRequest(Request{Method: "notifications/initialized"})
	if resp != nil {
		t.Error("expected nil")
	}
}

func TestHandleRequest_ToolsList(t *testing.T) {
	resp := HandleRequest(Request{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "tools/list"})
	if resp == nil || resp.Error != nil {
		t.Error("bad response")
	}
}

func TestHandleRequest_ToolsCall(t *testing.T) {
	dir := setup(t)
	writeHosts(t, dir, sampleHosts())

	params, _ := json.Marshal(ToolCallParams{Name: "hosts_list"})
	resp := HandleRequest(Request{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "tools/call", Params: params})
	if resp == nil || resp.Error != nil {
		t.Error("bad response")
	}
}

func TestHandleRequest_ToolsCall_Unknown(t *testing.T) {
	params, _ := json.Marshal(ToolCallParams{Name: "nope"})
	resp := HandleRequest(Request{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "tools/call", Params: params})
	r := resp.Result.(ToolResult)
	if !r.IsError {
		t.Error("expected error")
	}
}

func TestHandleRequest_ToolsCall_BadParams(t *testing.T) {
	resp := HandleRequest(Request{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "tools/call", Params: json.RawMessage(`{bad}`)})
	if resp.Error == nil || resp.Error.Code != -32602 {
		t.Error("expected invalid params")
	}
}

func TestHandleRequest_MethodNotFound(t *testing.T) {
	resp := HandleRequest(Request{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "nope"})
	if resp.Error == nil || resp.Error.Code != -32601 {
		t.Error("expected method not found")
	}
}

func TestHandleRequest_UnknownNoID(t *testing.T) {
	resp := HandleRequest(Request{Method: "nope"})
	if resp != nil {
		t.Error("expected nil")
	}
}

func TestHandleRequest_AllTools(t *testing.T) {
	dir := setup(t)
	writeSession(t, dir, activeSession())
	writeHosts(t, dir, sampleHosts())
	NowFunc = func() time.Time { return time.Date(2025, 6, 15, 11, 0, 0, 0, time.UTC) }
	defer func() { NowFunc = time.Now }()

	for _, tc := range []struct{ name, args string }{
		{"terminal_get_session", "{}"},
		{"terminal_get_output", `{"lines":10}`},
		{"terminal_get_history", `{"limit":5}`},
		{"hosts_list", `{"tag":"prod"}`},
		{"hosts_get", `{"id":"prod-web"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			params, _ := json.Marshal(ToolCallParams{Name: tc.name, Arguments: json.RawMessage(tc.args)})
			resp := HandleRequest(Request{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "tools/call", Params: params})
			if resp == nil || resp.Error != nil {
				t.Fatalf("bad resp for %s", tc.name)
			}
		})
	}
}

// --- WriteResponse ---

func TestWriteResponse_OK(t *testing.T) {
	var buf bytes.Buffer
	err := WriteResponse(&buf, &Response{JSONRPC: "2.0", ID: json.RawMessage(`1`), Result: "ok"})
	if err != nil {
		t.Fatal(err)
	}
	var r Response
	if json.Unmarshal(buf.Bytes(), &r) != nil || r.JSONRPC != "2.0" {
		t.Error("bad json")
	}
}

func TestWriteResponse_MarshalError(t *testing.T) {
	err := WriteResponse(&bytes.Buffer{}, &Response{Result: make(chan int)})
	if err == nil {
		t.Error("expected error")
	}
}

type errWriter struct{}

func (errWriter) Write([]byte) (int, error) { return 0, fmt.Errorf("fail") }

func TestWriteResponse_WriterError(t *testing.T) {
	if WriteResponse(errWriter{}, &Response{JSONRPC: "2.0"}) == nil {
		t.Error("expected error")
	}
}

// --- Serve ---

func TestServe_Full(t *testing.T) {
	dir := setup(t)
	writeSession(t, dir, activeSession())
	writeHosts(t, dir, sampleHosts())
	NowFunc = func() time.Time { return time.Date(2025, 6, 15, 11, 0, 0, 0, time.UTC) }
	defer func() { NowFunc = time.Now }()

	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize"}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := Serve(strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
}

func TestServe_ParseError(t *testing.T) {
	var out bytes.Buffer
	Serve(strings.NewReader("bad json\n"), &out)
	var r Response
	json.Unmarshal(out.Bytes(), &r)
	if r.Error == nil || r.Error.Code != -32700 {
		t.Error("expected parse error")
	}
}

func TestServe_EmptyLines(t *testing.T) {
	var out bytes.Buffer
	Serve(strings.NewReader("\n  \n\n"), &out)
	if out.Len() != 0 {
		t.Error("expected no output")
	}
}

func TestServe_WriteError(t *testing.T) {
	err := Serve(strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`+"\n"), errWriter{})
	if err == nil {
		t.Error("expected error")
	}
}

func TestServe_WriteErrorOnParseError(t *testing.T) {
	err := Serve(strings.NewReader("bad\n"), errWriter{})
	if err == nil {
		t.Error("expected error")
	}
}

// --- PromptDefs ---

func TestPromptDefs(t *testing.T) {
	defs := PromptDefs()
	if len(defs) != 3 {
		t.Fatalf("expected 3 prompts, got %d", len(defs))
	}
	names := map[string]bool{}
	for _, d := range defs {
		names[d.Name] = true
	}
	for _, want := range []string{"session-overview", "remote-help", "host-lookup"} {
		if !names[want] {
			t.Errorf("missing prompt: %s", want)
		}
	}
}

// --- HandleGetPrompt ---

func TestGetPrompt_SessionOverview(t *testing.T) {
	r, err := HandleGetPrompt("session-overview", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(r.Messages) == 0 {
		t.Error("expected messages")
	}
	if !strings.Contains(r.Messages[0].Content.Text, "terminal_get_session") {
		t.Error("missing tool reference in session-overview prompt")
	}
}

func TestGetPrompt_RemoteHelp(t *testing.T) {
	args := map[string]string{"task": "how do I check disk usage?"}
	r, err := HandleGetPrompt("remote-help", args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(r.Messages[0].Content.Text, "how do I check disk usage?") {
		t.Error("task not injected into prompt")
	}
	if !strings.Contains(r.Messages[0].Content.Text, "terminal_get_session") {
		t.Error("missing tool reference")
	}
}

func TestGetPrompt_RemoteHelp_MissingTask(t *testing.T) {
	_, err := HandleGetPrompt("remote-help", nil)
	if err == nil {
		t.Error("expected error for missing required arg")
	}
}

func TestGetPrompt_HostLookup_WithName(t *testing.T) {
	args := map[string]string{"host_name": "seek-infra"}
	r, err := HandleGetPrompt("host-lookup", args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(r.Messages[0].Content.Text, "seek-infra") {
		t.Error("host_name not injected into prompt")
	}
}

func TestGetPrompt_HostLookup_NoName(t *testing.T) {
	r, err := HandleGetPrompt("host-lookup", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(r.Messages[0].Content.Text, "hosts_list") {
		t.Error("missing hosts_list reference")
	}
}

func TestGetPrompt_Unknown(t *testing.T) {
	_, err := HandleGetPrompt("nonexistent", nil)
	if err == nil {
		t.Error("expected error for unknown prompt")
	}
}

// --- HandleRequest: prompts ---

func TestHandleRequest_PromptsList(t *testing.T) {
	resp := HandleRequest(Request{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "prompts/list"})
	if resp == nil || resp.Error != nil {
		t.Fatal("bad response")
	}
	result, ok := resp.Result.(PromptsListResult)
	if !ok {
		t.Fatalf("unexpected result type: %T", resp.Result)
	}
	if len(result.Prompts) != 3 {
		t.Errorf("expected 3 prompts, got %d", len(result.Prompts))
	}
}

func TestHandleRequest_PromptsGet_OK(t *testing.T) {
	params, _ := json.Marshal(GetPromptParams{Name: "session-overview"})
	resp := HandleRequest(Request{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "prompts/get", Params: params})
	if resp == nil || resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}
}

func TestHandleRequest_PromptsGet_WithArgs(t *testing.T) {
	params, _ := json.Marshal(GetPromptParams{
		Name:      "remote-help",
		Arguments: map[string]string{"task": "check logs"},
	})
	resp := HandleRequest(Request{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "prompts/get", Params: params})
	if resp == nil || resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}
}

func TestHandleRequest_PromptsGet_UnknownPrompt(t *testing.T) {
	params, _ := json.Marshal(GetPromptParams{Name: "nope"})
	resp := HandleRequest(Request{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "prompts/get", Params: params})
	if resp == nil || resp.Error == nil {
		t.Error("expected RPC error for unknown prompt")
	}
}

func TestHandleRequest_PromptsGet_BadParams(t *testing.T) {
	resp := HandleRequest(Request{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "prompts/get", Params: json.RawMessage(`{bad}`)})
	if resp.Error == nil || resp.Error.Code != -32602 {
		t.Error("expected invalid params error")
	}
}

func TestHandleRequest_Initialize_HasPromptsCap(t *testing.T) {
	resp := HandleRequest(Request{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "initialize"})
	if resp == nil || resp.Error != nil {
		t.Fatal("bad response")
	}
	result, ok := resp.Result.(InitializeResult)
	if !ok {
		t.Fatalf("unexpected result type: %T", resp.Result)
	}
	if result.Capabilities.Prompts == nil {
		t.Error("expected prompts capability in initialize response")
	}
}
