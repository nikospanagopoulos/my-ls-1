package ls

import (
	"errors"
	"io/fs"
	"os"
	"testing"
	"time"
)

// writeFile creates a file with the given content and fails the test on error.
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestNewEntryFromPathRegularFile(t *testing.T) {
	path := t.TempDir() + "/file.txt"
	writeFile(t, path, "hello\n")

	entry, err := NewEntryFromPath(path, false)
	if err != nil {
		t.Fatal(err)
	}

	if entry.Name != path || entry.Path != path {
		t.Errorf("name/path: got %q/%q, want %q", entry.Name, entry.Path, path)
	}
	if !entry.Mode.IsRegular() {
		t.Errorf("mode %v is not a regular file", entry.Mode)
	}
	if entry.Mode.Perm() != 0o644 {
		t.Errorf("permissions: got %o, want 644", entry.Mode.Perm())
	}
	if entry.Size != 6 {
		t.Errorf("size: got %d, want 6", entry.Size)
	}
	if entry.Nlink != 1 {
		t.Errorf("links: got %d, want 1", entry.Nlink)
	}
	if entry.UID != uint32(os.Getuid()) || entry.GID != uint32(os.Getgid()) {
		t.Errorf("owner: got %d:%d, want %d:%d", entry.UID, entry.GID, os.Getuid(), os.Getgid())
	}
	if entry.LinkTarget != "" {
		t.Errorf("a regular file has no link target, got %q", entry.LinkTarget)
	}
}

func TestNewEntryFromPathEmptyFile(t *testing.T) {
	path := t.TempDir() + "/empty"
	writeFile(t, path, "")

	entry, err := NewEntryFromPath(path, false)
	if err != nil {
		t.Fatal(err)
	}
	if entry.Size != 0 {
		t.Errorf("size: got %d, want 0", entry.Size)
	}
}

func TestNewEntryFromPathModTime(t *testing.T) {
	path := t.TempDir() + "/file.txt"
	writeFile(t, path, "x")
	want := time.Date(2025, time.January, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(path, want, want); err != nil {
		t.Fatal(err)
	}

	entry, err := NewEntryFromPath(path, false)
	if err != nil {
		t.Fatal(err)
	}
	if !entry.ModTime.Equal(want) {
		t.Errorf("modification time: got %v, want %v", entry.ModTime, want)
	}
}

func TestNewEntryFromPathHardLink(t *testing.T) {
	dir := t.TempDir()
	original := dir + "/original"
	second := dir + "/second"
	writeFile(t, original, "data")
	if err := os.Link(original, second); err != nil {
		t.Fatal(err)
	}

	a, err := NewEntryFromPath(original, false)
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewEntryFromPath(second, false)
	if err != nil {
		t.Fatal(err)
	}

	if a.Nlink != 2 || b.Nlink != 2 {
		t.Errorf("links: got %d and %d, want 2 and 2", a.Nlink, b.Nlink)
	}
	if a.Inode != b.Inode {
		t.Errorf("two names of one file must share the inode: %d != %d", a.Inode, b.Inode)
	}
}

func TestNewEntryFromPathDirectory(t *testing.T) {
	entry, err := NewEntryFromPath(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	if !entry.Mode.IsDir() {
		t.Errorf("mode %v is not a directory", entry.Mode)
	}
}

func TestNewEntryFromPathSymlink(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/target.txt", "hello")
	link := dir + "/link"
	if err := os.Symlink("target.txt", link); err != nil {
		t.Fatal(err)
	}

	// follow = false: the Entry describes the link itself.
	entry, err := NewEntryFromPath(link, false)
	if err != nil {
		t.Fatal(err)
	}
	if entry.Mode&fs.ModeSymlink == 0 {
		t.Errorf("mode %v is not a symbolic link", entry.Mode)
	}
	if entry.LinkTarget != "target.txt" {
		t.Errorf("target: got %q, want %q", entry.LinkTarget, "target.txt")
	}
	if entry.Size != int64(len("target.txt")) {
		t.Errorf("size of a link is the length of its target: got %d, want %d", entry.Size, len("target.txt"))
	}

	// follow = true: the Entry describes the file the link points to.
	entry, err = NewEntryFromPath(link, true)
	if err != nil {
		t.Fatal(err)
	}
	if !entry.Mode.IsRegular() {
		t.Errorf("followed link: mode %v is not a regular file", entry.Mode)
	}
	if entry.Size != 5 || entry.LinkTarget != "" {
		t.Errorf("followed link: got size %d and target %q", entry.Size, entry.LinkTarget)
	}
}

func TestNewEntryFromPathBrokenSymlink(t *testing.T) {
	link := t.TempDir() + "/broken"
	if err := os.Symlink("missing", link); err != nil {
		t.Fatal(err)
	}

	// Looking at the link itself works, even if its target does not exist.
	entry, err := NewEntryFromPath(link, false)
	if err != nil {
		t.Fatal(err)
	}
	if entry.LinkTarget != "missing" {
		t.Errorf("target: got %q, want %q", entry.LinkTarget, "missing")
	}

	// Following it fails, because there is nothing at the end.
	_, err = NewEntryFromPath(link, true)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("following a broken link: got %v, want ErrNotExist", err)
	}
}

func TestNewEntryFromPathMissing(t *testing.T) {
	_, err := NewEntryFromPath(t.TempDir()+"/nothing", false)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("got %v, want ErrNotExist", err)
	}
}
