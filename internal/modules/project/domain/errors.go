package domain

import "errors"

var ErrProjectNotFound = errors.New("project not found")

var ErrProjectNameEmpty = errors.New("project name cannot be empty")

var ErrProjectNameInvalid = errors.New("project name must contain at least one alphanumeric character")

var ErrProjectNameAlreadyExists = errors.New("project name already exists")

var ErrProjectHasApps = errors.New("project has existing apps")
