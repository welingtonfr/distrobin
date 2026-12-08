package auth

type Role string

const (
	Guest      Role = "guest"
	Tester     Role = "tester"
	Admin      Role = "admin"
	Superadmin Role = "superadmin"
)
