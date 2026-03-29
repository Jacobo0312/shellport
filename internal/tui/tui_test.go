package tui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Jacobo0312/shellport/internal/model"
	"github.com/Jacobo0312/shellport/internal/store"
	tea "github.com/charmbracelet/bubbletea"
)

func setup(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	store.DataDir = dir
	return dir
}

func writeHosts(t *testing.T, dir string, hosts []model.Host) {
	t.Helper()
	data, _ := json.MarshalIndent(model.HostsFile{Hosts: hosts}, "", "  ")
	os.WriteFile(filepath.Join(dir, "hosts.json"), data, 0600)
}

func hosts3() []model.Host {
	return []model.Host{
		{ID: "prod-web", Label: "Production Web", Host: "10.0.1.1", User: "deploy", Port: "22", Tags: []string{"prod", "web"}},
		{ID: "staging-db", Label: "Staging DB", Host: "10.0.2.1", User: "admin", Port: "2222", Tags: []string{"staging"}},
		{ID: "dev-box", Label: "Dev Box", Host: "192.168.1.100", User: "dev", Port: "22"},
	}
}

func m3() Model {
	h := hosts3()
	return Model{Hosts: h, Filtered: h, Width: 80, Height: 24}
}

func key(k string) tea.KeyMsg {
	switch k {
	case "up":
		return tea.KeyMsg(tea.Key{Type: tea.KeyUp})
	case "down":
		return tea.KeyMsg(tea.Key{Type: tea.KeyDown})
	case "home":
		return tea.KeyMsg(tea.Key{Type: tea.KeyHome})
	case "end":
		return tea.KeyMsg(tea.Key{Type: tea.KeyEnd})
	case "enter":
		return tea.KeyMsg(tea.Key{Type: tea.KeyEnter})
	case "backspace":
		return tea.KeyMsg(tea.Key{Type: tea.KeyBackspace})
	case "esc":
		return tea.KeyMsg(tea.Key{Type: tea.KeyEscape})
	case "ctrl+c":
		return tea.KeyMsg(tea.Key{Type: tea.KeyCtrlC})
	case "ctrl+a":
		return tea.KeyMsg(tea.Key{Type: tea.KeyCtrlA})
	default:
		return tea.KeyMsg(tea.Key{Type: tea.KeyRunes, Runes: []rune(k)})
	}
}

// --- New ---

func TestNew_Success(t *testing.T) {
	dir := setup(t)
	writeHosts(t, dir, hosts3())

	m := New()
	if m.Err != nil {
		t.Fatalf("unexpected error: %v", m.Err)
	}
	if len(m.Hosts) != 3 {
		t.Errorf("expected 3 hosts, got %d", len(m.Hosts))
	}
}

func TestNew_Error(t *testing.T) {
	setup(t) // empty dir
	m := New()
	if m.Err == nil {
		t.Fatal("expected error")
	}
}

// --- Init ---

func TestInit(t *testing.T) {
	m := m3()
	if m.Init() != nil {
		t.Error("expected nil cmd")
	}
}

// --- Update: WindowSizeMsg ---

func TestUpdate_WindowSize(t *testing.T) {
	m := m3()
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	um := updated.(Model)
	if um.Width != 120 || um.Height != 40 {
		t.Errorf("got %dx%d", um.Width, um.Height)
	}
}

// --- Update: sessionEndedMsg ---

func TestUpdate_SessionEnded_WithErr(t *testing.T) {
	m := m3()
	updated, _ := m.Update(sessionEndedMsg{err: os.ErrClosed})
	if updated.(Model).Err == nil {
		t.Error("expected error")
	}
}

func TestUpdate_SessionEnded_NoErr(t *testing.T) {
	m := m3()
	updated, _ := m.Update(sessionEndedMsg{})
	if updated.(Model).Err != nil {
		t.Error("unexpected error")
	}
}

// --- Update: unknown msg ---

