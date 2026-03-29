package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Jacobo0312/shellport/internal/model"
)

func setup(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	DataDir = dir
	return dir
}

func writeHosts(t *testing.T, dir string, hosts []model.Host) {
	t.Helper()
	data, _ := json.MarshalIndent(model.HostsFile{Hosts: hosts}, "", "  ")
	os.WriteFile(filepath.Join(dir, "hosts.json"), data, 0600)
}

func writeSession(t *testing.T, dir string, s model.Session) {
	t.Helper()
	data, _ := json.MarshalIndent(s, "", "  ")
	os.WriteFile(filepath.Join(dir, "session.json"), data, 0600)
}

func sampleHosts() []model.Host {
	return []model.Host{
		{ID: "web", Label: "Web", Host: "10.0.1.1", User: "deploy", Port: "22"},
		{ID: "db", Label: "DB", Host: "10.0.2.1", User: "admin", Port: "5432"},
	}
}

// --- HostsPath / SessionPath ---

func TestHostsPath(t *testing.T) {
	dir := setup(t)
	want := filepath.Join(dir, "hosts.json")
	if got := HostsPath(); got != want {
		t.Errorf("HostsPath() = %q, want %q", got, want)
	}
}

func TestSessionPath(t *testing.T) {
	dir := setup(t)
	want := filepath.Join(dir, "session.json")
	if got := SessionPath(); got != want {
		t.Errorf("SessionPath() = %q, want %q", got, want)
	}
}

// --- LoadHosts ---

func TestLoadHosts_Success(t *testing.T) {
	dir := setup(t)
	writeHosts(t, dir, sampleHosts())

	hosts, err := LoadHosts()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(hosts) != 2 {
		t.Fatalf("expected 2 hosts, got %d", len(hosts))
	}
	if hosts[0].ID != "web" {
		t.Errorf("expected first host ID 'web', got %q", hosts[0].ID)
	}
}

func TestLoadHosts_FileNotFound(t *testing.T) {
	setup(t)
	_, err := LoadHosts()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "no hosts file found") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestLoadHosts_CorruptJSON(t *testing.T) {
	dir := setup(t)
	os.WriteFile(filepath.Join(dir, "hosts.json"), []byte("{bad"), 0600)

	_, err := LoadHosts()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "corrupt hosts file") {
		t.Errorf("unexpected error: %v", err)
	}
}

// --- ReadSession ---

func TestReadSession_Success(t *testing.T) {
	dir := setup(t)
	writeSession(t, dir, model.Session{Active: true, Host: "10.0.1.1", User: "deploy"})

	s, err := ReadSession()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Host != "10.0.1.1" {
		t.Errorf("expected host '10.0.1.1', got %q", s.Host)
	}
}

func TestReadSession_FileNotFound(t *testing.T) {
	setup(t)
	_, err := ReadSession()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "no active session") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestReadSession_CorruptJSON(t *testing.T) {
	dir := setup(t)
	os.WriteFile(filepath.Join(dir, "session.json"), []byte("nope"), 0600)

	_, err := ReadSession()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "corrupt session file") {
		t.Errorf("unexpected error: %v", err)
	}
}
