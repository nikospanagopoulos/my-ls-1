package ls

import (
	"errors"
	"io/fs"
	"strings"
	"time"
)

// Env holds what the program needs to know about the outside world.
// It is passed in, so that tests can control it.
type Env struct {
	Now      time.Time // the current time, used by the six-month rule of -l
	Terminal bool      // is the standard output a terminal? (columns and colors depend on it)
	Width    int       // the width of the screen; 0 means "unknown", and 80 is used
	LSColors string    // the value of the LS_COLORS environment variable
	UTF8     bool      // does the locale use UTF-8? (which characters can be printed as they are)
}

// The exit statuses of ls.
const (
	statusMinor   = 1 // a problem inside a directory
	statusSerious = 2 // a problem with a command-line argument, or a bad option
)

// Run is the whole program, but it does not print anything: it returns the
// text for the standard output, the text for the standard error and the exit
// status. Only main writes the texts and exits.
//
// args are the command-line arguments without the program name.
func Run(args []string, env Env) (out string, errOut string, status int) {
	opts, paths, err := ParseArgs(args)
	if err != nil {
		return "", "ls: " + err.Error() + "\nTry 'ls --help' for more information.\n", statusSerious
	}

	r := &runner{opts: opts, env: env, names: NewNames()}
	if opts.Color == ColorAlways || (opts.Color == ColorAuto && env.Terminal) {
		r.style = newStyler(env.LSColors)
	}
	// Like ls, the names get quotes when they are written to a terminal.
	if env.Terminal {
		r.quote = &quoter{utf8: env.UTF8}
	}
	r.run(paths)
	return r.out.String(), r.errOut.String(), r.status
}

// runner keeps everything that one run of the program needs and produces.
type runner struct {
	opts         Options
	env          Env
	names        *Names  // user and group names, remembered during the run
	style        *styler // writes the colors; nil when the output is not colored
	quote        *quoter // puts quotes around the names; nil when the output is not a terminal
	out          strings.Builder
	errOut       strings.Builder
	status       int
	blockPrinted bool // has a block with a "dir:" header been printed already?
}

// run lists all the paths given on the command line.
func (r *runner) run(paths []string) {
	if len(paths) == 0 {
		paths = []string{"."}
	}

	// Sort the paths into files (listed first) and directories.
	var files, dirs []Entry
	for _, path := range paths {
		entry, err := r.statOperand(path)
		if err != nil {
			r.fail(statusSerious, "cannot access '"+path+"': "+reason(err))
			continue // a missing path does not stop the others
		}
		if entry.Mode.IsDir() {
			dirs = append(dirs, entry)
		} else {
			files = append(files, entry)
		}
	}
	SortEntries(files, r.opts)
	SortEntries(dirs, r.opts)

	if len(files) > 0 {
		// The real ls measures the columns of the files together with the
		// directories typed on the command line, so we do the same.
		measured := append(append([]Entry{}, files...), dirs...)
		r.out.WriteString(r.render(files, measured, false))
		if len(dirs) > 0 {
			r.out.WriteString("\n") // a blank line between the files and the directories
		}
	}

	// The "dir:" headers are needed when there is more than one path, and
	// always with -R, because the blocks of the sub-directories need them.
	header := len(paths) > 1 || r.opts.Recursive
	for _, dir := range dirs {
		r.listDir(dir.Path, header, true)
	}
}

// statOperand looks at one path given on the command line.
func (r *runner) statOperand(path string) (Entry, error) {
	// Without -l, a link to a directory is followed: "ls link" lists the
	// directory. With -l, "ls -l link" describes the link itself. A final "/"
	// (link/) makes the system follow the link in both cases.
	if !r.opts.Long {
		entry, err := NewEntryFromPath(path, true)
		if err == nil && entry.Mode.IsDir() {
			return entry, nil
		}
	}
	return NewEntryFromPath(path, false)
}

