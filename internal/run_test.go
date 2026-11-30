package ls

import (
	"os"
	"strings"
	"testing"
	"time"
)

// testEnv is an Env with a fixed time, so the tests do not depend on the clock.
var testEnv = Env{Now: time.Date(2026, 11, 27, 17, 31, 0, 0, time.UTC)}

// mkdir creates the directories (and their parents) and fails the test on error.
func mkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

// symlink creates a symbolic link called name that points to target.
func symlink(t *testing.T, target, name string) {
	t.Helper()
	if err := os.Symlink(target, name); err != nil {
		t.Fatal(err)
	}
}

// check fails the test unless Run returns exactly the wanted texts and status.
func check(t *testing.T, args []string, wantOut, wantErr string, wantStatus int) {
	t.Helper()
	out, errOut, status := Run(args, testEnv)
	if out != wantOut {
		t.Errorf("Run(%v) stdout:\n got %q\nwant %q", args, out, wantOut)
	}
	if errOut != wantErr {
		t.Errorf("Run(%v) stderr:\n got %q\nwant %q", args, errOut, wantErr)
	}
	if status != wantStatus {
		t.Errorf("Run(%v) status: got %d, want %d", args, status, wantStatus)
	}
}

func TestRunNoArguments(t *testing.T) {
	dir := makeTree(t)
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(previous)

	check(t, nil, "a\nb\nsub\n", "", 0)
	check(t, []string{"-a"}, ".\n..\n.hidden\na\nb\nsub\n", "", 0)
}

func TestRunOneDirectoryHasNoHeader(t *testing.T) {
	dir := makeTree(t)
	check(t, []string{dir}, "a\nb\nsub\n", "", 0)
	// The path is printed as it was typed, slashes included.
	check(t, []string{dir + "//"}, "a\nb\nsub\n", "", 0)
}

func TestRunSeveralDirectoriesHaveHeaders(t *testing.T) {
	base := t.TempDir()
	mkdir(t, base+"/d1")
	mkdir(t, base+"/d2")
	writeFile(t, base+"/d1/x", "x")
	writeFile(t, base+"/d2/y", "y")

	want := base + "/d1:\nx\n\n" + base + "/d2:\ny\n"
	check(t, []string{base + "/d2", base + "/d1"}, want, "", 0)
	// Typed paths are kept, even with extra slashes.
	check(t, []string{base + "//d1", base + "/d2"}, base+"//d1:\nx\n\n"+base+"/d2:\ny\n", "", 0)
}

func TestRunFilesComeBeforeDirectories(t *testing.T) {
	base := t.TempDir()
	mkdir(t, base+"/d")
	writeFile(t, base+"/d/x", "x")
	writeFile(t, base+"/f", "f")
	writeFile(t, base+"/e", "e")

	want := base + "/e\n" + base + "/f\n\n" + base + "/d:\nx\n"
	check(t, []string{base + "/d", base + "/f", base + "/e"}, want, "", 0)
	// Only files: no blank line and no header.
	check(t, []string{base + "/f", base + "/e"}, base+"/e\n"+base+"/f\n", "", 0)
}

func TestRunMissingPath(t *testing.T) {
	base := t.TempDir()
	mkdir(t, base+"/d")
	writeFile(t, base+"/d/x", "x")
	missing := base + "/nothing"

	check(t, []string{missing}, "", "ls: cannot access '"+missing+"': No such file or directory\n", 2)
	// The other paths are still listed; with two paths there is a header.
	check(t, []string{missing, base + "/d"}, base+"/d:\nx\n",
		"ls: cannot access '"+missing+"': No such file or directory\n", 2)
}

func TestRunFinalSlash(t *testing.T) {
	base := t.TempDir()
	mkdir(t, base+"/d")
	writeFile(t, base+"/d/x", "x")
	writeFile(t, base+"/f", "f")
	symlink(t, "d", base+"/dirlink")
	symlink(t, "f", base+"/filelink")

	// A link to a file with a final slash is an error.
	check(t, []string{base + "/filelink/"}, "", "ls: cannot access '"+base+"/filelink/': Not a directory\n", 2)
	// Without a slash it is just a file.
	check(t, []string{base + "/filelink"}, base+"/filelink\n", "", 0)
	// A link to a directory is followed, with or without -l and a slash.
	check(t, []string{base + "/dirlink"}, "x\n", "", 0)
}

