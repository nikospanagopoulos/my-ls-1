package ls

import "io/fs"

// IsTerminal reports whether info, the information about the standard output,
// describes a terminal. We cannot ask the system directly (the allowed
// packages have no isatty), so we look at the type of the file: a terminal is
// a character device. /dev/null is a character device too, but not a terminal;
// like the other memory devices, its major number is 1.
func IsTerminal(info fs.FileInfo) bool {
	if info.Mode()&fs.ModeCharDevice == 0 {
		return false
	}
	return major(readSys(info).rdev) != 1
}
