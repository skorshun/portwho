package sockets

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestParseSocketLink(t *testing.T) {
	tests := []struct {
		link      string
		wantInode uint64
		wantOK    bool
	}{
		{"socket:[48213]", 48213, true},
		{"socket:[0]", 0, true},
		{"/dev/null", 0, false},
		{"pipe:[123]", 0, false},
		{"anon_inode:[eventpoll]", 0, false},
		{"socket:[abc]", 0, false},  // not a number
		{"socket:[48213", 0, false}, // no closing bracket
		{"", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.link, func(t *testing.T) {
			inode, ok := parseSocketLink(tt.link)
			if inode != tt.wantInode || ok != tt.wantOK {
				t.Errorf("parseSocketLink(%q) = %d, %v; want %d, %v",
					tt.link, inode, ok, tt.wantInode, tt.wantOK)
			}
		})
	}
}

// makeFakeProc builds a tiny /proc-like tree in a temp folder and returns its path:
//
//	123/fd/3 -> socket:[48213]
//	123/fd/4 -> /dev/null
//	456/fd/0 -> pipe:[777]
//	self/                       (not a PID, must be skipped)
//
// Symlinks may point to targets that do not exist, so this works on macOS too.
func makeFakeProc(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	links := map[string]string{
		"123/fd/3": "socket:[48213]",
		"123/fd/4": "/dev/null",
		"456/fd/0": "pipe:[777]",
	}
	for path, target := range links {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, full); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(root, "self"), 0o755); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestFindPIDByInode(t *testing.T) {
	tests := []struct {
		name    string
		inode   uint64
		wantPID int
		wantErr error // checked with errors.Is; nil means "no error"
	}{
		{"socket found", 48213, 123, nil},
		{"no such socket", 999, 0, ErrNotFound},
	}

	root := makeFakeProc(t)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pid, err := findPIDByInode(root, tt.inode)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if pid != tt.wantPID {
				t.Errorf("pid = %d, want %d", pid, tt.wantPID)
			}
		})
	}
}

func TestFindPIDByInodeMissingFdDir(t *testing.T) {
	// A process that exited during the scan: its folder exists, fd/ does not.
	root := makeFakeProc(t)
	if err := os.Mkdir(filepath.Join(root, "789"), 0o755); err != nil {
		t.Fatal(err)
	}

	pid, err := findPIDByInode(root, 48213)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pid != 123 {
		t.Errorf("pid = %d, want 123", pid)
	}
}

func TestFindPIDByInodePermissionDenied(t *testing.T) {
	// root can read any folder, so chmod 000 does not block it
	// (this happens in `make test-linux`, which runs as root in Docker).
	if os.Getuid() == 0 {
		t.Skip("running as root: permissions are not enforced")
	}

	root := makeFakeProc(t)
	fdDir := filepath.Join(root, "456", "fd")
	if err := os.Chmod(fdDir, 0o000); err != nil {
		t.Fatal(err)
	}
	// Give the permission back, or t.TempDir cannot delete the folder.
	t.Cleanup(func() { _ = os.Chmod(fdDir, 0o755) })

	// The socket is not found, but one process could not be read:
	// the error must say "permission", not "not found", so main can hint "try sudo".
	_, err := findPIDByInode(root, 999)
	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("err = %v, want fs.ErrPermission", err)
	}
}
