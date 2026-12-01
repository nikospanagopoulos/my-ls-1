package ls

import (
	"io/fs"
	"strconv"
	"strings"
	"time"
)

// sixMonths is the limit ls uses to decide how to print a time: a file
// changed less than this long ago shows "Nov 27 17:31", an older one (or one
// from the future) shows the year: "Nov 27  2025". GNU ls uses half of the
// average length of a year, 31556952 seconds.
const sixMonths = 31556952 / 2 * time.Second

// FormatMode returns the 10 characters at the start of a long line:
// the file type followed by the permissions, like "-rwxr-xr-x".
func FormatMode(mode fs.FileMode) string {
	var b [10]byte
	b[0] = typeChar(mode)

	// Nine permission bits: owner, group, other, each one r, w, x.
	// The highest bit (0400) is the first letter.
	const letters = "rwxrwxrwx"
	for i := 0; i < 9; i++ {
		if mode&(1<<(8-uint(i))) != 0 {
			b[i+1] = letters[i]
		} else {
			b[i+1] = '-'
		}
	}

	// The special bits take the place of an "x":
	// lower case when "x" is also set, upper case when it is not.
	if mode&fs.ModeSetuid != 0 {
		b[3] = special(b[3], 's', 'S')
	}
	if mode&fs.ModeSetgid != 0 {
		b[6] = special(b[6], 's', 'S')
	}
	if mode&fs.ModeSticky != 0 {
		b[9] = special(b[9], 't', 'T')
	}
	return string(b[:])
}

// typeChar returns the letter that describes the type of the file.
func typeChar(mode fs.FileMode) byte {
	switch {
	case mode&fs.ModeDir != 0:
		return 'd'
	case mode&fs.ModeSymlink != 0:
		return 'l'
	case mode&fs.ModeNamedPipe != 0:
		return 'p'
	case mode&fs.ModeSocket != 0:
		return 's'
	case mode&fs.ModeDevice != 0:
		if mode&fs.ModeCharDevice != 0 {
			return 'c'
		}
		return 'b'
	}
	return '-'
}

// special picks the letter for a special bit, depending on the old character.
func special(old, withX, withoutX byte) byte {
	if old == 'x' {
		return withX
	}
	return withoutX
}

// isDevice reports whether the file is a character or block device.
func isDevice(mode fs.FileMode) bool {
	return mode&fs.ModeDevice != 0
}

// major returns the major number of a Linux device number.
// The bits of the two numbers are mixed together, so they are separated here
// the same way the C library does it.
func major(dev uint64) uint64 {
	return (dev>>8)&0xfff | (dev>>32)&^uint64(0xfff)
}

// minor returns the minor number of a Linux device number.
func minor(dev uint64) uint64 {
	return dev&0xff | (dev>>12)&^uint64(0xff)
}

// FormatTime returns the modification time the way ls -l prints it.
// now is the current time; it is a parameter so tests can fix it.
func FormatTime(t, now time.Time) string {
	if t.After(now.Add(-sixMonths)) && t.Before(now) {
		return t.Format("Jan _2 15:04") // recent: month, day, hour and minute
	}
	return t.Format("Jan _2  2006") // old or in the future: month, day, year
}

// TotalBlocks returns the number printed on the "total" line: the disk space
// used by the entries, in blocks of 1024 bytes. The entries store 512-byte
// blocks, so we halve the sum, rounding up.
func TotalBlocks(entries []Entry) int64 {
	var sum int64
	for _, entry := range entries {
		sum += entry.Blocks
	}
	return (sum + 1) / 2
}

// TotalLine returns the first line of a long listing, e.g. "total 24".
func TotalLine(entries []Entry) string {
	return totalLine(entries, false)
}

// totalLine is TotalLine with the choice of -h: the number of blocks of 1024
// bytes is then written like a size ("total 4.0K").
func totalLine(entries []Entry, human bool) string {
	blocks := TotalBlocks(entries)
	if human {
		return "total " + humanSize(blocks*1024)
	}
	return "total " + strconv.FormatInt(blocks, 10)
}

// sizeText returns the size of an entry as it is printed, in bytes or with -h.
func sizeText(entry Entry, human bool) string {
	if human {
		return humanSize(entry.Size)
	}
	return strconv.FormatInt(entry.Size, 10)
}

