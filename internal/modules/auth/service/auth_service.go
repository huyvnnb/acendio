package service

import (
	"context"
	"errors"

	"github.com/huyvnnb/acendio/internal/modules/auth/domain"
	"github.com/huyvnnb/acendio/internal/modules/auth/ports"
)

type authServiceImpl struct {
	userRepo ports.UserRepository
	hasher   ports.PasswordHasher
	token    ports.TokenProvider
}

// Login implements [ports.AuthService].
func (a *authServiceImpl) Login(ctx context.Context, params domain.LoginParams) (string, error) {
	user, err := a.userRepo.FindByEmail(ctx, params.Email)
	if err != nil {
		return "", err
	}

	if user == nil {
		return "", domain.ErrInvalidCredentials
	}

	if user.Provider != domain.AuthProviderLocal {
		return "", domain.ErrInvalidCredentials
	}

	if user.PasswordHash == nil {
		return "", domain.ErrInvalidCredentials
	}

	if err := a.hasher.Compare(*user.PasswordHash, params.Password); err != nil {
		return "", domain.ErrInvalidCredentials
	}

	token, err := a.token.Generate(user)
	if err != nil {
		return "", err
	}

	return token, nil
}

// LoginWithGoogle implements [ports.AuthService].
func (a *authServiceImpl) LoginWithGoogle(ctx context.Context, params domain.GoogleLoginParams) (string, error) {
	return "", errors.New("not implemented")
}

// Register implements [ports.AuthService].
func (a *authServiceImpl) Register(ctx context.Context, params domain.RegisterParams) error {
	// 1. Check email exists
	user, err := a.userRepo.FindByEmail(ctx, params.Email)
	if err != nil {
		return err
	}
	if user != nil {
		return domain.ErrEmailAlreadyExists
	}

	// 2. Hash password
	hashedPassword, err := a.hasher.Hash(params.Password)
	if err != nil {
		return err
	}

	// 3. Create user
	user = domain.NewLocalUser(
		params.Name,
		params.Email,
		hashedPassword,
	)

	// 4. Save
	if err := a.userRepo.Create(ctx, user); err != nil {
		return err
	}

	return nil
}

func NewAuthService(userRepo ports.UserRepository, hasher ports.PasswordHasher, token ports.TokenProvider) ports.AuthService {
	return &authServiceImpl{
		userRepo: userRepo,
		hasher:   hasher,
		token:    token,
	}
}
