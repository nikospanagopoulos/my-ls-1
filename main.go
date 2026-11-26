package main

import (
	"fmt"
	"os"

	ls "my-ls-1/internal"
)

// This is a temporary version of main: it only shows what ParseArgs
// understood. It will be replaced by the real wiring (ls.Run) in card LS-14.
func main() {
	opts, paths, err := ls.ParseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "ls:", err)
		os.Exit(2)
	}
	fmt.Printf("flags: %+v\n", opts)
	fmt.Printf("paths: %q\n", paths)
}
