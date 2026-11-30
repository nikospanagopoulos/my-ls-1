package ls

import (
	"io/fs"
	"testing"
	"time"
)

func TestFormatMode(t *testing.T) {
	tests := []struct {
		name string
		mode fs.FileMode
		want string
	}{
		{"regular file", 0o644, "-rw-r--r--"},
		{"executable", 0o755, "-rwxr-xr-x"},
		{"no permissions", 0o000, "----------"},
		{"directory", fs.ModeDir | 0o755, "drwxr-xr-x"},
		{"symlink", fs.ModeSymlink | 0o777, "lrwxrwxrwx"},
		{"setuid with x", fs.ModeSetuid | 0o755, "-rwsr-xr-x"},
		{"setuid without x", fs.ModeSetuid | 0o644, "-rwSr--r--"},
		{"setgid with x", fs.ModeDir | fs.ModeSetgid | 0o755, "drwxr-sr-x"},
		{"setgid without x", fs.ModeDir | fs.ModeSetgid | 0o745, "drwxr-Sr-x"},
		{"sticky with x", fs.ModeDir | fs.ModeSticky | 0o777, "drwxrwxrwt"},
		{"sticky without x", fs.ModeDir | fs.ModeSticky | 0o776, "drwxrwxrwT"},
		{"character device", fs.ModeDevice | fs.ModeCharDevice | 0o666, "crw-rw-rw-"},
		{"block device", fs.ModeDevice | 0o660, "brw-rw----"},
		{"named pipe", fs.ModeNamedPipe | 0o644, "prw-r--r--"},
		{"socket", fs.ModeSocket | 0o755, "srwxr-xr-x"},
	}
	for _, tc := range tests {
		if got := FormatMode(tc.mode); got != tc.want {
			t.Errorf("%s: FormatMode = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestMajorMinor(t *testing.T) {
	// /dev/null is device 1,3 on Linux: major 1, minor 3.
	if major(259) != 1 || minor(259) != 3 {
		t.Errorf("259: got %d,%d, want 1,3", major(259), minor(259))
	}
	// Big numbers use the high bits: major 259 and minor 300.
	dev := uint64(0x10300 | 0x2c | 0x100000)
	if major(dev) != 259 || minor(dev) != 300 {
		t.Errorf("got %d,%d, want 259,300", major(dev), minor(dev))
	}
}

func TestFormatTime(t *testing.T) {
	now := time.Date(2026, 11, 27, 17, 31, 0, 0, time.UTC)
	tests := []struct {
		name string
		when time.Time
		want string
	}{
		{"recent", time.Date(2026, 11, 20, 9, 5, 0, 0, time.UTC), "Nov 20 09:05"},
		{"day is padded with a space", time.Date(2026, 11, 5, 9, 5, 0, 0, time.UTC), "Nov  5 09:05"},
		{"five months ago is recent", time.Date(2026, 6, 28, 8, 0, 0, 0, time.UTC), "Jun 28 08:00"},
		{"old file shows the year", time.Date(2025, 1, 2, 9, 5, 0, 0, time.UTC), "Jan  2  2025"},
		{"seven months ago shows the year", now.Add(-210 * 24 * time.Hour), "May  1  2026"},
		{"future shows the year", time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), "Jan  1  2027"},
	}
	for _, tc := range tests {
		if got := FormatTime(tc.when, now); got != tc.want {
			t.Errorf("%s: FormatTime = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestTotalBlocks(t *testing.T) {
	tests := []struct {
		blocks []int64
		want   int64
	}{
		{nil, 0},
		{[]int64{8, 8}, 8},
		{[]int64{8, 8, 1}, 9}, // 17 blocks of 512 bytes = 8.5 KB, rounded up
		{[]int64{0, 0}, 0},
	}
	for _, tc := range tests {
		var entries []Entry
		for _, b := range tc.blocks {
			entries = append(entries, Entry{Blocks: b})
		}
		if got := TotalBlocks(entries); got != tc.want {
			t.Errorf("TotalBlocks(%v) = %d, want %d", tc.blocks, got, tc.want)
		}
	}
	if got := TotalLine([]Entry{{Blocks: 8}, {Blocks: 8}}); got != "total 8" {
		t.Errorf("TotalLine = %q, want %q", got, "total 8")
	}
}

func TestFormatLongLines(t *testing.T) {
	now := time.Date(2026, 11, 27, 17, 31, 0, 0, time.UTC)
	recent := time.Date(2026, 11, 20, 9, 5, 0, 0, time.UTC)
	entries := []Entry{
		{Name: "a", Mode: 0o644, Nlink: 1, Size: 6, ModTime: recent},
		{Name: "big", Mode: 0o755, Nlink: 12, Size: 12345, ModTime: recent},
		{Name: "dir", Mode: fs.ModeDir | 0o755, Nlink: 2, Size: 4096, ModTime: recent},
		{Name: "link", Mode: fs.ModeSymlink | 0o777, Nlink: 1, Size: 3, ModTime: recent, LinkTarget: "dir"},
	}
	want := []string{
		"-rw-r--r--  1 root root     6 Nov 20 09:05 a",
		"-rwxr-xr-x 12 root root 12345 Nov 20 09:05 big",
		"drwxr-xr-x  2 root root  4096 Nov 20 09:05 dir",
		"lrwxrwxrwx  1 root root     3 Nov 20 09:05 link -> dir",
	}
	got := FormatLongLines(entries, NewNames(), now)
	if len(got) != len(want) {
		t.Fatalf("got %d lines, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d:\n got %q\nwant %q", i, got[i], want[i])
		}
	}
}

func TestFormatLongLinesWithDevice(t *testing.T) {
	now := time.Date(2026, 11, 27, 17, 31, 0, 0, time.UTC)
	recent := time.Date(2026, 11, 20, 9, 5, 0, 0, time.UTC)
	entries := []Entry{
		{Name: "file", Mode: 0o644, Nlink: 1, Size: 100, ModTime: recent},
		{Name: "null", Mode: fs.ModeDevice | fs.ModeCharDevice | 0o666, Nlink: 1, Rdev: 259, ModTime: recent},
	}
	// "1, 3" needs 4 characters, so the size column is 4 wide.
	want := []string{
		"-rw-r--r-- 1 root root  100 Nov 20 09:05 file",
		"crw-rw-rw- 1 root root 1, 3 Nov 20 09:05 null",
	}
	got := FormatLongLines(entries, NewNames(), now)
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d:\n got %q\nwant %q", i, got[i], want[i])
		}
	}
}

func TestFormatLongLinesNoEntries(t *testing.T) {
	if got := FormatLongLines(nil, NewNames(), time.Now()); len(got) != 0 {
		t.Errorf("got %d lines, want none", len(got))
	}
}

func TestPad(t *testing.T) {
	if got := padLeft("ab", 5); got != "   ab" {
		t.Errorf("padLeft = %q", got)
	}
	if got := padRight("ab", 5); got != "ab   " {
		t.Errorf("padRight = %q", got)
	}
	if got := padLeft("abcdef", 3); got != "abcdef" {
		t.Errorf("padLeft must not cut: %q", got)
	}
	if got := padRight("αβ", 4); got != "αβ  " {
		t.Errorf("padRight counts characters, not bytes: %q", got)
	}
}
func TestFormatLongLinesMeasuredOnOtherEntries(t *testing.T) {
	now := time.Date(2026, 11, 27, 17, 31, 0, 0, time.UTC)
	recent := time.Date(2026, 11, 20, 9, 5, 0, 0, time.UTC)
	file := Entry{Name: "f", Mode: 0o644, Nlink: 1, Size: 5, ModTime: recent}
	dir := Entry{Name: "d", Mode: fs.ModeDir | 0o755, Nlink: 2, Size: 4096, ModTime: recent}

	// The size column is as wide as the biggest number among the measured entries.
	got := formatLongLines([]Entry{file}, []Entry{file, dir}, NewNames(), now)
	want := "-rw-r--r-- 1 root root    5 Nov 20 09:05 f"
	if len(got) != 1 || got[0] != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
