package domain

import "errors"

var (
	ErrDatabaseNotFound      = errors.New("database not found")
	ErrDatabaseAlreadyExists = errors.New("database name already exists in this project")
	ErrInvalidEngine         = errors.New("unsupported database engine")
	ErrInsufficientResources = errors.New("insufficient project quota for this database")
	ErrInvalidDatabaseType   = errors.New("invalid database type: must be either managed or external")
)
