package ports

import (
	"context"
	"github.com/huyvnnb/acendio/internal/modules/auth/domain"
)

type PasswordHasher interface {
	Hash(password string) (string, error)

	Compare(hash, password string) error
}

type TokenProvider interface {
    Generate(user *domain.User) (string, error)
    Verify(token string) (string, error) // trả về userID
}

type AuthService interface {
	Register(ctx context.Context, params domain.RegisterParams) error

	Login(ctx context.Context, params domain.LoginParams) (string, error)

	LoginWithGoogle(ctx context.Context, params domain.GoogleLoginParams) (string, error)
}