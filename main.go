package main

import (
	"fmt"
	"os"

	ls "my-ls-1/internal"
)

// This is a temporary version of main. For each path it prints the names
// found by ReadEntries, one per line (no sorting yet, no headers).
// It will be replaced by the real wiring (ls.Run) in card LS-14.
func main() {
	opts, paths, err := ls.ParseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "ls:", err)
		os.Exit(2)
	}
	if len(paths) == 0 {
		paths = []string{"."}
	}

	for _, path := range paths {
		entries, err := ls.ReadEntries(path, opts)
		if err != nil {
			fmt.Fprintln(os.Stderr, "ls:", err)
			continue
		}
		ls.SortEntries(entries, opts)
		for _, entry := range entries {
			fmt.Println(entry.Name)
		}
	}
}
