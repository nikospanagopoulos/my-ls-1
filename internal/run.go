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
	Now time.Time // the current time, used by the six-month rule of -l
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
	r.run(paths)
	return r.out.String(), r.errOut.String(), r.status
}

// runner keeps everything that one run of the program needs and produces.
type runner struct {
	opts         Options
	env          Env
	names        *Names // user and group names, remembered during the run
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

	// The "dir:" headers are needed when there is more than one path.
	header := len(paths) > 1
	for _, dir := range dirs {
		r.listDir(dir.Path, header)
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

// listDir writes the block of one directory, with its header if asked.
func (r *runner) listDir(path string, header bool) {
	entries, err := ReadEntries(path, r.opts)
	if err != nil {
		r.reportDirError(path, err)
		return
	}
	SortEntries(entries, r.opts)

	if header {
		if r.blockPrinted {
			r.out.WriteString("\n") // a blank line between two blocks
		}
		r.blockPrinted = true
		r.out.WriteString(path + ":\n")
	}
	r.out.WriteString(r.render(entries, entries, true))
}

// reportDirError turns the error of ReadEntries into the message of ls.
func (r *runner) reportDirError(path string, err error) {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) && pathErr.Op == "lstat" {
		// The directory was read, but one entry inside it could not be examined.
		r.fail(statusMinor, "cannot access '"+pathErr.Path+"': "+reason(err))
		return
	}
	r.fail(statusSerious, "cannot open directory '"+path+"': "+reason(err))
}

// render returns the text of a list of entries: one name per line, or the
// long format with -l (the columns are measured on measured). withTotal adds
// the "total" line of a directory listing.
func (r *runner) render(entries, measured []Entry, withTotal bool) string {
	var b strings.Builder
	if r.opts.Long {
		if withTotal {
			b.WriteString(TotalLine(entries))
			b.WriteByte('\n')
		}
		for _, line := range formatLongLines(entries, measured, r.names, r.env.Now) {
			b.WriteString(line)
			b.WriteByte('\n')
		}
		return b.String()
	}
	for _, entry := range entries {
		b.WriteString(entry.Name)
		b.WriteByte('\n')
	}
	return b.String()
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
