package entity

type UserStatus int

const (
	ACTIVE UserStatus = iota
	IN_VERIFY
	BLOCKED
	DELETED
)

func (s UserStatus) String() string {
	switch s {
	case ACTIVE:
		return "ACTIVE"
	case IN_VERIFY:
		return "IN_VERIFY"
	case BLOCKED:
		return "BLOCKED"
	case DELETED:
		return "DELETED"
	default:
		return "UNKNOWN"
	}
}
