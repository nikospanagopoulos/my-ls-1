package ls

import (
	"os/user"
	"strconv"
	"testing"
)

func TestNamesRoot(t *testing.T) {
	names := NewNames()
	if got := names.User(0); got != "root" {
		t.Errorf("User(0) = %q, want root", got)
	}
	if got := names.Group(0); got != "root" {
		t.Errorf("Group(0) = %q, want root", got)
	}
}

func TestNamesCurrentUser(t *testing.T) {
	current, err := user.Current()
	if err != nil {
		t.Skip("cannot find the current user")
	}
	uid, _ := strconv.ParseUint(current.Uid, 10, 32)
	if got := NewNames().User(uint32(uid)); got != current.Username {
		t.Errorf("User(%d) = %q, want %q", uid, got, current.Username)
	}
}

func TestNamesUnknownIdIsPrintedAsNumber(t *testing.T) {
	names := NewNames()
	if got := names.User(4242424); got != "4242424" {
		t.Errorf("User = %q, want 4242424", got)
	}
	if got := names.Group(4242424); got != "4242424" {
		t.Errorf("Group = %q, want 4242424", got)
	}
}

func TestNamesRemembersAnswers(t *testing.T) {
	names := NewNames()
	names.User(0)
	names.Group(0)
	names.User(0) // second time: answered from the memory
	if len(names.users) != 1 || len(names.groups) != 1 {
		t.Errorf("got %d users and %d groups remembered, want 1 and 1", len(names.users), len(names.groups))
	}
}
