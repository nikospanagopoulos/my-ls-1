package ls

import (
	"os"
	"strings"
)

// ReadEntries returns the entries of the directory at dir.
//
// Names that start with "." are hidden, unless opts.All is set. With opts.All
// the entries "." and ".." are added as well, because os.ReadDir does not
// return them. Symbolic links are described as links, they are never followed.
//
// The entries are not sorted here: ordering is the job of the caller.
func ReadEntries(dir string, opts Options) ([]Entry, error) {
	dirEntries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var entries []Entry

	// "." is the directory itself and ".." is its parent.
	if opts.All {
		for _, name := range []string{".", ".."} {
			entry, err := childEntry(dir, name, opts)
			if err != nil {
				return nil, err
			}
			entries = append(entries, entry)
		}
	}

	for _, dirEntry := range dirEntries {
		name := dirEntry.Name()
		if !opts.All && strings.HasPrefix(name, ".") {
			continue // a hidden entry, and -a was not given
		}
		entry, err := childEntry(dir, name, opts)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}

	return entries, nil
}

// childEntry is newChildEntry, but a plain listing (no -l and no -t) only
// prints names, so an entry that cannot be examined (a directory that can be
// read but not searched) still shows its name, like the real ls does.
func childEntry(dir, name string, opts Options) (Entry, error) {
	entry, err := newChildEntry(dir, name)
	if err != nil && !opts.Long && !opts.ByTime {
		return Entry{Name: name, Path: joinPath(dir, name)}, nil
	}
	return entry, err
}

// newChildEntry builds the Entry of the file called name inside dir.
// Name is the short name (what ls prints), Path leads to the file.
func newChildEntry(dir, name string) (Entry, error) {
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
