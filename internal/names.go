package ls

import (
	"os/user"
	"strconv"
)

// Names turns numeric user ids and group ids into names (1000 -> "nikos").
//
// Asking the system for a name is slow (it reads /etc/passwd or /etc/group),
// and a long listing asks the same question for almost every file. So Names
// remembers every answer and asks the system only once per id.
type Names struct {
	users  map[uint32]string
	groups map[uint32]string
}

// NewNames returns an empty Names, ready to use.
func NewNames() *Names {
	return &Names{
		users:  map[uint32]string{},
		groups: map[uint32]string{},
	}
}

// User returns the name of the user with the given id.
// If the system does not know the id, the number itself is returned,
// which is what ls prints in that case.
func (n *Names) User(uid uint32) string {
	if name, ok := n.users[uid]; ok {
		return name // already asked before
	}
	id := strconv.FormatUint(uint64(uid), 10)
	name := id
	if u, err := user.LookupId(id); err == nil {
		name = u.Username
	}
	n.users[uid] = name
	return name
}

// Group returns the name of the group with the given id.
// If the system does not know the id, the number itself is returned.
func (n *Names) Group(gid uint32) string {
	if name, ok := n.groups[gid]; ok {
		return name // already asked before
	}
	id := strconv.FormatUint(uint64(gid), 10)
	name := id
	if g, err := user.LookupGroupId(id); err == nil {
		name = g.Name
	}
	n.groups[gid] = name
	return name
}
