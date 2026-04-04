package model

type ActionRequired string

const (
	VerifyEmail    ActionRequired = "VERIFY_EMAIL"
	ChangePassword ActionRequired = "CHANGE_PASSWORD"
	EnableMFA      ActionRequired = "ENABLE_MFA"
)

type ActionRequiredResponse struct {
	// The action like CHANGE_PASSWORD, or ENABLE_MFA
	Action ActionRequired `json:"action"`
	// e.g. ENABLE_MFA is required because you are staff
	Reason string `json:"reason"`
}
