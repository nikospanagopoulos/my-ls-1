package ls

import (
	"errors"
	"fmt"
)

// ErrInvalidOption is returned (wrapped) when an argument contains a flag
// that the program does not know, for example "-z".
var ErrInvalidOption = errors.New("invalid option")

// Options records which flags the user asked for.
// A field is true when the matching flag was present.
type Options struct {
	Long      bool // -l: long listing format
	Recursive bool // -R: list sub-directories recursively
	All       bool // -a: do not hide entries that start with "."
	Reverse   bool // -r: reverse the order
	ByTime    bool // -t: sort by modification time, newest first
}

// ParseArgs splits the command-line arguments (without the program name,
// that is os.Args[1:]) into the flags and the paths.
//
// The rules are the same as in ls:
//   - "-lRr" is a group of flags, it means -l -R -r.
//   - Flags may appear before, between or after the paths.
//   - "--" ends the flags: everything after it is a path.
//   - A single "-" is a path, not a flag.
//   - An unknown flag returns an error that wraps ErrInvalidOption.
func ParseArgs(args []string) (Options, []string, error) {
	var opts Options
	var paths []string
	flagsEnded := false // becomes true after "--"

	for _, arg := range args {
		// After "--" everything is a path, even if it starts with "-".
		if flagsEnded {
			paths = append(paths, arg)
			continue
		}

		// "--" is not a path: it only marks the end of the flags.
		if arg == "--" {
			flagsEnded = true
			continue
		}

		// Not a group of flags: a normal name, an empty string, or a single "-".
		if len(arg) < 2 || arg[0] != '-' {
			paths = append(paths, arg)
			continue
		}

		// A group of flags such as "-lRr": read each letter after the "-".
		for _, letter := range arg[1:] {
			switch letter {
			case 'l':
				opts.Long = true
			case 'R':
				opts.Recursive = true
			case 'a':
				opts.All = true
			case 'r':
				opts.Reverse = true
			case 't':
				opts.ByTime = true
			default:
				// Unknown letter: stop and report which one it was.
				return Options{}, nil, fmt.Errorf("%w -- '%c'", ErrInvalidOption, letter)
			}
		}
	}

	return opts, paths, nil
}
