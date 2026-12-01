package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	ls "my-ls-1/internal"
)

// main only connects the ls package to the operating system: it builds the
// Env, calls Run, writes the two texts and exits with the status.
// This is the only place that prints and the only place that calls os.Exit.
func main() {
	env := ls.Env{
		Now:      time.Now(),
		LSColors: os.Getenv("LS_COLORS"),
		UTF8:     ls.IsUTF8Locale(os.Getenv("LC_ALL"), os.Getenv("LC_CTYPE"), os.Getenv("LANG")),
	}
	if info, err := os.Stdout.Stat(); err == nil {
		env.Terminal = ls.IsTerminal(info)
	}
	// The width of the screen. Like ls, on a terminal we ask the terminal
	// itself; COLUMNS is used when the output is not a terminal (a pipe,
	// a file). 0 means "unknown" and 80 is used then.
	if env.Terminal {
		env.Width = ls.TerminalWidth(os.Stdout.Fd())
	}
	if env.Width == 0 {
		if width, err := strconv.Atoi(os.Getenv("COLUMNS")); err == nil && width > 0 {
			env.Width = width
		}
	}

	out, errOut, status := ls.Run(os.Args[1:], env)

	// Like the real ls, the errors about the paths of the command line are
	// seen before the listing, so the error text is written first.
	fmt.Fprint(os.Stderr, errOut)
	fmt.Fprint(os.Stdout, out)
	os.Exit(status)
}
