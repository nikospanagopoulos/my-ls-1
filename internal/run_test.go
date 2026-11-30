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
