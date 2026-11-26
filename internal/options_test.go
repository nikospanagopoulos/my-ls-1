package ls

import (
	"errors"
	"strings"
	"testing"
)

// TestParseArgs checks the flags and the paths for valid arguments.
func TestParseArgs(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		want  Options
		paths string // the expected paths joined with "|", to compare easily
	}{
		{"no arguments", nil, Options{}, ""},
		{"group of flags", []string{"-lRr", "dir"}, Options{Long: true, Recursive: true, Reverse: true}, "dir"},
		{"separate flags", []string{"-l", "-R", "-r"}, Options{Long: true, Recursive: true, Reverse: true}, ""},
		{"flags after paths", []string{"-l", "dir", "-a", "file"}, Options{Long: true, All: true}, "dir|file"},
		{"double dash ends the flags", []string{"--", "-l"}, Options{}, "-l"},
		{"single dash is a path", []string{"-"}, Options{}, "-"},
		{"repeated flag", []string{"-tt"}, Options{ByTime: true}, ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, paths, err := ParseArgs(tc.args)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("flags: got %+v, want %+v", got, tc.want)
			}
			if joined := strings.Join(paths, "|"); joined != tc.paths {
				t.Errorf("paths: got %q, want %q", joined, tc.paths)
			}
		})
	}
}

// TestParseArgsInvalidOption checks that an unknown flag is reported.
func TestParseArgsInvalidOption(t *testing.T) {
	for _, arg := range []string{"-z", "-lz", "-l-"} {
		_, _, err := ParseArgs([]string{arg})
		if !errors.Is(err, ErrInvalidOption) {
			t.Errorf("%q: got error %v, want ErrInvalidOption", arg, err)
		}
	}

	_, _, err := ParseArgs([]string{"-z"})
	if err == nil || err.Error() != "invalid option -- 'z'" {
		t.Errorf("wrong message: %v", err)
	}
}
