package domain

import (
	"time"

	"github.com/google/uuid"
)

type AuthProvider string

const (
	AuthProviderLocal  AuthProvider = "local"
	AuthProviderGoogle AuthProvider = "google"
)

type User struct {
	ID    string
	Name  string
	Email string

	Provider AuthProvider

	PasswordHash *string
	ProviderID   *string // Google Subject (sub)

	AvatarURL *string

	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewLocalUser(
	name string,
	email string,
	passwordHash string,
) *User {
	now := time.Now()

	return &User{
		ID:           uuid.NewString(),
		Name:         name,
		Email:        email,
		Provider:     AuthProviderLocal,
		PasswordHash: &passwordHash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

func NewGoogleUser(name, email, providerID, avatarURL string) *User {
	return &User{
		ID:         uuid.NewString(),
		Name:       name,
		Email:      email,
		Provider:   AuthProviderGoogle,
		ProviderID: &providerID,
		AvatarURL:  &avatarURL,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}