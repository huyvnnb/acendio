package domain

type RegisterParams struct {
	Name     string
	Email    string
	Password string
}

type LoginParams struct {
	Email    string
	Password string
}

type GoogleLoginParams struct {
	IDToken string
}