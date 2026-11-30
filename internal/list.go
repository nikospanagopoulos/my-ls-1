package ls

import (
	"io/fs"
	"os"
	"strings"
)

// ReadEntries returns the entries of the directory at dir.
//
// Names that start with "." are hidden, unless opts says otherwise (-a, -A).
// With -a the entries "." and ".." are added as well, because os.ReadDir does
// not return them. Symbolic links are described as links, never followed.
//
// details tells if the entries need all their information (size, time, owner,
// permissions...), which costs one system call for each entry. When it is
// false, only the name and the type of the file are filled, and these come
// for free with the directory itself: this is what makes a plain "ls -R" fast.
//
// The entries are not sorted here: ordering is the job of the caller.
func ReadEntries(dir string, opts Options, details bool) ([]Entry, error) {
	dirEntries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	entries := make([]Entry, 0, len(dirEntries)+2)

	// "." is the directory itself and ".." is its parent.
	if opts.ShowDots() {
		for _, name := range []string{".", ".."} {
			entry, err := newEntry(dir, name, fs.ModeDir, details)
			if err != nil {
				return nil, err
			}
			entries = append(entries, entry)
		}
	}

	for _, dirEntry := range dirEntries {
		name := dirEntry.Name()
		if !opts.ShowHidden() && strings.HasPrefix(name, ".") {
			continue // a hidden entry, and neither -a nor -A was given
		}
		entry, err := newEntry(dir, name, dirEntry.Type(), details)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}

	return entries, nil
}

// newEntry builds the Entry of the file called name inside dir.
// Name is the short name (what ls prints), Path leads to the file.
// kind is the type of the file as the directory itself reports it.
func newEntry(dir, name string, kind fs.FileMode, details bool) (Entry, error) {
	if !details {
		return Entry{Name: name, Path: joinPath(dir, name), Mode: kind}, nil
	}
	entry, err := NewEntryFromPath(joinPath(dir, name), false)
	if err != nil {
		return Entry{}, err
	}
	entry.Name = name
	return entry, nil
}

// joinPath puts a "/" between a directory path and a name, unless the
// directory path already ends with one. It never cleans the path: slashes
// typed by the user are kept, because ls prints them back (a///b///c).
func joinPath(dir, name string) string {
	if strings.HasSuffix(dir, "/") {
		return dir + name
	}
	return dir + "/" + name
}
