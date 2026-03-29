package safefile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRejectSymlink_NormalFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file")
	os.WriteFile(path, []byte("ok"), 0600)

	if err := RejectSymlink(path); err != nil {
		t.Errorf("expected no error for regular file, got: %v", err)
	}
}

func TestRejectSymlink_NotExists(t *testing.T) {
	if err := RejectSymlink("/nonexistent/path/file"); err != nil {
		t.Errorf("expected no error for nonexistent path, got: %v", err)
	}
}

func TestRejectSymlink_IsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	os.WriteFile(target, []byte("secret"), 0600)

	link := filepath.Join(dir, "link")
	os.Symlink(target, link)

	err := RejectSymlink(link)
	if err == nil {
		t.Fatal("expected error for symlink")
	}
	if !strings.Contains(err.Error(), "symlink") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestReadFileSafe_OK(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data")
	os.WriteFile(path, []byte("hello"), 0600)

	data, err := ReadFileSafe(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "hello" {
		t.Errorf("got %q", data)
	}
}

func TestReadFileSafe_Symlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "secret")
	os.WriteFile(target, []byte("password"), 0600)

	link := filepath.Join(dir, "link")
	os.Symlink(target, link)

	_, err := ReadFileSafe(link)
	if err == nil {
		t.Fatal("expected error for symlink")
	}
}

func TestReadFileSafe_NotExists(t *testing.T) {
	_, err := ReadFileSafe("/nonexistent")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestWriteFileAtomic_OK(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out")

	err := WriteFileAtomic(path, []byte("data"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(path)
	if string(data) != "data" {
		t.Errorf("got %q", data)
	}

	// tmp should be cleaned up
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Error("tmp file should not remain")
	}
}

func TestWriteFileAtomic_TargetSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	os.WriteFile(target, []byte("original"), 0600)

	link := filepath.Join(dir, "link")
	os.Symlink(target, link)

	err := WriteFileAtomic(link, []byte("overwrite"), 0600)
	if err == nil {
		t.Fatal("expected error for symlink target")
	}

	// Verify original wasn't modified
	data, _ := os.ReadFile(target)
	if string(data) != "original" {
		t.Error("symlink target was modified!")
	}
}

func TestWriteFileAtomic_TmpSymlink(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out")
	target := filepath.Join(dir, "target")
	os.WriteFile(target, []byte("secret"), 0600)

	// Create symlink at .tmp location
	os.Symlink(target, path+".tmp")

	err := WriteFileAtomic(path, []byte("data"), 0600)
	if err == nil {
		t.Fatal("expected error for symlink at tmp path")
	}
}

func TestWriteFileAtomic_Permissions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out")

	WriteFileAtomic(path, []byte("x"), 0600)
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0600 {
		t.Errorf("got %o", info.Mode().Perm())
	}
}
