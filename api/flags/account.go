package flags

type AccountFlags uint64

const (
	NoFlags       AccountFlags = 0
	Administrator AccountFlags = 1 << iota
	Support
	Helper
	Locked
	Suspended
	Verified
	TwoFactorEnabled
)
