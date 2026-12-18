package sockets

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ErrNotFound means no process holds the socket: the port is free.
var ErrNotFound = errors.New("no process found")

// parseSocketLink takes the target of a /proc/<pid>/fd/<n> symlink
// and returns the inode if it is a socket, for example "socket:[48213]" → 48213, true.
// Anything else ("/dev/null", "pipe:[123]") returns 0, false.
func parseSocketLink(link string) (uint64, bool) {
	rest, ok := strings.CutPrefix(link, "socket:[")
	if !ok {
		return 0, false
	}
	number, ok := strings.CutSuffix(rest, "]")
	if !ok {
		return 0, false
	}
	inode, err := strconv.ParseUint(number, 10, 64)
	if err != nil {
		return 0, false
	}
	return inode, true
}

// findPIDByInode looks through procDir/<pid>/fd/* for a symlink to socket:[inode]
// and returns that pid. procDir is "/proc" in real use and a temp folder in tests.
//
// Processes that exit during the scan are skipped. Processes we may not read
// are skipped too, but if nothing is found the error wraps fs.ErrPermission,
// so the caller can say "try sudo" instead of "port is free".
func findPIDByInode(procDir string, inode uint64) (int, error) {
	procs, err := os.ReadDir(procDir)
	if err != nil {
		return 0, fmt.Errorf("read %s: %w", procDir, err)
	}

	denied := false
	for _, proc := range procs {
		pid, err := strconv.Atoi(proc.Name())
		if err != nil {
			continue // not a process: "self", "net", "cpuinfo", ...
		}

		fdDir := filepath.Join(procDir, proc.Name(), "fd")
		fds, err := os.ReadDir(fdDir)
		if errors.Is(err, fs.ErrPermission) {
			denied = true
			continue
		}
		if err != nil {
			continue // the process exited, or fd/ is missing
		}

		for _, fd := range fds {
			link, err := os.Readlink(filepath.Join(fdDir, fd.Name()))
			if err != nil {
				continue // the fd was closed after ReadDir
			}
			if got, ok := parseSocketLink(link); ok && got == inode {
				return pid, nil
			}
		}
	}

	if denied {
		return 0, fmt.Errorf("socket inode %d: some processes could not be read: %w", inode, fs.ErrPermission)
	}
	return 0, ErrNotFound
}
