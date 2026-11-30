package main

import (
	"fmt"
	"os"
	"time"

	ls "my-ls-1/internal"
)

// main only connects the ls package to the operating system: it builds the
// Env, calls Run, writes the two texts and exits with the status.
// This is the only place that prints and the only place that calls os.Exit.
func main() {
	env := ls.Env{Now: time.Now()}
	out, errOut, status := ls.Run(os.Args[1:], env)

	// Like the real ls, the errors about the paths of the command line are
	// seen before the listing, so the error text is written first.
	fmt.Fprint(os.Stderr, errOut)
	fmt.Fprint(os.Stdout, out)
	os.Exit(status)
}
