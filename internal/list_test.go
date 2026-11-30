package ls

import (
	"errors"
	"io/fs"
	"os"
	"syscall"
	"testing"
)

// makeTree creates, inside a new temporary directory:
// the files a and b, the hidden file .hidden, and the sub-directory sub.
// It returns the path of the temporary directory.
func makeTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir+"/a", "a")
	writeFile(t, dir+"/b", "b")
	writeFile(t, dir+"/.hidden", "h")
	if err := os.Mkdir(dir+"/sub", 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// checkNames fails the test unless entries has exactly the wanted names,
// in any order.
func checkNames(t *testing.T, entries []Entry, want ...string) {
	t.Helper()
	if len(entries) != len(want) {
		t.Fatalf("got %d entries, want %d (%v)", len(entries), len(want), want)
	}
	found := map[string]bool{}
	for _, entry := range entries {
		found[entry.Name] = true
	}
	for _, name := range want {
		if !found[name] {
			t.Errorf("missing entry %q", name)
		}
	}
}

func TestReadEntriesHidesDotFiles(t *testing.T) {
	entries, err := ReadEntries(makeTree(t), Options{}, true)
	if err != nil {
		t.Fatal(err)
	}
	checkNames(t, entries, "a", "b", "sub")
}

func TestReadEntriesAll(t *testing.T) {
	dir := makeTree(t)
	entries, err := ReadEntries(dir, Options{All: true}, true)
	if err != nil {
		t.Fatal(err)
	}
	checkNames(t, entries, ".", "..", ".hidden", "a", "b", "sub")

	for _, entry := range entries {
		if entry.Name == ".." {
			if entry.Path != dir+"/.." || !entry.Mode.IsDir() {
				t.Errorf("..: got path %q and mode %v", entry.Path, entry.Mode)
			}
		}
	}
}

func TestReadEntriesNameAndPath(t *testing.T) {
	dir := makeTree(t)
	entries, err := ReadEntries(dir, Options{}, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name == "a" && entry.Path != dir+"/a" {
			t.Errorf("path of a: got %q, want %q", entry.Path, dir+"/a")
		}
	}
}

func TestReadEntriesEmptyDirectory(t *testing.T) {
	dir := t.TempDir()

	entries, err := ReadEntries(dir, Options{}, true)
	if err != nil {
		t.Fatal(err)
	}
	checkNames(t, entries)

	entries, err = ReadEntries(dir, Options{All: true}, true)
	if err != nil {
		t.Fatal(err)
	}
	checkNames(t, entries, ".", "..")
}

func TestReadEntriesOnlyHiddenFiles(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/.one", "1")

	entries, err := ReadEntries(dir, Options{}, true)
	if err != nil {
		t.Fatal(err)
	}
	checkNames(t, entries)
}

func TestReadEntriesDoesNotFollowLinks(t *testing.T) {
	dir := makeTree(t)
	if err := os.Symlink("sub", dir+"/link"); err != nil {
		t.Fatal(err)
	}

	entries, err := ReadEntries(dir, Options{}, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name == "link" {
			if entry.Mode&fs.ModeSymlink == 0 || entry.LinkTarget != "sub" {
				t.Errorf("link: got mode %v and target %q", entry.Mode, entry.LinkTarget)
			}
			return
		}
	}
	t.Error("the link is missing")
}

func TestReadEntriesErrors(t *testing.T) {
	dir := makeTree(t)

	if _, err := ReadEntries(dir+"/nothing", Options{}, true); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing directory: got %v, want ErrNotExist", err)
	}
	if _, err := ReadEntries(dir+"/a", Options{}, true); !errors.Is(err, syscall.ENOTDIR) {
		t.Errorf("a file instead of a directory: got %v, want ENOTDIR", err)
	}
}

func TestReadEntriesPermissionDenied(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can read every directory")
	}
	dir := t.TempDir() + "/locked"
	if err := os.Mkdir(dir, 0o000); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o755) // so the temporary directory can be removed

	if _, err := ReadEntries(dir, Options{}, true); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("got %v, want ErrPermission", err)
	}
}

func TestJoinPath(t *testing.T) {
	tests := []struct{ dir, name, want string }{
		{"dir", "a", "dir/a"},
		{"dir/", "a", "dir/a"},
		{"dir///", "a", "dir///a"},
		{".", "a", "./a"},
		{"/", "a", "/a"},
		{"dir", ".", "dir/."},
	}
	for _, tc := range tests {
		if got := joinPath(tc.dir, tc.name); got != tc.want {
			t.Errorf("joinPath(%q, %q) = %q, want %q", tc.dir, tc.name, got, tc.want)
		}
	}
}

func TestReadEntriesPlainListingOfUnsearchableDirectory(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can examine every file")
	}
	dir := makeTree(t)
	if err := os.Chmod(dir, 0o444); err != nil { // can read the names, cannot examine them
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o755)

	// A plain listing only needs the names.
	entries, err := ReadEntries(dir, Options{}, false)
	if err != nil {
		t.Fatal(err)
	}
	checkNames(t, entries, "a", "b", "sub")

	// -l needs the details of every entry, so it is an error.
	if _, err := ReadEntries(dir, Options{Long: true}, true); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("-l: got %v, want ErrPermission", err)
	}
}
