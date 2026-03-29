package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Jacobo0312/shellport/internal/model"
	"github.com/Jacobo0312/shellport/internal/safefile"
)

// DataDir is the base directory for shellport data files.
// Override in tests.
var DataDir string

func init() {
	home, err := os.UserHomeDir()
	if err != nil {
		home = os.TempDir()
	}
	DataDir = filepath.Join(home, ".shellport")
}

// HostsPath returns the full path to hosts.json.
func HostsPath() string {
	return filepath.Join(DataDir, "hosts.json")
}

// SessionPath returns the full path to session.json.
func SessionPath() string {
	return filepath.Join(DataDir, "session.json")
}

// LoadHosts reads and parses the hosts inventory from disk.
// Rejects symlinks to prevent symlink attacks.
func LoadHosts() ([]model.Host, error) {
	data, err := safefile.ReadFileSafe(HostsPath())
	if err != nil {
		return nil, fmt.Errorf("no hosts file found: %w", err)
	}
	var hf model.HostsFile
	if err := json.Unmarshal(data, &hf); err != nil {
		return nil, fmt.Errorf("corrupt hosts file: %w", err)
	}
	return hf.Hosts, nil
}

// ReadSession reads and parses the active session from disk.
// Rejects symlinks to prevent symlink attacks.
func ReadSession() (*model.Session, error) {
	data, err := safefile.ReadFileSafe(SessionPath())
	if err != nil {
		return nil, fmt.Errorf("no active session (start shellport first): %w", err)
	}
	var s model.Session
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("corrupt session file: %w", err)
	}
	return &s, nil
}
