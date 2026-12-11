package auth

type Role string

const (
	Guest      Role = "guest"
	Tester     Role = "tester"
	Admin      Role = "admin"
	Superadmin Role = "superadmin"
)

func (r Role) CanManage(target Role) bool {
	return r == Superadmin || target != Superadmin
}

func (r Role) CanTest() bool {
	return r == Tester || r == Admin || r == Superadmin
}

func (r Role) Valid() bool {
	switch r {
	case Guest, Tester, Admin, Superadmin:
		return true
	}
	return false
}
