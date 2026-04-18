package handler

type CreateProjectReq struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type UpdateProjectReq struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}
