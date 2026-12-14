// Package sockets finds which process listens on a TCP port.
package sockets

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// stateListen is the value of the "st" column for a listening TCP socket.
const stateListen = "0A"

// entry is one socket from /proc/net/tcp or /proc/net/tcp6.
type entry struct {
	Port  int    // local port, e.g. 3000
	State string // TCP state in hex, "0A" = LISTEN
	Inode uint64 // socket inode, used to find the owning process
}

// parseProcNet reads the text of /proc/net/tcp (or tcp6) and returns one entry per socket.
// The first line is a header and is skipped.
func parseProcNet(r io.Reader) ([]entry, error) {
	var entries []entry
	scanner := bufio.NewScanner(r)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		if lineNum == 1 {
			continue // header: "sl local_address rem_address st ..."
		}

		e, err := parseLine(scanner.Text())
		if err != nil {
			return nil, fmt.Errorf("procnet: line %d: %w", lineNum, err)
		}
		entries = append(entries, e)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("procnet: read: %w", err)
	}
	return entries, nil
}

// parseLine parses one socket line, for example:
//
//	0: 00000000:0BB8 00000000:0000 0A 00000000:00000000 00:00000000 00000000 0 0 12622967 ...
func parseLine(line string) (entry, error) {
	fields := strings.Fields(line)
	if len(fields) < 10 {
		return entry{}, fmt.Errorf("want at least 10 fields, got %d", len(fields))
	}

	// fields[1] is "IP:PORT", both in hex. We only need the port.
	_, portHex, ok := strings.Cut(fields[1], ":")
	if !ok {
		return entry{}, fmt.Errorf("local address %q has no port", fields[1])
	}
	port, err := strconv.ParseUint(portHex, 16, 16)
	if err != nil {
		return entry{}, fmt.Errorf("port %q: %w", portHex, err)
	}

	inode, err := strconv.ParseUint(fields[9], 10, 64)
	if err != nil {
		return entry{}, fmt.Errorf("inode %q: %w", fields[9], err)
	}

	return entry{
		Port:  int(port),
		State: fields[3],
		Inode: inode,
	}, nil
}
