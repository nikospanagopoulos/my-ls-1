package ls

import (
	"strings"
	"testing"
)

// The expected texts below were taken from GNU ls 9.4 on a terminal.
func TestQuoteUTF8(t *testing.T) {
	q := &quoter{utf8: true}
	tests := []struct{ name, want string }{
		// Names that need nothing.
		{"plain", "plain"},
		{"-x", "-x"},
		{"a%b", "a%b"},
		{"a+b,c:d@e", "a+b,c:d@e"},
		{"a]b", "a]b"},
		{"x#", "x#"},
		{"x~", "x~"},
		{"{a", "{a"},
		{"a{b}", "a{b}"},
		{"é", "é"},
		// Characters that mean something to the shell.
		{"a b", "'a b'"},
		{"[", "'['"},
		{"a[b", "'a[b'"},
		{"a=b", "'a=b'"},
		{"a!b", "'a!b'"},
		{"a$b", "'a$b'"},
		{"a&b", "'a&b'"},
		{"a(b", "'a(b'"},
		{"a*b", "'a*b'"},
		{"a;b", "'a;b'"},
		{"a<b", "'a<b'"},
		{"a?b", "'a?b'"},
		{"a^b", "'a^b'"},
		{"a`b", "'a`b'"},
		{"a|b", "'a|b'"},
		{`a\b`, `'a\b'`},
		{`say"hi"`, `'say"hi"'`},
		// Special only at the start, or when alone.
		{"#x", "'#x'"},
		{"~x", "'~x'"},
		{"{", "'{'"},
		{"}", "'}'"},
		// A single quote: double quotes when they are enough.
		{"it's", `"it's"`},
		{"'", `"'"`},
		{"it's a", `"it's a"`},
		{"#it's", `"#it's"`},
		{"~it's", `"~it's"`},
		{"it'sé", `"it'sé"`},
		{"it's@", `"it's@"`},
		// ... and the long form when they are not.
		{"it's $x", `'it'\''s $x'`},
		{"it's!", `'it'\''s!'`},
		{"it's#", `'it'\''s#'`},
		{"it's{", `'it'\''s{'`},
		{"{'", `'{'\'''`},
		{`both'"x`, `'both'\''"x'`},
		// Characters that cannot be printed.
		{"a\tb", `'a'$'\t''b'`},
		{"a\nb", `'a'$'\n''b'`},
		{"a\x01b", `'a'$'\001''b'`},
		{"a\x01\x02b", `'a'$'\001\002''b'`},
		{"a\x7fb", `'a'$'\177''b'`},
		{"it's\tx", `'it'\''s'$'\t''x'`},
		{"\t'", `''$'\t'\'''`},
		{"'\t", `''\'''$'\t'`},
		{"'x\x01", `''\''x'$'\001'`},
		// The quirk of GNU ls: two more quotes at the start.
		{"it's\x01", `'''it'\''s'$'\001'`},
		{"x'\x01", `'''x'\'''$'\001'`},
		{"a\x01'b\x02", `'''a'$'\001'\''b'$'\002'`},
		// Bytes that are not UTF-8.
		{"it's\x80", `'''it'\''s'$'\200'`},
	}
	for _, test := range tests {
		if got := q.quote(test.name); got != test.want {
			t.Errorf("quote(%q) = %s, want %s", test.name, got, test.want)
		}
	}
}

func TestQuoteCLocale(t *testing.T) {
	// In the C locale, "é" is two bytes that cannot be printed.
	q := &quoter{utf8: false}
	tests := []struct{ name, want string }{
		{"é", `''$'\303\251'`},
		{"it'sé", `'''it'\''s'$'\303\251'`},
		{"plain", "plain"},
	}
	for _, test := range tests {
		if got := q.quote(test.name); got != test.want {
			t.Errorf("quote(%q) = %s, want %s", test.name, got, test.want)
		}
	}
}

func TestQuoteNil(t *testing.T) {
	// Not a terminal: the names are written as they are.
	var q *quoter
	if got := q.quote("a b"); got != "a b" {
		t.Errorf("got %q", got)
	}
	if q.someQuoted([]Entry{{Name: "a b"}}) {
		t.Error("a nil quoter quotes nothing")
	}
}

func TestIsUTF8Locale(t *testing.T) {
	tests := []struct {
		values []string
		want   bool
	}{
		{[]string{"", "", "en_US.UTF-8"}, true},
		{[]string{"", "", "el_GR.utf8"}, true},
		{[]string{"C", "", "en_US.UTF-8"}, false}, // LC_ALL wins
		{[]string{"", "C.UTF-8", "C"}, true},
		{[]string{"", "", ""}, false},
		{[]string{"POSIX"}, false},
	}
	for _, test := range tests {
		if got := IsUTF8Locale(test.values...); got != test.want {
			t.Errorf("IsUTF8Locale(%q) = %v, want %v", test.values, got, test.want)
		}
	}
}

// makeQuoteTree creates a directory with one name that needs quotes.
func makeQuoteTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"a b", "plain", "z"} {
		writeFile(t, dir+"/"+name, "")
	}
	return dir
}

func TestRunQuotesOnTerminal(t *testing.T) {
	dir := makeQuoteTree(t)
	env := testEnv
	env.Terminal = true
	env.Width = 80

	// Columns: the names without quotes get a space before them.
	out, _, _ := Run([]string{dir}, env)
	if want := "'a b'   plain   z\n"; out != want {
		t.Errorf("columns: got %q, want %q", out, want)
	}

	// One per line: quotes, but no space.
	out, _, _ = Run([]string{"-1", dir}, env)
	if want := "'a b'\nplain\nz\n"; out != want {
		t.Errorf("-1: got %q, want %q", out, want)
	}

	// Long format: the space too.
	out, _, _ = Run([]string{"-l", dir}, env)
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) != 4 || !strings.HasSuffix(lines[1], " 'a b'") ||
		!strings.HasSuffix(lines[2], "  plain") || !strings.HasSuffix(lines[3], "  z") {
		t.Errorf("-l: got %q", out)
	}

	// Not a terminal: no quotes at all.
	env.Terminal = false
	out, _, _ = Run([]string{dir}, env)
	if want := "a b\nplain\nz\n"; out != want {
		t.Errorf("pipe: got %q, want %q", out, want)
	}
}

func TestRunQuotesLinkTargetAndHeader(t *testing.T) {
	dir := t.TempDir()
	mkdir(t, dir+"/d b")
	symlink(t, "a target", dir+"/d b/link")
	env := testEnv
	env.Terminal = true

	out, _, _ := Run([]string{"--color=never", "-l", dir + "/d b"}, env)
	if !strings.HasSuffix(out, " link -> 'a target'\n") {
		t.Errorf("the target must be quoted, without alignment space: %q", out)
	}

	out, _, _ = Run([]string{"--color=never", "-R", dir}, env)
	if !strings.Contains(out, "\n'"+dir+"/d b':\n") {
		t.Errorf("the header must be quoted: %q", out)
	}
}

func TestRunNoAlignmentWithoutQuotes(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/plain", "")
	env := testEnv
	env.Terminal = true
	env.Width = 80
	out, _, _ := Run([]string{dir}, env)
	if out != "plain\n" {
		t.Errorf("got %q", out)
	}
}
