package sockets

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// header is the first line of /proc/net/tcp; parseProcNet skips it.
const header = "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n"

func TestParseProcNetFixtures(t *testing.T) {
	tests := []struct {
		file string
		want []entry
	}{
		{
			file: "testdata/proc_net_tcp.txt",
			want: []entry{
				{Port: 3000, State: stateListen, Inode: 12622967}, // 0.0.0.0:3000
				{Port: 8080, State: stateListen, Inode: 12621436}, // 127.0.0.1:8080
			},
		},
		{
			file: "testdata/proc_net_tcp6.txt",
			want: []entry{
				{Port: 5432, State: stateListen, Inode: 12624997}, // [::]:5432
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			data, err := os.ReadFile(tt.file)
			if err != nil {
				t.Fatal(err)
			}

			got, err := parseProcNet(strings.NewReader(string(data)))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got  %+v\nwant %+v", got, tt.want)
			}
		})
	}
}

func TestParseProcNetHeaderOnly(t *testing.T) {
	got, err := parseProcNet(strings.NewReader(header))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("want no entries, got %+v", got)
	}
}

func TestParseProcNetErrors(t *testing.T) {
	tests := []struct {
		name string
		line string
	}{
		{"too few fields", "0: 00000000:0BB8 00000000:0000 0A"},
		{"no port", "0: 00000000 00000000:0000 0A 00000000:00000000 00:00000000 00000000 0 0 123"},
		{"port not hex", "0: 00000000:ZZZZ 00000000:0000 0A 00000000:00000000 00:00000000 00000000 0 0 123"},
		{"port too big", "0: 00000000:10000 00000000:0000 0A 00000000:00000000 00:00000000 00000000 0 0 123"},
		{"inode not a number", "0: 00000000:0BB8 00000000:0000 0A 00000000:00000000 00:00000000 00000000 0 0 abc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseProcNet(strings.NewReader(header + tt.line + "\n"))
			if err == nil {
				t.Error("want an error, got nil")
			}
		})
	}
}
