package safefile

import (
	"fmt"
	"os"
)

// RejectSymlink returns an error if path exists and is a symlink.
// This prevents symlink attacks where an attacker replaces a data
// file with a symlink to a sensitive target (e.g. /etc/passwd).
func RejectSymlink(path string) error {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil // file doesn't exist yet, that's fine
	}
	if err != nil {
		return fmt.Errorf("checking %s: %w", path, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to use %s: is a symlink (possible attack)", path)
	}
	return nil
}

// ReadFileSafe reads a file after verifying it's not a symlink.
func ReadFileSafe(path string) ([]byte, error) {
	if err := RejectSymlink(path); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

// WriteFileAtomic writes data to path atomically via a temp file,
// rejecting symlinks on both the target and temp paths.
func WriteFileAtomic(path string, data []byte, perm os.FileMode) error {
	if err := RejectSymlink(path); err != nil {
		return err
	}

	tmp := path + ".tmp"
	if err := RejectSymlink(tmp); err != nil {
		return err
	}

	if err := os.WriteFile(tmp, data, perm); err != nil {
		return fmt.Errorf("writing temp file: %w", err)
	}
	return os.Rename(tmp, path)
}