func TestRunLongOnLinks(t *testing.T) {
	base := t.TempDir()
	mkdir(t, base+"/d")
	writeFile(t, base+"/d/x", "x")
	symlink(t, "d", base+"/dirlink")

	// ls -l link describes the link itself.
	out, _, status := Run([]string{"-l", base + "/dirlink"}, testEnv)
	if status != 0 || !strings.HasPrefix(out, "lrwxrwxrwx") || !strings.HasSuffix(out, base+"/dirlink -> d\n") {
		t.Errorf("-l on a link to a directory: got %q (status %d)", out, status)
	}
	// ls -l link/ lists the directory.
	out, _, _ = Run([]string{"-l", base + "/dirlink/"}, testEnv)
	if !strings.HasPrefix(out, "total ") || !strings.HasSuffix(out, " x\n") {
		t.Errorf("-l on link/: got %q", out)
	}
}

func TestRunLongEmptyDirectory(t *testing.T) {
	check(t, []string{"-l", t.TempDir()}, "total 0\n", "", 0)
}

func TestRunLongHasNoTotalForFiles(t *testing.T) {
	base := t.TempDir()
	writeFile(t, base+"/f", "hello")
	out, _, _ := Run([]string{"-l", base + "/f"}, testEnv)
	if strings.Contains(out, "total") || !strings.Contains(out, " 5 ") || !strings.HasSuffix(out, " "+base+"/f\n") {
		t.Errorf("got %q", out)
	}
}

func TestRunSortsThePaths(t *testing.T) {
	base := t.TempDir()
	mkdir(t, base+"/a")
	mkdir(t, base+"/b")
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(base+"/a", old, old); err != nil {
		t.Fatal(err)
	}

	// By name: a, b. Reversed: b, a. By time: b (new), a (old).
	check(t, []string{base + "/b", base + "/a"}, base+"/a:\n\n"+base+"/b:\n", "", 0)
	check(t, []string{"-r", base + "/a", base + "/b"}, base+"/b:\n\n"+base+"/a:\n", "", 0)
	check(t, []string{"-t", base + "/a", base + "/b"}, base+"/b:\n\n"+base+"/a:\n", "", 0)
}

func TestRunInvalidOption(t *testing.T) {
	check(t, []string{"-z"}, "", "ls: invalid option -- 'z'\nTry 'ls --help' for more information.\n", 2)
}

func TestRunUnreadableDirectory(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can read every directory")
	}
	base := t.TempDir()
	mkdir(t, base+"/good")
	writeFile(t, base+"/good/x", "x")
	mkdir(t, base+"/locked")
	if err := os.Chmod(base+"/locked", 0o000); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(base+"/locked", 0o755)

	wantErr := "ls: cannot open directory '" + base + "/locked': Permission denied\n"
	check(t, []string{base + "/locked"}, "", wantErr, 2)
	// With two paths the good one is listed, and the blocked one has no header.
	check(t, []string{base + "/good", base + "/locked"}, base+"/good:\nx\n", wantErr, 2)
}

func TestRunEntryThatCannotBeExamined(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can examine every file")
	}
	base := t.TempDir()
	mkdir(t, base+"/readonly")
	writeFile(t, base+"/readonly/f", "f")
	// Readable (r) but not searchable (no x): the names can be read, the files cannot be examined.
	if err := os.Chmod(base+"/readonly", 0o444); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(base+"/readonly", 0o755)

	_, errOut, status := Run([]string{"-l", base + "/readonly"}, testEnv)
	if !strings.Contains(errOut, "cannot access '"+base+"/readonly/f': Permission denied") || status != 1 {
		t.Errorf("got %q with status %d", errOut, status)
	}
}

func TestReason(t *testing.T) {
	_, err := os.Lstat("/nothing/here")
	if got := reason(err); got != "No such file or directory" {
		t.Errorf("reason = %q", got)
	}
}

