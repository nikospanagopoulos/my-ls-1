package ls

import (
	"io/fs"
	"os"
	"strings"
)

// defaultColors are the colors ls uses when LS_COLORS does not say otherwise.
// The keys are the codes of LS_COLORS: di directory, ln symbolic link, pi pipe,
// so socket, bd block device, cd character device, su setuid, sg setgid,
// tw sticky and other-writable directory, ow other-writable directory,
// st sticky directory, ex executable file.
var defaultColors = map[string]string{
	"di": "01;34", "ln": "01;36", "pi": "33", "so": "01;35",
	"bd": "01;33", "cd": "01;33", "su": "37;41", "sg": "30;43",
	"tw": "30;42", "ow": "34;42", "st": "37;44", "ex": "01;32",
}

// palette knows the color of each kind of file.
type palette struct {
	codes    map[string]string // type code ("di", "ln"...) -> color code ("01;34")
	exts     []extColor        // the "*.tar=01;31" entries; the last one defined comes first
	reset    string            // the code that ends a color, "0" by default
	lnTarget bool              // "ln=target": a link has the color of the file it points to
}

// extColor is the color of the names that end with suffix.
type extColor struct{ suffix, code string }

// newPalette builds the palette from the value of the LS_COLORS variable,
// which looks like "di=01;34:ln=01;36:*.tar=01;31". What it does not mention
// keeps its default color.
func newPalette(lsColors string) *palette {
	p := &palette{codes: map[string]string{}, reset: "0"}
	for key, code := range defaultColors {
		p.codes[key] = code
	}
	for _, item := range strings.Split(lsColors, ":") {
		key, code, found := strings.Cut(item, "=")
		if !found {
			continue
		}
		switch {
		case strings.HasPrefix(key, "*"):
			p.exts = append([]extColor{{key[1:], code}}, p.exts...)
		case key == "rs":
			p.reset = code
		case key == "ln" && code == "target":
			p.lnTarget = true
		default:
			p.codes[key] = code
		}
	}
	return p
}

// isColored reports whether a color code really changes the color: an empty
// code, "0" and "00" mean "no color".
func isColored(code string) bool {
	return code != "" && code != "0" && code != "00"
}

// has reports whether the type key has a color.
func (p *palette) has(key string) bool { return isColored(p.codes[key]) }

// colorsTargets reports whether the target of a link, printed after "->" in
// the long format, is colored. This only happens when LS_COLORS gives a color
// to the broken links, or asks for ln=target.
func (p *palette) colorsTargets() bool {
	return p.has("or") || p.has("mi") || p.lnTarget
}

// extCode looks for a color given to the end of name ("*.tar"). An exact match
// wins; if there is none, the case of the letters is ignored.
func (p *palette) extCode(name string) (string, bool) {
	for _, e := range p.exts {
		if strings.HasSuffix(name, e.suffix) {
			return e.code, true
		}
	}
	lower := strings.ToLower(name)
	for _, e := range p.exts {
		if strings.HasSuffix(lower, strings.ToLower(e.suffix)) {
			return e.code, true
		}
	}
	return "", false
}

// codeFor returns the color code of a file with the given name, mode and
// number of links. A symbolic link is not handled here: see codeForEntry.
func (p *palette) codeFor(name string, mode fs.FileMode, nlink uint64) string {
	switch {
	case mode&fs.ModeDir != 0:
		switch {
		case mode&fs.ModeSticky != 0 && mode&0o002 != 0 && p.has("tw"):
			return p.codes["tw"]
		case mode&0o002 != 0 && p.has("ow"):
			return p.codes["ow"]
		case mode&fs.ModeSticky != 0 && p.has("st"):
			return p.codes["st"]
		}
		return p.codes["di"]
	case mode&fs.ModeSymlink != 0:
		return p.codes["ln"]
	case mode&fs.ModeNamedPipe != 0:
		return p.codes["pi"]
	case mode&fs.ModeSocket != 0:
		return p.codes["so"]
	case mode&fs.ModeDevice != 0 && mode&fs.ModeCharDevice != 0:
		return p.codes["cd"]
	case mode&fs.ModeDevice != 0:
		return p.codes["bd"]
	}

	// A regular file.
	switch {
	case mode&fs.ModeSetuid != 0 && p.has("su"):
		return p.codes["su"]
	case mode&fs.ModeSetgid != 0 && p.has("sg"):
		return p.codes["sg"]
	case mode&0o111 != 0 && p.has("ex"):
		return p.codes["ex"]
	case nlink > 1 && p.has("mh"):
		return p.codes["mh"]
	}
	if code, ok := p.extCode(name); ok {
		return code
	}
	return p.codes["fi"]
}

// codeForEntry returns the color code of a listed entry.
func (p *palette) codeForEntry(entry Entry) string {
	if entry.Mode&fs.ModeSymlink == 0 {
		return p.codeFor(entry.Name, entry.Mode, entry.Nlink)
	}
	if !p.colorsTargets() {
		return p.codes["ln"]
	}
	// We must know if the link is broken, and where it points to.
	info, err := os.Stat(entry.Path)
	if err != nil {
		if p.has("or") {
			return p.codes["or"] // a broken link
		}
		return p.codes["ln"]
	}
	if p.lnTarget {
		return p.codeFor(entry.Name, info.Mode(), readSys(info).nlink)
	}
	return p.codes["ln"]
}

// styler writes names with their colors. A nil styler writes them plain.
type styler struct {
	pal     *palette
	started bool // has a color been written already?
}

// newStyler returns a styler for the given LS_COLORS value.
func newStyler(lsColors string) *styler {
	return &styler{pal: newPalette(lsColors)}
}

// name returns the name of entry, with the escape codes of its color.
func (s *styler) name(entry Entry) string {
	return s.paint(entry, entry.Name)
}

// paint returns text (the name of entry, maybe with quotes) with the escape
// codes of the color of entry.
func (s *styler) paint(entry Entry, text string) string {
	if s == nil {
		return text
	}
	return s.wrap(text, s.pal.codeForEntry(entry))
}

// target returns the target of a symbolic link, printed after "->" in the long format.
func (s *styler) target(entry Entry) string {
	return s.paintTarget(entry, entry.LinkTarget)
}

// paintTarget returns text (the target of the link entry, maybe with quotes)
// with the escape codes of its color.
func (s *styler) paintTarget(entry Entry, text string) string {
	if s == nil || !s.pal.colorsTargets() {
		return text
	}
	info, err := os.Stat(entry.Path)
	if err != nil {
		code := s.pal.codes["or"]
		if !isColored(code) {
			code = s.pal.codes["mi"]
		}
		return s.wrap(text, code)
	}
	return s.wrap(text, s.pal.codeFor(entry.LinkTarget, info.Mode(), readSys(info).nlink))
}

// wrap puts text between the escape code that starts a color and the one that
// resets it. The very first color of the output is preceded by a reset, like in ls.
func (s *styler) wrap(text, code string) string {
	if !isColored(code) {
		return text
	}
	prefix := ""
	if !s.started {
		s.started = true
		prefix = "\x1b[" + s.pal.reset + "m"
	}
	return prefix + "\x1b[" + code + "m" + text + "\x1b[" + s.pal.reset + "m"
}
