package handlers

type LoginReq struct {
	Email    string
	Password string
}

type SignUpReq struct {
	Name     string
	Email    string
	Password string
}

type VerifYEmail struct {
	Email string
	Otp   int
}

type ResetPassword struct {
	Email string
	Otp   int
	Pass  string
}

type GetURL struct {
	Url string
}

type GetEmail struct {
	Email string
}