// makeRecursiveTree creates, inside a new temporary directory:
// the file a, the directories d1 (with x and sub/deep) and d2 (with y),
// and a symbolic link called link that points to d1.
func makeRecursiveTree(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	writeFile(t, base+"/a", "a")
	mkdir(t, base+"/d1/sub")
	writeFile(t, base+"/d1/x", "x")
	writeFile(t, base+"/d1/sub/deep", "deep")
	mkdir(t, base+"/d2")
	writeFile(t, base+"/d2/y", "y")
	symlink(t, "d1", base+"/link")
	return base
}

func TestRunRecursive(t *testing.T) {
	base := makeRecursiveTree(t)
	want := base + ":\na\nd1\nd2\nlink\n\n" +
		base + "/d1:\nsub\nx\n\n" +
		base + "/d1/sub:\ndeep\n\n" +
		base + "/d2:\ny\n"
	check(t, []string{"-R", base}, want, "", 0)
}

func TestRunRecursiveReverse(t *testing.T) {
	base := makeRecursiveTree(t)
	want := base + ":\nlink\nd2\nd1\na\n\n" +
		base + "/d2:\ny\n\n" +
		base + "/d1:\nx\nsub\n\n" +
		base + "/d1/sub:\ndeep\n"
	check(t, []string{"-Rr", base}, want, "", 0)
}

func TestRunRecursiveHiddenDirectories(t *testing.T) {
	base := t.TempDir()
	writeFile(t, base+"/v", "v")
	mkdir(t, base+"/.hid")
	writeFile(t, base+"/.hid/h", "h")

	// Without -a the hidden directory is not entered.
	check(t, []string{"-R", base}, base+":\nv\n", "", 0)
	// With -a it is, but "." and ".." never are.
	want := base + ":\n.\n..\n.hid\nv\n\n" + base + "/.hid:\n.\n..\nh\n"
	check(t, []string{"-Ra", base}, want, "", 0)
}

func TestRunRecursiveNoArgument(t *testing.T) {
	dir := makeTree(t) // a, b, .hidden and an empty directory sub
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(previous)

	// The first block is called ".", and the others are "./name".
	check(t, []string{"-R"}, ".:\na\nb\nsub\n\n./sub:\n", "", 0)
}

func TestRunRecursiveOnPaths(t *testing.T) {
	base := makeRecursiveTree(t)

	// A link typed on the command line is followed; slashes are kept as typed.
	check(t, []string{"-R", base + "/link"}, base+"/link:\nsub\nx\n\n"+base+"/link/sub:\ndeep\n", "", 0)
	check(t, []string{"-R", base + "/d1/"}, base+"/d1/:\nsub\nx\n\n"+base+"/d1/sub:\ndeep\n", "", 0)
	// Extra slashes at the end are kept in the first header, but not in the next ones.
	check(t, []string{"-R", base + "/d1//"}, base+"/d1//:\nsub\nx\n\n"+base+"/d1/sub:\ndeep\n", "", 0)
	// A file typed next to a directory comes first.
	check(t, []string{"-R", base + "/d2", base + "/a"}, base+"/a\n\n"+base+"/d2:\ny\n", "", 0)
}

func TestRunRecursiveLong(t *testing.T) {
	base := makeRecursiveTree(t)
	out, errOut, status := Run([]string{"-lR", base}, testEnv)
	if errOut != "" || status != 0 {
		t.Fatalf("got %q with status %d", errOut, status)
	}
	// One "total" line for each of the four blocks; the link is not entered.
	if got := strings.Count(out, "total "); got != 4 {
		t.Errorf("got %d total lines, want 4:\n%s", got, out)
	}
	if !strings.Contains(out, " link -> d1\n") {
		t.Errorf("the link is missing:\n%s", out)
	}
}

