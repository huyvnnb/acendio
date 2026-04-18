package domain

type CreateProjectParams struct {
	Name        string
	Description string
}

type UpdateProjectParams struct {
	Name        *string
	Description *string
}
