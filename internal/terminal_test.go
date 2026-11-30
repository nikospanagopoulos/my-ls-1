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
