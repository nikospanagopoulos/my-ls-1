package ls

import (
	"io/fs"
	"syscall"
)

// sysInfo holds the file information that fs.FileInfo does not provide.
type sysInfo struct {
	nlink  uint64 // number of hard links
	uid    uint32 // numeric id of the owner
	gid    uint32 // numeric id of the group
	blocks int64  // disk space used, in units of 512 bytes
	rdev   uint64 // device number
	inode  uint64 // inode number
}

// readSys extracts sysInfo from the raw operating-system data of a file.
//
// This is the only place that touches syscall.Stat_t, whose layout is specific
// to the operating system. The project targets Linux, so this file is written
// for Linux. The explicit conversions keep it independent of the exact number
// types, which differ between systems and processors.
func readSys(info fs.FileInfo) sysInfo {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		// Not the data we expect: return zero values instead of crashing.
		return sysInfo{}
	}
	return sysInfo{
		nlink:  uint64(stat.Nlink),
		uid:    uint32(stat.Uid),
		gid:    uint32(stat.Gid),
		blocks: int64(stat.Blocks),
		rdev:   uint64(stat.Rdev),
		inode:  uint64(stat.Ino),
	}
}
