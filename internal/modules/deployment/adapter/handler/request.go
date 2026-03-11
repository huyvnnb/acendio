package handler

type ApplyDeploymentReq struct {
	AppID     string `json:"app_id"`
	ReleaseID string `json:"release_id"`
}

type ScaleWorkloadReq struct {
	AppID    string `json:"app_id" binding:"required"`
	Replicas int    `json:"replicas" binding:"required,min=0"`
}
