package ls

import (
	"errors"
	"fmt"
	"strings"
)

// Errors returned by ParseArgs. They are wrapped, so use errors.Is to test them.
var (
	// ErrInvalidOption is returned for a short flag the program does not know, e.g. "-z".
	ErrInvalidOption = errors.New("invalid option")
	// ErrUnrecognizedOption is returned for a long option the program does not know, e.g. "--foo".
	ErrUnrecognizedOption = errors.New("unrecognized option")
	// ErrInvalidArgument is returned for a bad value of an option, e.g. "--color=x".
	ErrInvalidArgument = errors.New("invalid argument")
)

// ColorMode says when the names are colored (the --color option).
type ColorMode int

const (
	ColorAuto   ColorMode = iota // only when the output is a terminal (the default)
	ColorAlways                  // --color, --color=always
	ColorNever                   // --color=never
)

// Options records which flags the user asked for.
// A field is true when the matching flag was present.
type Options struct {
	Long       bool      // -l: long listing format
	Recursive  bool      // -R: list sub-directories recursively
	All        bool      // -a: do not hide entries that start with "." (and show "." and "..")
	AlmostAll  bool      // -A: like -a, but without "." and ".."
	Reverse    bool      // -r: reverse the order
	ByTime     bool      // -t: sort by modification time, newest first
	OnePerLine bool      // -1: one name per line
	Columns    bool      // -C: names in columns, even if the output is not a terminal
	Human      bool      // -h: sizes like 1.5K, 12M (with -l)
	Color      ColorMode // --color[=WHEN]
}

// ShowHidden reports whether the names that start with "." must be listed.
func (o Options) ShowHidden() bool { return o.All || o.AlmostAll }

// ShowDots reports whether the entries "." and ".." must be listed.
func (o Options) ShowDots() bool { return o.All }

// ParseArgs splits the command-line arguments into the options and the paths.
//
// -l, -1 and -C choose the output format, and -a and -A choose what is
// hidden: when two of them are given, the last one wins, like in ls.
func ParseArgs(args []string) (Options, []string, error) {
	var opts Options
	var paths []string
	flagsEnded := false

	for _, arg := range args {
		if flagsEnded {
			paths = append(paths, arg)
			continue
		}
		if arg == "--" {
			flagsEnded = true
			continue
		}
		if len(arg) < 2 || arg[0] != '-' {
			paths = append(paths, arg)
			continue
		}
		if strings.HasPrefix(arg, "--") {
			if err := parseLongOption(arg, &opts); err != nil {
				return Options{}, nil, err
			}
			continue
		}
		for _, letter := range arg[1:] {
			switch letter {
			case 'l':
				opts.Long, opts.OnePerLine, opts.Columns = true, false, false
			case '1':
				opts.Long, opts.OnePerLine, opts.Columns = false, true, false
			case 'C':
				opts.Long, opts.OnePerLine, opts.Columns = false, false, true
			case 'a':
				opts.All, opts.AlmostAll = true, false
			case 'A':
				opts.All, opts.AlmostAll = false, true
			case 'h':
				opts.Human = true
			case 'R':
				opts.Recursive = true
			case 'r':
				opts.Reverse = true
			case 't':
				opts.ByTime = true
			default:
				return Options{}, nil, fmt.Errorf("%w -- '%c'", ErrInvalidOption, letter)
			}
		}
	}
	return opts, paths, nil
}

// parseLongOption handles an argument that starts with "--".
func parseLongOption(arg string, opts *Options) error {
	name, value, hasValue := strings.Cut(arg[2:], "=")
	if name != "color" {
		return fmt.Errorf("%w '%s'", ErrUnrecognizedOption, arg)
	}
	if !hasValue {
		opts.Color = ColorAlways // "--color" alone means "--color=always"
		return nil
	}
	switch value {
	case "always", "yes", "force":
		opts.Color = ColorAlways
	case "never", "no", "none":
		opts.Color = ColorNever
	case "auto", "tty", "if-tty":
		opts.Color = ColorAuto
	default:
		return fmt.Errorf("%w '%s' for '--color'\nValid arguments are:\n"+
			"  - 'always', 'yes', 'force'\n  - 'never', 'no', 'none'\n  - 'auto', 'tty', 'if-tty'",
			ErrInvalidArgument, value)
	}
	return nil
}