func TestUpdate_Unknown(t *testing.T) {
	m := m3()
	updated, cmd := m.Update("wat")
	if cmd != nil {
		t.Error("expected nil cmd")
	}
	if len(updated.(Model).Hosts) != 3 {
		t.Error("model changed")
	}
}

// --- handleKey ---

func TestKey_CtrlC(t *testing.T) {
	m := m3()
	_, cmd := m.handleKey(key("ctrl+c"))
	if cmd == nil {
		t.Error("expected quit")
	}
}

func TestKey_Q_NoQuery(t *testing.T) {
	m := m3()
	_, cmd := m.handleKey(key("q"))
	if cmd == nil {
		t.Error("expected quit")
	}
}

func TestKey_Q_WithQuery(t *testing.T) {
	m := m3()
	m.Query = "x"
	updated, _ := m.handleKey(key("q"))
	if updated.(Model).Query != "xq" {
		t.Errorf("got %q", updated.(Model).Query)
	}
}

func TestKey_Enter_Empty(t *testing.T) {
	m := Model{Hosts: nil, Filtered: nil}
	_, cmd := m.handleKey(key("enter"))
	if cmd != nil {
		t.Error("expected nil cmd")
	}
}

func TestKey_Enter_WithHosts(t *testing.T) {
	m := m3()
	_, cmd := m.handleKey(key("enter"))
	if cmd == nil {
		t.Error("expected cmd")
	}
}

func TestKey_Up(t *testing.T) {
	m := m3()
	m.Cursor = 2
	um := updated(m, "up")
	if um.Cursor != 1 {
		t.Errorf("got %d", um.Cursor)
	}
}

func TestKey_Up_AtTop(t *testing.T) {
	m := m3()
	um := updated(m, "up")
	if um.Cursor != 0 {
		t.Errorf("got %d", um.Cursor)
	}
}

func TestKey_Down(t *testing.T) {
	m := m3()
	um := updated(m, "down")
	if um.Cursor != 1 {
		t.Errorf("got %d", um.Cursor)
	}
}

func TestKey_Down_AtBottom(t *testing.T) {
	m := m3()
	m.Cursor = 2
	um := updated(m, "down")
	if um.Cursor != 2 {
		t.Errorf("got %d", um.Cursor)
	}
}

func TestKey_K_NoQuery(t *testing.T) {
	m := m3()
	m.Cursor = 1
	um := updated(m, "k")
	if um.Cursor != 0 {
		t.Errorf("got %d", um.Cursor)
	}
}

func TestKey_K_WithQuery(t *testing.T) {
	m := m3()
	m.Query = "x"
	um := updated(m, "k")
	if um.Query != "xk" {
		t.Errorf("got %q", um.Query)
	}
}

func TestKey_J_NoQuery(t *testing.T) {
	m := m3()
	um := updated(m, "j")
	if um.Cursor != 1 {
		t.Errorf("got %d", um.Cursor)
	}
}

func TestKey_J_WithQuery(t *testing.T) {
	m := m3()
	m.Query = "x"
	um := updated(m, "j")
	if um.Query != "xj" {
		t.Errorf("got %q", um.Query)
	}
}

func TestKey_Home(t *testing.T) {
	m := m3()
	m.Cursor = 2
	um := updated(m, "home")
	if um.Cursor != 0 {
		t.Errorf("got %d", um.Cursor)
	}
}

func TestKey_G_NoQuery(t *testing.T) {
	m := m3()
	m.Cursor = 2
	um := updated(m, "g")
	if um.Cursor != 0 {
		t.Errorf("got %d", um.Cursor)
	}
}

func TestKey_G_WithQuery(t *testing.T) {
	m := m3()
	m.Query = "x"
	um := updated(m, "g")
	if um.Query != "xg" {
		t.Errorf("got %q", um.Query)
	}
}

func TestKey_End(t *testing.T) {
	m := m3()
	um := updated(m, "end")
	if um.Cursor != 2 {
		t.Errorf("got %d", um.Cursor)
	}
}

