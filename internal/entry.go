package ls

import (
	"io/fs"
	"os"
	"time"
)

// Entry holds everything ls may need to print about one file or folder.
// It is filled once, when the file is looked at, and then only read.
type Entry struct {
	Name       string      // the name as it is printed
	Path       string      // the path used to reach the file (to stat it, read a link, recurse)
	Mode       fs.FileMode // file type and permission bits
	Size       int64       // size in bytes (for a symbolic link: length of the target text)
	ModTime    time.Time   // time of the last modification
	Nlink      uint64      // number of names (hard links) that point to the file
	UID        uint32      // numeric id of the owner
	GID        uint32      // numeric id of the group
	Blocks     int64       // disk space used, in units of 512 bytes
	Rdev       uint64      // device number (only meaningful for device files)
	Inode      uint64      // inode number, the "identity number" of the file
	LinkTarget string      // where a symbolic link points; empty for other files
}

// NewEntryFromPath looks at the file at path and returns its Entry.
//
// If follow is false it uses lstat: for a symbolic link the Entry describes the
// link itself. If follow is true it uses stat: the Entry describes the file the
// link points to. The Name of the Entry is the path exactly as it was given.
func NewEntryFromPath(path string, follow bool) (Entry, error) {
	var info fs.FileInfo
	var err error
	if follow {
		info, err = os.Stat(path)
	} else {
		info, err = os.Lstat(path)
	}
	if err != nil {
		return Entry{}, err
	}

	// These fields are available on every operating system.
	entry := Entry{
		Name:    path,
		Path:    path,
		Mode:    info.Mode(),
		Size:    info.Size(),
		ModTime: info.ModTime(),
	}

	// These fields are not part of fs.FileInfo: they come from the raw
	// data of the operating system, read in stat.go.
	sys := readSys(info)
	entry.Nlink = sys.nlink
	entry.UID = sys.uid
	entry.GID = sys.gid
	entry.Blocks = sys.blocks
	entry.Rdev = sys.rdev
	entry.Inode = sys.inode

	// A symbolic link also has a target: the text stored inside the link.
	if entry.Mode&fs.ModeSymlink != 0 {
		entry.LinkTarget, err = os.Readlink(path)
		if err != nil {
			return Entry{}, err
		}
	}

	return entry, nil
}
