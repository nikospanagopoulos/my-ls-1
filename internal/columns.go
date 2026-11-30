package ls

import "strings"

const (
	minColumnWidth = 3 // a column needs at least 1 character and 2 spaces
	columnGap      = 2 // the spaces between two columns
	tabSize        = 8 // the real ls pads with tabs when it can
)

// formatColumns arranges names in columns, the way ls does on a terminal:
// the names go down the first column, then down the next one, and so on,
// with as many columns as fit in lineLength characters.
//
// widths[i] is the number of characters of name i on the screen, and text(i)
// returns the text to print for it (which may be longer, because of colors).
// text is called in the order of printing.
func formatColumns(widths []int, text func(i int) string, lineLength int) string {
	n := len(widths)
	if n == 0 {
		return ""
	}
	cols, colWidths := chooseColumns(widths, lineLength)
	rows := (n + cols - 1) / cols

	var b strings.Builder
	for row := 0; row < rows; row++ {
		pos := 0
		for col := 0; ; col++ {
			i := row + col*rows
			b.WriteString(text(i))
			next := i + rows
			if next >= n {
				break // the last name of the row: nothing to pad
			}
			indent(&b, pos+widths[i], pos+colWidths[col])
			pos += colWidths[col]
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// chooseColumns finds the biggest number of columns that fits on a line, and
// the width of each of them (the separator included). It follows the method
// of GNU ls, so that the result is the same: every possible number of
// columns is tried, and dropped as soon as a line would be too long.
func chooseColumns(widths []int, lineLength int) (int, []int) {
	n := len(widths)
	maxCols := min(max(1, lineLength/minColumnWidth), n)

	type candidate struct {
		valid   bool
		lineLen int
		widths  []int
	}
	candidates := make([]candidate, maxCols)
	for i := range candidates {
		candidates[i] = candidate{valid: true, lineLen: (i + 1) * minColumnWidth, widths: make([]int, i+1)}
		for j := range candidates[i].widths {
			candidates[i].widths[j] = minColumnWidth
		}
	}

	for fileNo, width := range widths {
		for i := range candidates {
			c := &candidates[i]
			if !c.valid {
				continue
			}
			col := fileNo / ((n + i) / (i + 1)) // the column of this name when there are i+1 columns
			length := width
			if col != i {
				length += columnGap // the last column has no separator
			}
			if c.widths[col] < length {
				c.lineLen += length - c.widths[col]
				c.widths[col] = length
				c.valid = c.lineLen < lineLength
			}
		}
	}

	cols := maxCols
	for cols > 1 && !candidates[cols-1].valid {
		cols--
	}
	return cols, candidates[cols-1].widths
}

// indent writes the padding that moves the cursor from the position from to
// the position to, using tabs where possible, like ls.
func indent(b *strings.Builder, from, to int) {
	for from < to {
		if to/tabSize > (from+1)/tabSize {
			b.WriteByte('\t')
			from += tabSize - from%tabSize
		} else {
			b.WriteByte(' ')
			from++
		}
	}
}
