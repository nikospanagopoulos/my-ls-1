package ls

// SortEntries sorts entries in place, the way ls does.
//
// The default order is by name, comparing bytes (like the C locale), so
// "Zebra" comes before "apple". With opts.ByTime the newest file comes first
// and files with the same time are ordered by name. With opts.Reverse the
// whole final order is reversed, ties included.
//
// The sort package is not allowed in this project, so we use our own merge sort.
func SortEntries(entries []Entry, opts Options) {
	less := lessByName
	if opts.ByTime {
		less = lessByTime
	}
	mergeSort(entries, less)
	if opts.Reverse {
		reverse(entries)
	}
}

// lessByName reports whether a must be listed before b when sorting by name.
// Go compares strings byte by byte, which is exactly the order we want.
func lessByName(a, b Entry) bool {
	return a.Name < b.Name
}

// lessByTime reports whether a must be listed before b when sorting by time:
// the newest first, and by name when the times are equal.
func lessByTime(a, b Entry) bool {
	if !a.ModTime.Equal(b.ModTime) {
		return a.ModTime.After(b.ModTime)
	}
	return lessByName(a, b)
}

// mergeSort sorts entries in place using less. It allocates one buffer once.
func mergeSort(entries []Entry, less func(a, b Entry) bool) {
	if len(entries) < 2 {
		return
	}
	buf := make([]Entry, len(entries))
	sortRange(entries, buf, less)
}

// sortRange sorts s: it sorts both halves, then merges them using buf,
// which must be at least as long as s.
func sortRange(s, buf []Entry, less func(a, b Entry) bool) {
	if len(s) < 2 {
		return
	}
	mid := len(s) / 2
	sortRange(s[:mid], buf[:mid], less)
	sortRange(s[mid:], buf[mid:], less)

	i, j, k := 0, mid, 0
	for i < mid && j < len(s) {
		// Take from the right half only when it is strictly smaller:
		// this keeps equal elements in their original order (stable).
		if less(s[j], s[i]) {
			buf[k] = s[j]
			j++
		} else {
			buf[k] = s[i]
			i++
		}
		k++
	}
	for i < mid {
		buf[k] = s[i]
		i++
		k++
	}
	for j < len(s) {
		buf[k] = s[j]
		j++
		k++
	}
	copy(s, buf[:len(s)])
}

// reverse reverses entries in place.
func reverse(entries []Entry) {
	for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
		entries[i], entries[j] = entries[j], entries[i]
	}
}
