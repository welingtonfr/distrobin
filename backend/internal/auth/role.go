package auth

import "slices"

type Role string

const (
	Guest      Role = "guest"
	Tester     Role = "tester"
	Admin      Role = "admin"
	Superadmin Role = "superadmin"
)

var (
	Testers = []Role{Tester, Admin, Superadmin}
	Admins  = []Role{Admin, Superadmin}
)

func (r Role) CanManage(target Role) bool {
	return r == Superadmin || target != Superadmin
}

func (r Role) CanTest() bool {
	return slices.Contains(Testers, r)
}

func (r Role) Valid() bool {
	switch r {
	case Guest, Tester, Admin, Superadmin:
		return true
	}
	return false
}