// layout holds the width of each column of a long listing.
type layout struct {
	nlink, owner, group int  // widths of the link count, owner and group
	size                int  // width of the size column
	major, minor        int  // widths of the two numbers of a device
	alignQuotes         bool // some names have quotes: the others get a space before them
}

// FormatLongLines returns one line for each entry, with all the columns
// aligned. It does not return the "total" line: see TotalLine.
func FormatLongLines(entries []Entry, names *Names, now time.Time) []string {
	return formatLongLines(entries, entries, names, now)
}

// formatLongLines builds the lines of entries, but measures the width of the
// columns on measured. Usually both are the same list. They differ for the
// files typed on the command line: the real ls measures them together with
// the directories typed next to them, so we do the same.
func formatLongLines(entries, measured []Entry, names *Names, now time.Time) []string {
	return formatStyledLines(entries, measured, names, now, nil, nil, false)
}

// formatStyledLines is formatLongLines with colors and quotes: style writes
// the names (a nil style writes them plain), q puts the quotes of the
// terminal (a nil q puts none), and human chooses the sizes of -h.
func formatStyledLines(entries, measured []Entry, names *Names, now time.Time, style *styler, q *quoter, human bool) []string {
	l := measureLayout(measured, names, human)
	l.alignQuotes = q.someQuoted(measured)
	lines := make([]string, len(entries))
	for i, entry := range entries {
		lines[i] = formatLongLine(entry, names.User(entry.UID), names.Group(entry.GID), l, now, style, q, human)
	}
	return lines
}

// measureLayout finds the width of every column needed to show entries.
func measureLayout(entries []Entry, names *Names, human bool) layout {
	var l layout
	hasDevice := false
	for _, entry := range entries {
		l.nlink = max(l.nlink, len(strconv.FormatUint(entry.Nlink, 10)))
		l.owner = max(l.owner, len([]rune(names.User(entry.UID))))
		l.group = max(l.group, len([]rune(names.Group(entry.GID))))

		if isDevice(entry.Mode) {
			hasDevice = true
			l.major = max(l.major, len(strconv.FormatUint(major(entry.Rdev), 10)))
			l.minor = max(l.minor, len(strconv.FormatUint(minor(entry.Rdev), 10)))
		} else {
			l.size = max(l.size, len(sizeText(entry, human)))
		}
	}
	// A device shows "major, minor" in the size column. That column must be
	// wide enough for it, and the major number is padded to fill the column.
	if hasDevice {
		deviceWidth := l.major + 2 + l.minor
		if l.size < deviceWidth {
			l.size = deviceWidth
		} else {
			l.major = l.size - 2 - l.minor
		}
	}
	return l
}

// formatLongLine builds the line of one entry, using the column widths in l.
func formatLongLine(entry Entry, owner, group string, l layout, now time.Time, style *styler, q *quoter, human bool) string {
	var size string
	if isDevice(entry.Mode) {
		size = padLeft(strconv.FormatUint(major(entry.Rdev), 10), l.major) + ", " +
			padLeft(strconv.FormatUint(minor(entry.Rdev), 10), l.minor)
	} else {
		size = padLeft(sizeText(entry, human), l.size)
	}

	name := style.paint(entry, q.quote(entry.Name))
	if l.alignQuotes && !q.isQuoted(entry.Name) {
		name = " " + name // the space goes before the color, like in ls
	}
	if entry.Mode&fs.ModeSymlink != 0 {
		name += " -> " + style.paintTarget(entry, q.quote(entry.LinkTarget))
	}

	var b strings.Builder
	b.WriteString(FormatMode(entry.Mode))
	b.WriteByte(' ')
	b.WriteString(padLeft(strconv.FormatUint(entry.Nlink, 10), l.nlink))
	b.WriteByte(' ')
	b.WriteString(padRight(owner, l.owner))
	b.WriteByte(' ')
	b.WriteString(padRight(group, l.group))
	b.WriteByte(' ')
	b.WriteString(size)
	b.WriteByte(' ')
	b.WriteString(FormatTime(entry.ModTime, now))
	b.WriteByte(' ')
	b.WriteString(name)
	return b.String()
}

// padLeft adds spaces before s until it is width characters long.
func padLeft(s string, width int) string {
	if n := width - len([]rune(s)); n > 0 {
		return strings.Repeat(" ", n) + s
	}
	return s
}

// padRight adds spaces after s until it is width characters long.
func padRight(s string, width int) string {
	if n := width - len([]rune(s)); n > 0 {
		return s + strings.Repeat(" ", n)
	}
	return s
}
