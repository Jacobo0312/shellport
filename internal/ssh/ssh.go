package ssh

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Jacobo0312/shellport/internal/model"
)

// BuildArgs builds the ssh command-line arguments for a given host.
// Returns an error if the host contains invalid/dangerous values.
func BuildArgs(h model.Host) ([]string, error) {
	if err := model.ValidateHost(h); err != nil {
		return nil, fmt.Errorf("unsafe host entry: %w", err)
	}

	var args []string
	if h.IdentityFile != "" {
		args = append(args, "-i", h.IdentityFile)
	}
	if h.Port != "" && h.Port != "22" {
		args = append(args, "-p", h.Port)
	}
	args = append(args, fmt.Sprintf("%s@%s", h.User, h.Host))
	return args, nil
}

// ParseArgs extracts host, user, and port from raw SSH arguments.
func ParseArgs(args []string) (host, user, port string) {
	port = "22"
	i := 0
	for i < len(args) {
		switch args[i] {
		case "-p":
			if i+1 < len(args) {
				port = args[i+1]
				i += 2
				continue
			}
		case "-l":
			if i+1 < len(args) {
				user = args[i+1]
				i += 2
				continue
			}
		case "-i", "-o", "-F", "-J", "-L", "-R", "-D", "-W",
			"-b", "-c", "-E", "-e", "-S", "-w", "-O", "-B":
			i += 2
			continue
		default:
			if strings.HasPrefix(args[i], "-") {
				i++
				continue
			}
			dest := args[i]
			if strings.Contains(dest, "@") {
				parts := strings.SplitN(dest, "@", 2)
				user = parts[0]
				host = parts[1]
			} else {
				host = dest
			}
			i++
			continue
		}
		i++
	}
	return
}

// Command returns an *exec.Cmd for ssh with the given arguments.
func Command(args []string) *exec.Cmd {
	return exec.Command("ssh", args...)
}

// FindBinary looks for a binary by name next to the current
// executable and then in $PATH. Returns "" if not found.
func FindBinary(name string) string {
	if exe, err := os.Executable(); err == nil {
		candidate := filepath.Join(filepath.Dir(exe), name)
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	return ""
}

// FindShellport locates the shellport shell dispatcher.
func FindShellport() string {
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		for _, rel := range []string{filepath.Join("..", "shellport"), "shellport"} {
			candidate := filepath.Join(dir, rel)
			if _, err := os.Stat(candidate); err == nil {
				return candidate
			}
		}
	}
	if p, err := exec.LookPath("shellport"); err == nil {
		return p
	}
	return "shellport"
}