func TestKey_End_Empty(t *testing.T) {
	m := Model{}
	um := updated(m, "end")
	if um.Cursor != 0 {
		t.Errorf("got %d", um.Cursor)
	}
}

func TestKey_ShiftG_NoQuery(t *testing.T) {
	m := m3()
	um := updated(m, "G")
	if um.Cursor != 2 {
		t.Errorf("got %d", um.Cursor)
	}
}

func TestKey_ShiftG_Empty(t *testing.T) {
	m := Model{}
	um := updated(m, "G")
	if um.Cursor != 0 {
		t.Errorf("got %d", um.Cursor)
	}
}

func TestKey_ShiftG_WithQuery(t *testing.T) {
	m := m3()
	m.Query = "x"
	um := updated(m, "G")
	if um.Query != "xG" {
		t.Errorf("got %q", um.Query)
	}
}

func TestKey_Backspace(t *testing.T) {
	m := m3()
	m.Query = "abc"
	um := updated(m, "backspace")
	if um.Query != "ab" {
		t.Errorf("got %q", um.Query)
	}
}

func TestKey_Backspace_Empty(t *testing.T) {
	m := m3()
	um := updated(m, "backspace")
	if um.Query != "" {
		t.Errorf("got %q", um.Query)
	}
}

func TestKey_Esc_WithQuery(t *testing.T) {
	m := m3()
	m.Query = "x"
	r, cmd := m.handleKey(key("esc"))
	if cmd != nil {
		t.Error("expected nil cmd")
	}
	if r.(Model).Query != "" {
		t.Errorf("got %q", r.(Model).Query)
	}
}

func TestKey_Esc_NoQuery(t *testing.T) {
	m := m3()
	_, cmd := m.handleKey(key("esc"))
	if cmd == nil {
		t.Error("expected quit")
	}
}

func TestKey_A_NoQuery(t *testing.T) {
	m := m3()
	_, cmd := m.handleKey(key("a"))
	if cmd == nil {
		t.Error("expected cmd")
	}
}

func TestKey_A_WithQuery(t *testing.T) {
	m := m3()
	m.Query = "x"
	um := updated(m, "a")
	if um.Query != "xa" {
		t.Errorf("got %q", um.Query)
	}
}

func TestKey_E_NoQuery(t *testing.T) {
	m := m3()
	_, cmd := m.handleKey(key("e"))
	if cmd == nil {
		t.Error("expected cmd")
	}
}

func TestKey_E_WithQuery(t *testing.T) {
	m := m3()
	m.Query = "x"
	um := updated(m, "e")
	if um.Query != "xe" {
		t.Errorf("got %q", um.Query)
	}
}

func TestKey_E_NoHosts(t *testing.T) {
	m := Model{}
	um := updated(m, "e")
	if um.Query != "e" {
		t.Errorf("got %q", um.Query)
	}
}

func TestKey_D_NoQuery(t *testing.T) {
	m := m3()
	_, cmd := m.handleKey(key("d"))
	if cmd == nil {
		t.Error("expected cmd")
	}
}

func TestKey_D_WithQuery(t *testing.T) {
	m := m3()
	m.Query = "x"
	um := updated(m, "d")
	if um.Query != "xd" {
		t.Errorf("got %q", um.Query)
	}
}

func TestKey_D_NoHosts(t *testing.T) {
	m := Model{}
	um := updated(m, "d")
	if um.Query != "d" {
		t.Errorf("got %q", um.Query)
	}
}

func TestKey_Default_SingleChar(t *testing.T) {
	m := m3()
	um := updated(m, "z")
	if um.Query != "z" {
		t.Errorf("got %q", um.Query)
	}
}

func TestKey_Default_MultiChar(t *testing.T) {
	m := m3()
	um := updated(m, "ctrl+a")
	if um.Query != "" {
		t.Errorf("got %q", um.Query)
	}
}

// --- ApplyFilter ---

func TestFilter_Empty(t *testing.T) {
	m := m3()
	m.Query = ""
	m.ApplyFilter()
	if len(m.Filtered) != 3 {
		t.Errorf("got %d", len(m.Filtered))
	}
}

