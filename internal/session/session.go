package session

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/Jacobo0312/shellport/internal/model"
	"github.com/Jacobo0312/shellport/internal/safefile"
	"github.com/Jacobo0312/shellport/internal/ssh"
	"github.com/creack/pty"
	"golang.org/x/term"
)

const (
	MaxOutputLines = 300
	MaxCmdHistory  = 100
	FlushInterval  = 500 * time.Millisecond
)

var (
	ansiRe   = regexp.MustCompile(`\x1b(?:\[[0-9;]*[a-zA-Z]|\][^\x07]*\x07|[=>])`)
	promptRe = regexp.MustCompile(`(?:\w+@[\w\-.]+:[^\$#>]*)?[\$#>]\s+(.+)$`)
	pwdRe    = regexp.MustCompile(`^(/[\w/\-.]+)$`)
)

// DataDir is the base directory for session data. Override in tests.
var DataDir string

func init() {
	home, err := os.UserHomeDir()
	if err != nil {
		home = os.TempDir()
	}
	DataDir = filepath.Join(home, ".shellport")
}

// FilePath returns the full path to session.json.
func FilePath() string {
	return filepath.Join(DataDir, "session.json")
}

// Write persists the session state atomically to disk.
// Rejects symlinks to prevent symlink attacks.
func Write(s *model.Session) error {
	s.LastUpdated = time.Now().UTC()
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling session: %w", err)
	}

	path := FilePath()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("creating session directory: %w", err)
	}

	if err := safefile.WriteFileAtomic(path, data, 0600); err != nil {
		return fmt.Errorf("writing session file: %w", err)
	}
	return nil
}

// ProcessOutput parses raw PTY output and updates the session state.
// Returns true if the session was modified.
func ProcessOutput(s *model.Session, raw string) bool {
	clean := ansiRe.ReplaceAllString(raw, "")
	lines := strings.Split(clean, "\n")
	modified := false

	for _, line := range lines {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}

		if matches := promptRe.FindStringSubmatch(line); len(matches) > 1 {
			cmd := strings.TrimSpace(matches[1])
			if cmd != "" {
				s.LastCommand = cmd
				s.CommandHistory = append(s.CommandHistory, model.Command{
					Cmd: cmd,
					At:  time.Now().UTC(),
				})
				if len(s.CommandHistory) > MaxCmdHistory {
					s.CommandHistory = s.CommandHistory[len(s.CommandHistory)-MaxCmdHistory:]
				}
				modified = true
			}
		}

		if matches := pwdRe.FindStringSubmatch(line); len(matches) > 1 {
			s.CurrentDir = matches[1]
			modified = true
		}

		s.OutputLines = append(s.OutputLines, line)
		if len(s.OutputLines) > MaxOutputLines {
			s.OutputLines = s.OutputLines[len(s.OutputLines)-MaxOutputLines:]
		}
		modified = true
	}
	return modified
}

// Run starts an SSH session via PTY, monitors output, and writes state to disk.
func Run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ssh-watch [ssh args...]")
	}

	host, user, port := ssh.ParseArgs(args)

	s := &model.Session{
		Active:         true,
		ConnectedAt:    time.Now().UTC(),
		Host:           host,
		User:           user,
		Port:           port,
		SSHCommand:     "ssh " + strings.Join(args, " "),
		OutputLines:    []string{},
		CommandHistory: []model.Command{},
	}

	if err := Write(s); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not write session file: %v\n", err)
	}

	defer func() {
		s.Active = false
		_ = Write(s)
	}()

	sshCmd := ssh.Command(args)
	ptmx, err := pty.Start(sshCmd)
	if err != nil {
		return fmt.Errorf("starting SSH: %w", err)
	}
	defer ptmx.Close()

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGWINCH)
	go func() {
		for range ch {
			_ = pty.InheritSize(os.Stdin, ptmx)
		}
	}()
	ch <- syscall.SIGWINCH

	var mu sync.Mutex
	dirty := false

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		mu.Lock()
		s.Active = false
		_ = Write(s)
		mu.Unlock()
	}()

	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return fmt.Errorf("setting raw mode: %w", err)
	}
	defer func() {
		_ = term.Restore(int(os.Stdin.Fd()), oldState)
	}()

	go func() {
		_, _ = io.Copy(ptmx, os.Stdin)
	}()

	ticker := time.NewTicker(FlushInterval)
	defer ticker.Stop()
	go func() {
		for range ticker.C {
			mu.Lock()
			if dirty {
				_ = Write(s)
				dirty = false
			}
			mu.Unlock()
		}
	}()

	buf := make([]byte, 8192)
	for {
		n, err := ptmx.Read(buf)
		if n > 0 {
			_, _ = os.Stdout.Write(buf[:n])
			mu.Lock()
			if ProcessOutput(s, string(buf[:n])) {
				dirty = true
			}
			mu.Unlock()
		}
		if err != nil {
			break
		}
	}
	return nil
}
