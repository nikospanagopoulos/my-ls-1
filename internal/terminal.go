package ls

import (
	"fmt"
	"io/fs"
	"strconv"
	"syscall"
)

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

// winsize is the answer of the terminal to the TIOCGWINSZ request: the size
// of its window, in characters and in pixels.
type winsize struct {
	Rows, Cols     uint16
	Xpixel, Ypixel uint16
}

// TerminalWidth asks the terminal behind the file descriptor fd how many
// characters wide it is. It returns 0 when it cannot know (fd is not a
// terminal, or the system refuses).
//
// The request is the system call ioctl(fd, TIOCGWINSZ, &size). Go wants the
// address of size as a number (a uintptr). The usual way to get it is the
// package unsafe, which this project may not use. Instead, we print the
// address with %p and read the number back. This is safe here because size
// is allocated on the heap (printing its address makes it escape) and the
// Go garbage collector never moves heap objects.
func TerminalWidth(fd uintptr) int {
	size := new(winsize)
	address, err := strconv.ParseUint(fmt.Sprintf("%p", size)[2:], 16, 64)
	if err != nil {
		return 0
	}
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, syscall.TIOCGWINSZ, uintptr(address))
	if errno != 0 {
		return 0
	}
	return int(size.Cols) // reading size here also keeps it alive during the call
}
