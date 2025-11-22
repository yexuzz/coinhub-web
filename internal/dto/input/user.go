package input

type SendSignUpSmsCodeReq struct {
	Phone string `json:"phone"`
}

type SignUpReq struct {
	Phone string `json:"phone"`
	Code  string `json:"code"`
}

type SetPasswordReq struct {
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirmPassword"`
}

type PasswordLoginReq struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

type SendSmsLoginCodeReq struct {
	Phone string `json:"phone"`
}

type SmsLoginReq struct {
	Phone string `json:"phone"`
	Code  string `json:"code"`
}

type EditReq struct {
	Nickname string `json:"nickname"`
}
