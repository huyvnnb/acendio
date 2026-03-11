package domain

import "errors"

var (
	ErrAppNotFound      = errors.New("application not found")
	ErrAppAlreadyExists = errors.New("application name already exists")
	ErrInvalidSpec      = errors.New("invalid application specification")
	ErrRepoNotFound     = errors.New("repository url is required")
)