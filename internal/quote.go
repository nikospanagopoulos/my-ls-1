package ls

import (
	"strconv"
	"strings"
)

// On a terminal, GNU ls writes the names with the "shell-escape" quoting
// style: a name that the shell would not read back as it is gets quotes.
//
//	a b      -> 'a b'
//	it's     -> "it's"
//	[        -> '['
//	a<TAB>b  -> 'a'$'\t''b'
//
// When the output is not a terminal (a pipe, a file), ls writes the names as
// they are, so the quoting is only used when Env.Terminal is true.

// shellSpecial are the characters that always need quotes: the shell would
// give them a meaning (spaces split words, * and ? are patterns, $ starts a
// variable, and so on).
const shellSpecial = " !\"$&'()*;<=>?[\\^`|"

// quoter turns names into what ls prints on a terminal. A nil quoter leaves
// the names as they are (the output is not a terminal).
type quoter struct {
	utf8 bool // is the locale UTF-8? Then "é" is printable; in the C locale it is two unknown bytes.
}

// IsUTF8Locale reports whether the locale uses UTF-8. The values are the
// variables LC_ALL, LC_CTYPE and LANG: like the C library, the first one that
// is set decides.
func IsUTF8Locale(values ...string) bool {
	for _, value := range values {
		if value == "" {
			continue
		}
		value = strings.ToLower(value)
		return strings.Contains(value, "utf-8") || strings.Contains(value, "utf8")
	}
	return false
}

// quote returns name the way ls writes it on a terminal.
func (q *quoter) quote(name string) string {
	if q == nil || !q.needsQuotes(name) {
		return name
	}
	if q.doubleQuotesFit(name) {
		return `"` + name + `"`
	}
	return q.singleQuote(name)
}

// isQuoted reports whether quote changes name. In a list where some names
// are quoted, ls puts a space before the other ones, so that the letters of
// all the names line up.
func (q *quoter) isQuoted(name string) bool {
	return q.quote(name) != name
}

// someQuoted reports whether at least one of the names of entries is quoted.
func (q *quoter) someQuoted(entries []Entry) bool {
	if q == nil {
		return false
	}
	for _, entry := range entries {
		if q.isQuoted(entry.Name) {
			return true
		}
	}
	return false
}

// needsQuotes reports whether name must be written with quotes.
func (q *quoter) needsQuotes(name string) bool {
	if name == "{" || name == "}" {
		return true // alone, a brace has a meaning for the shell
	}
	if name[0] == '#' || name[0] == '~' {
		return true // a comment, or the home directory, but only at the start
	}
	for rest := name; rest != ""; {
		r, size, valid := nextRune(rest)
		if !q.printable(r, valid) || (r < 0x80 && strings.ContainsRune(shellSpecial, r)) {
			return true
		}
		rest = rest[size:]
	}
	return false
}

// doubleQuotesFit reports whether name can be written as "name": ls does so
// for a name with a single quote in it, when every other character means
// nothing special inside double quotes (no $, `, \, ! ...).
func (q *quoter) doubleQuotesFit(name string) bool {
	if !strings.Contains(name, "'") {
		return false
	}
	for i := 0; i < len(name); {
		r, size, valid := nextRune(name[i:])
		switch {
		case !q.printable(r, valid):
			return false
		case r == ' ' || r == '\'':
			// fine inside double quotes
		case r == '#' || r == '~':
			if i != 0 {
				return false // GNU ls only accepts them as the first character
			}
		case r == '{' || r == '}' || strings.ContainsRune(shellSpecial, r):
			return false
		}
		i += size
	}
	return true
}

// singleQuote writes name between single quotes. Two things cannot be
// written inside them. A single quote is written as: end the quotes, a
// backslash and a quote, start the quotes again. A character that cannot be
// printed ends the quotes too, and goes into a $'...' part with its escaped
// bytes, like $'\t' or $'\303'; the quotes start again after it.
func (q *quoter) singleQuote(name string) string {
	var b strings.Builder
	b.WriteByte('\'')
	inEscape := false // are we inside a $'...' part?
	for rest := name; rest != ""; {
		r, size, valid := nextRune(rest)
		switch {
		case !q.printable(r, valid):
			if !inEscape {
				b.WriteString("'$'")
				inEscape = true
			}
			for i := 0; i < size; i++ {
				b.WriteString(escapeByte(rest[i]))
			}
		case r == '\'':
			b.WriteString(`'\''`)
			inEscape = false
		default:
			if inEscape {
				b.WriteString("''")
				inEscape = false
			}
			b.WriteString(rest[:size])
		}
		rest = rest[size:]
	}
	b.WriteByte('\'')
	// A quirk of GNU ls: when the name has a single quote that is not its
	// first character, and the name ends with an escaped character, ls
	// writes two more quotes at the start ('''it'\''s'$'\001'). The
	// shell reads the same name, so this changes nothing but the looks.
	if inEscape && name[0] != '\'' && strings.Contains(name, "'") {
		return "''" + b.String()
	}
	return b.String()
}

// printable reports whether ls can write the character r as it is.
// valid is false for a byte that is not part of a correct UTF-8 character.
func (q *quoter) printable(r rune, valid bool) bool {
	if !valid {
		return false
	}
	if r < 0x80 {
		return r >= 0x20 && r < 0x7f
	}
	return q.utf8 && strconv.IsPrint(r)
}

// nextRune returns the first character of s and its length in bytes.
// valid is false when s starts with a byte that is not correct UTF-8; the
// length is then 1, so that this byte is escaped on its own.
func nextRune(s string) (r rune, size int, valid bool) {
	for _, r = range s {
		break
	}
	if r == '�' && !strings.HasPrefix(s, "�") {
		return r, 1, false
	}
	return r, len(string(r)), true
}

// escapeByte returns the escape of one byte inside $'...': the C names of
// the usual control characters (\t, \n...), and three octal digits for
// the others.
func escapeByte(c byte) string {
	switch c {
	case '\a':
		return `\a`
	case '\b':
		return `\b`
	case '\f':
		return `\f`
	case '\n':
		return `\n`
	case '\r':
		return `\r`
	case '\t':
		return `\t`
	case '\v':
		return `\v`
	}
	octal := strconv.FormatUint(uint64(c), 8)
	return `\` + strings.Repeat("0", 3-len(octal)) + octal
}