// listDir writes the block of one directory, with its header if asked, and
// with -R the blocks of all its sub-directories after it.
// commandLine is true for a directory typed by the user, false for one found
// by -R: a problem with the first one is more serious.
func (r *runner) listDir(path string, header, commandLine bool) {
	entries, err := ReadEntries(path, r.opts, r.needsDetails())
	if err != nil {
		r.reportDirError(path, err, commandLine)
		return
	}
	SortEntries(entries, r.opts)

	if header {
		if r.blockPrinted {
			r.out.WriteString("\n") // a blank line between two blocks
		}
		r.blockPrinted = true
		r.out.WriteString(r.quote.quote(path) + ":\n")
	}
	r.out.WriteString(r.render(entries, entries, true))

	if !r.opts.Recursive {
		return
	}
	// Enter the sub-directories in the order of the listing. IsDir is false
	// for a symbolic link, so links are never followed (no endless loops).
	// "." and ".." are in the list with -a, but they are never entered.
	for _, entry := range entries {
		if entry.Mode.IsDir() && entry.Name != "." && entry.Name != ".." {
			r.listDir(subPath(path, entry.Name), true, false)
		}
	}
}

// subPath returns the path of a sub-directory found by -R. Like the real ls,
// it removes the slashes at the end of the parent before adding its own:
// "a//" and "sub" give "a/sub", and "." and "sub" give "./sub".
func subPath(dir, name string) string {
	return strings.TrimRight(dir, "/") + "/" + name
}

// reportDirError turns the error of ReadEntries into the message of ls.
func (r *runner) reportDirError(path string, err error, commandLine bool) {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) && pathErr.Op == "lstat" {
		// The directory was read, but one entry inside it could not be examined.
		r.fail(statusMinor, "cannot access '"+pathErr.Path+"': "+reason(err))
		return
	}
	status := statusMinor
	if commandLine {
		status = statusSerious
	}
	r.fail(status, "cannot open directory '"+path+"': "+reason(err))
}

// needsDetails reports whether the entries must be examined one by one
// (one system call each). It is needed to print or sort by anything but the
// name, and to choose a color (the color depends on the permissions).
func (r *runner) needsDetails() bool {
	return r.opts.Long || r.opts.ByTime || r.style != nil
}

// render returns the text of a list of entries: one name per line, or the
// long format with -l (the columns are measured on measured). withTotal adds
// the "total" line of a directory listing.
func (r *runner) render(entries, measured []Entry, withTotal bool) string {
	if r.opts.Long {
		var b strings.Builder
		if withTotal {
			b.WriteString(totalLine(entries, r.opts.Human))
			b.WriteByte('\n')
		}
		for _, line := range formatStyledLines(entries, measured, r.names, r.env.Now, r.style, r.quote, r.opts.Human) {
			b.WriteString(line)
			b.WriteByte('\n')
		}
		return b.String()
	}

	// Without -l, ls writes the names in columns when it writes to a
	// terminal, unless -1 asks for one name per line (-C asks for columns anywhere).
	if r.opts.Columns || (r.env.Terminal && !r.opts.OnePerLine) {
		// In columns, when some names have quotes, the other ones get a
		// space before them, and this space counts in their width.
		align := r.quote.someQuoted(measured)
		quoted := make([]string, len(entries))
		widths := make([]int, len(entries))
		for i, entry := range entries {
			quoted[i] = r.quote.quote(entry.Name)
			widths[i] = displayWidth(quoted[i])
			if align && quoted[i] == entry.Name {
				widths[i]++
			}
		}
		width := r.env.Width
		if width <= 0 {
			width = 80
		}
		// The text is made when it is printed: the first color of the
		// output must be the first one on the screen.
		text := func(i int) string {
			if align && quoted[i] == entries[i].Name {
				return " " + r.style.paint(entries[i], quoted[i])
			}
			return r.style.paint(entries[i], quoted[i])
		}
		return formatColumns(widths, text, width)
	}

	// One name per line: quotes, but no space for the alignment, like ls.
	var b strings.Builder
	for _, entry := range entries {
		b.WriteString(r.style.paint(entry, r.quote.quote(entry.Name)))
		b.WriteByte('\n')
	}
	return b.String()
}

// displayWidth returns the number of characters of a name on the screen.
// Like ls in a UTF-8 locale, every character counts as one column.
func displayWidth(name string) int {
	return len([]rune(name))
}

// fail records an error message for the standard error and raises the status.
// With several problems, the status is the highest one.
func (r *runner) fail(status int, message string) {
	r.errOut.WriteString("ls: " + message + "\n")
	r.status = max(r.status, status)
}

// reason returns the text of the cause of an error, with a capital first
// letter, the way ls writes it: Go says "no such file or directory" and
// ls says "No such file or directory".
func reason(err error) string {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		err = pathErr.Err
	}
	text := err.Error()
	if text == "" {
		return text
	}
	return strings.ToUpper(text[:1]) + text[1:]
}