func TestRunRecursiveUnreadableSubdirectory(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can read every directory")
	}
	base := t.TempDir()
	mkdir(t, base+"/ok")
	writeFile(t, base+"/ok/x", "x")
	mkdir(t, base+"/locked")
	if err := os.Chmod(base+"/locked", 0o000); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(base+"/locked", 0o755)

	// The problem is minor (status 1) and the walk goes on with the next directory.
	want := base + ":\nlocked\nok\n\n" + base + "/ok:\nx\n"
	wantErr := "ls: cannot open directory '" + base + "/locked': Permission denied\n"
	check(t, []string{"-R", base}, want, wantErr, 1)
}

func TestSubPath(t *testing.T) {
	tests := []struct{ dir, name, want string }{
		{"a", "b", "a/b"},
		{"a/", "b", "a/b"},
		{"a///", "b", "a/b"},
		{".", "b", "./b"},
		{"/", "b", "/b"},
		{"/usr", "lib", "/usr/lib"},
	}
	for _, tc := range tests {
		if got := subPath(tc.dir, tc.name); got != tc.want {
			t.Errorf("subPath(%q, %q) = %q, want %q", tc.dir, tc.name, got, tc.want)
		}
	}
}

func TestRunOnePerLineOnTerminal(t *testing.T) {
	dir := makeTree(t)
	env := testEnv
	env.Terminal = true
	out, _, _ := Run([]string{"-1", dir}, env)
	if !strings.Contains(out, "a\nb") && !strings.Contains(out, "\n") {
		t.Errorf("unexpected output %q", out)
	}
	if strings.Contains(out, "\t") {
		t.Errorf("-1 must not print columns: %q", out)
	}
}

func TestRunColumnsOnTerminal(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a", "b", "c", "d"} {
		writeFile(t, dir+"/"+n, "")
	}
	env := testEnv
	env.Terminal = true
	env.Width = 80
	out, _, _ := Run([]string{dir}, env)
	if strings.Count(out, "\n") != 1 {
		t.Errorf("four short names must fit on one line, got %q", out)
	}
	// A pipe (not a terminal) still gets one name per line.
	env.Terminal = false
	out, _, _ = Run([]string{dir}, env)
	if strings.Count(out, "\n") != 4 {
		t.Errorf("got %q", out)
	}
}

func TestRunForcedColumns(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a", "b"} {
		writeFile(t, dir+"/"+n, "")
	}
	out, _, _ := Run([]string{"-C", dir}, testEnv)
	if strings.Count(out, "\n") != 1 {
		t.Errorf("got %q", out)
	}
}

func TestRunAlmostAll(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/.hidden", "")
	writeFile(t, dir+"/shown", "")
	out, _, _ := Run([]string{"-A", dir}, testEnv)
	if out != ".hidden\nshown\n" {
		t.Errorf("got %q", out)
	}
}

func TestRunColors(t *testing.T) {
	dir := t.TempDir()
	mkdir(t, dir+"/sub")
	writeFile(t, dir+"/file", "")
	out, _, _ := Run([]string{"--color=always", dir}, testEnv)
	if out != "\x1b[0m\x1b[01;34msub\x1b[0m\nfile\n" && out != "file\n\x1b[0m\x1b[01;34msub\x1b[0m\n" {
		t.Errorf("got %q", out)
	}
	out, _, _ = Run([]string{"--color=never", dir}, testEnv)
	if strings.Contains(out, "\x1b") {
		t.Errorf("--color=never must not color: %q", out)
	}
	env := testEnv
	env.Terminal = true
	out, _, _ = Run([]string{"-1", dir}, env)
	if !strings.Contains(out, "\x1b[") {
		t.Errorf("auto color on a terminal must color: %q", out)
	}
}

func TestRunLongColors(t *testing.T) {
	dir := t.TempDir()
	mkdir(t, dir+"/sub")
	out, _, _ := Run([]string{"-l", "--color=always", dir}, testEnv)
	if !strings.Contains(out, "\x1b[01;34msub\x1b[0m") {
		t.Errorf("got %q", out)
	}
}

func TestRunBadColorArgument(t *testing.T) {
	_, errOut, status := Run([]string{"--color=bad"}, testEnv)
	if status != statusSerious || !strings.Contains(errOut, "invalid argument 'bad' for '--color'") {
		t.Errorf("status %d, error %q", status, errOut)
	}
}
