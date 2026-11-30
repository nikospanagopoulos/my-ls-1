package ls

import (
	"strings"
	"testing"
)

func widthsOf(names []string) []int {
	w := make([]int, len(names))
	for i, n := range names {
		w[i] = len(n)
	}
	return w
}

func columnsOf(names []string, lineLength int) string {
	return formatColumns(widthsOf(names), func(i int) string { return names[i] }, lineLength)
}

func TestFormatColumnsEmpty(t *testing.T) {
	if got := columnsOf(nil, 80); got != "" {
		t.Errorf("got %q, want nothing", got)
	}
}

func TestFormatColumnsOneColumnWhenNarrow(t *testing.T) {
	got := columnsOf([]string{"aaaa", "bbbb", "cccc"}, 5)
	if got != "aaaa\nbbbb\ncccc\n" {
		t.Errorf("got %q", got)
	}
}

func TestFormatColumnsGoesDownFirst(t *testing.T) {
	// 4 names, 2 columns: the order is aaa ccc / bbb ddd.
	got := columnsOf([]string{"aaa", "bbb", "ccc", "ddd"}, 9)
	lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "aaa") || !strings.HasSuffix(lines[0], "ccc") ||
		!strings.HasPrefix(lines[1], "bbb") || !strings.HasSuffix(lines[1], "ddd") {
		t.Errorf("got %q", got)
	}
}

func TestFormatColumnsUsesTabs(t *testing.T) {
	got := columnsOf([]string{"aaaaaa", "b", "c", "d"}, 80)
	if !strings.Contains(got, "\t") {
		t.Errorf("expected a tab in %q", got)
	}
}

func TestFormatColumnsNoTrailingSpaces(t *testing.T) {
	got := columnsOf([]string{"one", "two", "three", "four", "five"}, 30)
	for _, line := range strings.Split(got, "\n") {
		if strings.HasSuffix(line, " ") || strings.HasSuffix(line, "\t") {
			t.Errorf("line %q ends with padding", line)
		}
	}
}

func TestChooseColumnsNeverMoreThanNames(t *testing.T) {
	cols, _ := chooseColumns([]int{1, 1}, 1000)
	if cols != 2 {
		t.Errorf("cols = %d, want 2", cols)
	}
}

func TestIndent(t *testing.T) {
	tests := []struct {
		from, to int
		want     string
	}{
		{0, 0, ""},
		{3, 5, "  "},
		{3, 8, "\t"},
		{3, 16, "\t\t"},
		{9, 12, "   "},
	}
	for _, tt := range tests {
		var b strings.Builder
		indent(&b, tt.from, tt.to)
		if b.String() != tt.want {
			t.Errorf("indent(%d,%d) = %q, want %q", tt.from, tt.to, b.String(), tt.want)
		}
	}
}
