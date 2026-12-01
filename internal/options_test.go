package ls

import (
	"errors"
	"reflect"
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantOpts  Options
		wantPaths []string
	}{
		{"nothing", nil, Options{}, nil},
		{"one flag", []string{"-l"}, Options{Long: true}, nil},
		{"grouped flags", []string{"-lRa"}, Options{Long: true, Recursive: true, All: true}, nil},
		{"separate flags", []string{"-l", "-t", "-r"}, Options{Long: true, ByTime: true, Reverse: true}, nil},
		{"paths", []string{"a", "b"}, Options{}, []string{"a", "b"}},
		{"flags and paths mixed", []string{"a", "-l", "b"}, Options{Long: true}, []string{"a", "b"}},
		{"double dash ends the flags", []string{"--", "-l"}, Options{}, []string{"-l"}},
		{"lone dash is a path", []string{"-"}, Options{}, []string{"-"}},
		{"-1", []string{"-1"}, Options{OnePerLine: true}, nil},
		{"-C", []string{"-C"}, Options{Columns: true}, nil},
		{"-h", []string{"-h"}, Options{Human: true}, nil},
		{"-lh", []string{"-lh"}, Options{Long: true, Human: true}, nil},
		{"-A", []string{"-A"}, Options{AlmostAll: true}, nil},
		{"last of -a -A wins (A)", []string{"-aA"}, Options{AlmostAll: true}, nil},
		{"last of -A -a wins (a)", []string{"-Aa"}, Options{All: true}, nil},
		{"last of -l -1 wins (1)", []string{"-l1"}, Options{OnePerLine: true}, nil},
		{"last of -1 -l wins (l)", []string{"-1l"}, Options{Long: true}, nil},
		{"-C after -l", []string{"-lC"}, Options{Columns: true}, nil},
		{"--color", []string{"--color"}, Options{Color: ColorAlways}, nil},
		{"--color=always", []string{"--color=always"}, Options{Color: ColorAlways}, nil},
		{"--color=never", []string{"--color=never"}, Options{Color: ColorNever}, nil},
		{"--color=auto", []string{"--color=auto"}, Options{Color: ColorAuto}, nil},
		{"--color=tty", []string{"--color=tty"}, Options{Color: ColorAuto}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, paths, err := ParseArgs(tt.args)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if opts != tt.wantOpts {
				t.Errorf("options = %+v, want %+v", opts, tt.wantOpts)
			}
			if !reflect.DeepEqual(paths, tt.wantPaths) {
				t.Errorf("paths = %q, want %q", paths, tt.wantPaths)
			}
		})
	}
}

func TestParseArgsErrors(t *testing.T) {
	tests := []struct {
		args []string
		want error
	}{
		{[]string{"-z"}, ErrInvalidOption},
		{[]string{"-lz"}, ErrInvalidOption},
		{[]string{"--foo"}, ErrUnrecognizedOption},
		{[]string{"--color=bad"}, ErrInvalidArgument},
	}
	for _, tt := range tests {
		if _, _, err := ParseArgs(tt.args); !errors.Is(err, tt.want) {
			t.Errorf("ParseArgs(%q) error = %v, want %v", tt.args, err, tt.want)
		}
	}
}

func TestShowHiddenAndDots(t *testing.T) {
	if (Options{}).ShowHidden() || (Options{}).ShowDots() {
		t.Error("default options must hide everything")
	}
	if !(Options{All: true}).ShowHidden() || !(Options{All: true}).ShowDots() {
		t.Error("-a shows hidden files and the dots")
	}
	if !(Options{AlmostAll: true}).ShowHidden() || (Options{AlmostAll: true}).ShowDots() {
		t.Error("-A shows hidden files but not the dots")
	}
}
