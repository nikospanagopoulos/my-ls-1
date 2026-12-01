package ls

import (
	"os"
	"testing"
)

func TestIsTerminal(t *testing.T) {
	dir := t.TempDir()
	file, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if IsTerminal(file) {
		t.Error("a directory is not a terminal")
	}
	null, err := os.Stat("/dev/null")
	if err != nil {
		t.Skip("no /dev/null")
	}
	if IsTerminal(null) {
		t.Error("/dev/null is not a terminal")
	}
}

func TestTerminalWidthOfAFile(t *testing.T) {
	file, err := os.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if got := TerminalWidth(file.Fd()); got != 0 {
		t.Errorf("a directory is not a terminal, width = %d, want 0", got)
	}
	if got := TerminalWidth(^uintptr(0)); got != 0 {
		t.Errorf("an invalid descriptor must give 0, got %d", got)
	}
}
