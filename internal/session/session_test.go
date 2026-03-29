package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Jacobo0312/shellport/internal/model"
)

func setup(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	DataDir = dir
	return dir
}

// --- FilePath ---

func TestFilePath(t *testing.T) {
	dir := setup(t)
	want := filepath.Join(dir, "session.json")
	if got := FilePath(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// --- Write ---

func TestWrite_Success(t *testing.T) {
	dir := setup(t)
	s := &model.Session{Active: true, Host: "h", User: "u"}
	if err := Write(s); err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(filepath.Join(dir, "session.json"))
	var read model.Session
	json.Unmarshal(data, &read)
	if read.Host != "h" || !read.Active {
		t.Errorf("got %+v", read)
	}
}

func TestWrite_CreatesDir(t *testing.T) {
	dir := t.TempDir()
	DataDir = filepath.Join(dir, "nested", "dir")
	s := &model.Session{Active: true}
	if err := Write(s); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(FilePath()); err != nil {
		t.Error("file missing")
	}
}

func TestWrite_AtomicNoTmp(t *testing.T) {
	dir := setup(t)
	Write(&model.Session{Active: true})
	if _, err := os.Stat(filepath.Join(dir, "session.json.tmp")); !os.IsNotExist(err) {
		t.Error("tmp should not remain")
	}
}

func TestWrite_Permissions(t *testing.T) {
	setup(t)
	Write(&model.Session{Active: true})
	info, _ := os.Stat(FilePath())
	if info.Mode().Perm() != 0600 {
		t.Errorf("got %o", info.Mode().Perm())
	}
}

func TestWrite_SetsLastUpdated(t *testing.T) {
	setup(t)
	before := time.Now().UTC().Add(-time.Second)
	s := &model.Session{Active: true}
	Write(s)
	after := time.Now().UTC().Add(time.Second)
	if s.LastUpdated.Before(before) || s.LastUpdated.After(after) {
		t.Errorf("LastUpdated out of range: %v", s.LastUpdated)
	}
}

func TestWrite_BadDir(t *testing.T) {
	DataDir = "/dev/null/bad"
	err := Write(&model.Session{Active: true})
	if err == nil {
		t.Error("expected error")
	}
}

func TestWrite_ReadOnlyDir(t *testing.T) {
	dir := t.TempDir()
	ro := filepath.Join(dir, "ro")
	os.MkdirAll(ro, 0500)
	DataDir = ro
	err := Write(&model.Session{Active: true})
	if err == nil {
		t.Error("expected error")
	}
}

// --- ProcessOutput ---

func TestProcessOutput_PlainText(t *testing.T) {
	s := &model.Session{}
	if !ProcessOutput(s, "hello\nworld\n") {
		t.Error("expected modified")
	}
	if len(s.OutputLines) != 2 {
		t.Errorf("got %d lines", len(s.OutputLines))
	}
}

func TestProcessOutput_Empty(t *testing.T) {
	s := &model.Session{}
	if ProcessOutput(s, "") {
		t.Error("expected not modified")
	}
}

func TestProcessOutput_OnlyNewlines(t *testing.T) {
	s := &model.Session{}
	if ProcessOutput(s, "\n\n\n") {
		t.Error("expected not modified")
	}
}

func TestProcessOutput_StripANSI(t *testing.T) {
	s := &model.Session{}
	ProcessOutput(s, "\x1b[32mgreen\x1b[0m\n")
	if s.OutputLines[0] != "green" {
		t.Errorf("got %q", s.OutputLines[0])
	}
}

func TestProcessOutput_DetectsCommand(t *testing.T) {
	s := &model.Session{}
	ProcessOutput(s, "user@host:~$ ls -la\n")
	if s.LastCommand != "ls -la" {
		t.Errorf("got %q", s.LastCommand)
	}
	if len(s.CommandHistory) != 1 {
		t.Errorf("got %d cmds", len(s.CommandHistory))
	}
}

func TestProcessOutput_DetectsPwd(t *testing.T) {
	s := &model.Session{}
	ProcessOutput(s, "/var/log/app\n")
	if s.CurrentDir != "/var/log/app" {
		t.Errorf("got %q", s.CurrentDir)
	}
}

func TestProcessOutput_MaxOutput(t *testing.T) {
	s := &model.Session{}
	var lines []string
	for i := 0; i < MaxOutputLines+50; i++ {
		lines = append(lines, "x")
	}
	ProcessOutput(s, strings.Join(lines, "\n")+"\n")
	if len(s.OutputLines) > MaxOutputLines {
		t.Errorf("got %d lines", len(s.OutputLines))
	}
}

func TestProcessOutput_MaxHistory(t *testing.T) {
	s := &model.Session{}
	var lines []string
	for i := 0; i < MaxCmdHistory+20; i++ {
		lines = append(lines, "user@host:~$ cmd")
	}
	ProcessOutput(s, strings.Join(lines, "\n")+"\n")
	if len(s.CommandHistory) > MaxCmdHistory {
		t.Errorf("got %d cmds", len(s.CommandHistory))
	}
}

func TestProcessOutput_StripCR(t *testing.T) {
	s := &model.Session{}
	ProcessOutput(s, "hello\r\n")
	if strings.Contains(s.OutputLines[0], "\r") {
		t.Error("contains CR")
	}
}

func TestProcessOutput_PromptHash(t *testing.T) {
	s := &model.Session{}
	ProcessOutput(s, "root@srv:/# whoami\n")
	if s.LastCommand != "whoami" {
		t.Errorf("got %q", s.LastCommand)
	}
}

func TestProcessOutput_PromptGT(t *testing.T) {
	s := &model.Session{}
	ProcessOutput(s, "> echo hi\n")
	if s.LastCommand != "echo hi" {
		t.Errorf("got %q", s.LastCommand)
	}
}

// --- Run ---

func TestRun_NoArgs(t *testing.T) {
	err := Run(nil)
	if err == nil || !strings.Contains(err.Error(), "usage") {
		t.Errorf("got: %v", err)
	}
}
