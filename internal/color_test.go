package ls

import (
	"io/fs"
	"testing"
)

func TestPaletteDefaults(t *testing.T) {
	p := newPalette("")
	tests := []struct {
		name string
		mode fs.FileMode
		want string
	}{
		{"d", fs.ModeDir | 0o755, "01;34"},
		{"d", fs.ModeDir | fs.ModeSticky | 0o777, "30;42"},
		{"d", fs.ModeDir | 0o777, "34;42"},
		{"d", fs.ModeDir | fs.ModeSticky | 0o755, "37;44"},
		{"l", fs.ModeSymlink | 0o777, "01;36"},
		{"p", fs.ModeNamedPipe | 0o644, "33"},
		{"s", fs.ModeSocket | 0o644, "01;35"},
		{"b", fs.ModeDevice | 0o644, "01;33"},
		{"c", fs.ModeDevice | fs.ModeCharDevice | 0o644, "01;33"},
		{"x", 0o755, "01;32"},
		{"su", fs.ModeSetuid | 0o755, "37;41"},
		{"sg", fs.ModeSetgid | 0o755, "30;43"},
		{"plain", 0o644, ""},
	}
	for _, tt := range tests {
		if got := p.codeFor(tt.name, tt.mode, 1); got != tt.want {
			t.Errorf("%s %v: got %q, want %q", tt.name, tt.mode, got, tt.want)
		}
	}
}

func TestPaletteLSColors(t *testing.T) {
	p := newPalette("di=1;32:*.gz=31:*.TXT=35:rs=00:ln=target:bad")
	if got := p.codeFor("d", fs.ModeDir|0o755, 1); got != "1;32" {
		t.Errorf("directory: %q", got)
	}
	if got := p.codeFor("a.gz", 0o644, 1); got != "31" {
		t.Errorf("extension: %q", got)
	}
	if got := p.codeFor("a.txt", 0o644, 1); got != "35" {
		t.Errorf("extension ignoring case: %q", got)
	}
	if p.reset != "00" || !p.lnTarget {
		t.Errorf("reset=%q lnTarget=%v", p.reset, p.lnTarget)
	}
}

func TestPaletteLastExtensionWins(t *testing.T) {
	p := newPalette("*.c=1:*.c=2")
	if got, _ := p.extCode("x.c"); got != "2" {
		t.Errorf("got %q, want the last definition", got)
	}
}

func TestIsColored(t *testing.T) {
	for code, want := range map[string]bool{"": false, "0": false, "00": false, "01;34": true} {
		if isColored(code) != want {
			t.Errorf("isColored(%q) != %v", code, want)
		}
	}
}

func TestStylerWrap(t *testing.T) {
	s := newStyler("")
	dir := Entry{Name: "d", Mode: fs.ModeDir | 0o755}
	first := s.name(dir)
	if first != "\x1b[0m\x1b[01;34md\x1b[0m" {
		t.Errorf("first = %q", first)
	}
	if second := s.name(dir); second != "\x1b[01;34md\x1b[0m" {
		t.Errorf("second = %q: the leading reset must be written only once", second)
	}
	if plain := s.name(Entry{Name: "f", Mode: 0o644}); plain != "f" {
		t.Errorf("plain file = %q", plain)
	}
}

func TestNilStylerIsPlain(t *testing.T) {
	var s *styler
	e := Entry{Name: "d", Mode: fs.ModeDir, LinkTarget: "t"}
	if s.name(e) != "d" || s.target(e) != "t" {
		t.Error("a nil styler must not change the text")
	}
}
