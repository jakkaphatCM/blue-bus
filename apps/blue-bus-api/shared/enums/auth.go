package enums

type Role string

const (
	RoleCustomer Role = "customer"
	RoleAdmin    Role = "admin"
	RoleStaff    Role = "staff"
)

type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusInactive UserStatus = "inactive"
)

// App identifies which frontend a sign-in originates from.
type App string

const (
	AppClient     App = "client"
	AppBackoffice App = "backoffice"
)

func (a App) Valid() bool {
	return a == AppClient || a == AppBackoffice
}

// Allows reports whether the role may sign in to this app.
func (a App) Allows(r Role) bool {
	switch a {
	case AppClient:
		return r == RoleCustomer
	case AppBackoffice:
		return r == RoleAdmin || r == RoleStaff
	default:
		return false
	}
}