func TestFilter_ByLabel(t *testing.T) {
	m := m3()
	m.Query = "production"
	m.ApplyFilter()
	if len(m.Filtered) != 1 || m.Filtered[0].ID != "prod-web" {
		t.Errorf("got %v", m.Filtered)
	}
}

func TestFilter_ByID(t *testing.T) {
	m := m3()
	m.Query = "staging-db"
	m.ApplyFilter()
	if len(m.Filtered) != 1 {
		t.Errorf("got %d", len(m.Filtered))
	}
}

func TestFilter_ByHost(t *testing.T) {
	m := m3()
	m.Query = "192.168"
	m.ApplyFilter()
	if len(m.Filtered) != 1 || m.Filtered[0].ID != "dev-box" {
		t.Errorf("got %v", m.Filtered)
	}
}

func TestFilter_ByTag(t *testing.T) {
	m := m3()
	m.Query = "web"
	m.ApplyFilter()
	if len(m.Filtered) != 1 {
		t.Errorf("got %d", len(m.Filtered))
	}
}

func TestFilter_NoMatch(t *testing.T) {
	m := m3()
	m.Query = "zzz"
	m.ApplyFilter()
	if len(m.Filtered) != 0 {
		t.Errorf("got %d", len(m.Filtered))
	}
}

func TestFilter_CaseInsensitive(t *testing.T) {
	m := m3()
	m.Query = "PRODUCTION"
	m.ApplyFilter()
	if len(m.Filtered) != 1 {
		t.Errorf("got %d", len(m.Filtered))
	}
}

func TestFilter_CursorAdjusted(t *testing.T) {
	m := m3()
	m.Cursor = 2
	m.Query = "prod"
	m.ApplyFilter()
	if m.Cursor != 0 {
		t.Errorf("got %d", m.Cursor)
	}
}

// --- View ---

func TestView_Error(t *testing.T) {
	m := Model{Err: os.ErrNotExist}
	if !strings.Contains(m.View(), "Error") {
		t.Error("missing error")
	}
}

func TestView_NoHosts(t *testing.T) {
	m := Model{}
	if !strings.Contains(m.View(), "No hosts") {
		t.Error("missing empty message")
	}
}

func TestView_NoMatches(t *testing.T) {
	m := m3()
	m.Query = "zzz"
	m.ApplyFilter()
	if !strings.Contains(m.View(), "No matches") {
		t.Error("missing no-matches message")
	}
}

func TestView_WithHosts(t *testing.T) {
	m := m3()
	v := m.View()
	if !strings.Contains(v, "Production Web") || !strings.Contains(v, "deploy@10.0.1.1") {
		t.Error("missing host info")
	}
}

func TestView_FilteredCount(t *testing.T) {
	m := m3()
	m.Query = "prod"
	m.ApplyFilter()
	if !strings.Contains(m.View(), "1/3") {
		t.Error("missing count")
	}
}

func TestView_Cursor(t *testing.T) {
	m := m3()
	if !strings.Contains(m.View(), "▶") {
		t.Error("missing cursor")
	}
}

func TestView_Footer(t *testing.T) {
	m := m3()
	if !strings.Contains(m.View(), "nav") {
		t.Error("missing footer")
	}
}

func TestView_SmallHeight(t *testing.T) {
	m := m3()
	m.Height = 5
	if !strings.Contains(m.View(), "Production Web") {
		t.Error("missing hosts")
	}
}

func TestView_DefaultWidth(t *testing.T) {
	m := m3()
	m.Width = 0
	if m.View() == "" {
		t.Error("empty view")
	}
}

func TestView_Tags(t *testing.T) {
	m := m3()
	if !strings.Contains(m.View(), "prod") {
		t.Error("missing tags")
	}
}

// --- helpers ---

func updated(m Model, k string) Model {
	r, _ := m.handleKey(key(k))
	return r.(Model)
}
