package ls

import (
	"testing"
	"time"
)

// names returns the names of entries, in order.
func names(entries []Entry) []string {
	var result []string
	for _, entry := range entries {
		result = append(result, entry.Name)
	}
	return result
}

// sameNames fails the test unless entries has exactly the wanted names, in this order.
func sameNames(t *testing.T, entries []Entry, want ...string) {
	t.Helper()
	got := names(entries)
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

// timed builds an entry with a name and a modification time (seconds after a fixed start).
func timed(name string, seconds int) Entry {
	return Entry{Name: name, ModTime: time.Unix(1700000000+int64(seconds), 0)}
}

func TestSortEntriesByName(t *testing.T) {
	entries := []Entry{{Name: "banana"}, {Name: "apple"}, {Name: "Zebra"}, {Name: "Apple"}, {Name: ".hidden"}, {Name: "_x"}}
	SortEntries(entries, Options{})
	// byte order: "." < uppercase < "_" < lowercase
	sameNames(t, entries, ".hidden", "Apple", "Zebra", "_x", "apple", "banana")
}

func TestSortEntriesReverse(t *testing.T) {
	entries := []Entry{{Name: "b"}, {Name: "c"}, {Name: "a"}}
	SortEntries(entries, Options{Reverse: true})
	sameNames(t, entries, "c", "b", "a")
}

func TestSortEntriesByTime(t *testing.T) {
	entries := []Entry{timed("old", 1), timed("new", 30), timed("mid", 10)}
	SortEntries(entries, Options{ByTime: true})
	sameNames(t, entries, "new", "mid", "old")
}

func TestSortEntriesByTimeTiesByName(t *testing.T) {
	entries := []Entry{timed("b", 5), timed("a", 5), timed("c", 9)}
	SortEntries(entries, Options{ByTime: true})
	sameNames(t, entries, "c", "a", "b")
}

func TestSortEntriesByTimeUsesNanoseconds(t *testing.T) {
	a := Entry{Name: "a", ModTime: time.Unix(1700000000, 100)}
	b := Entry{Name: "b", ModTime: time.Unix(1700000000, 200)}
	entries := []Entry{a, b}
	SortEntries(entries, Options{ByTime: true})
	sameNames(t, entries, "b", "a")
}

func TestSortEntriesReverseByTimeReversesTies(t *testing.T) {
	entries := []Entry{timed("b", 5), timed("a", 5), timed("c", 9)}
	SortEntries(entries, Options{ByTime: true, Reverse: true})
	sameNames(t, entries, "b", "a", "c")
}

func TestSortEntriesSmallInputs(t *testing.T) {
	var none []Entry
	SortEntries(none, Options{})
	one := []Entry{{Name: "x"}}
	SortEntries(one, Options{Reverse: true})
	sameNames(t, one, "x")
}

func TestSortEntriesManyElements(t *testing.T) {
	// 101 names in a scrambled order: 0,37,74,10,47,... (step 37 modulo 101).
	var entries []Entry
	for i := 0; i < 101; i++ {
		n := (i * 37) % 101
		entries = append(entries, Entry{Name: string(rune('A'+n/26)) + string(rune('a'+n%26))})
	}
	SortEntries(entries, Options{})
	got := names(entries)
	for i := 1; i < len(got); i++ {
		if got[i-1] >= got[i] {
			t.Fatalf("not sorted at %d: %q then %q", i, got[i-1], got[i])
		}
	}
}
