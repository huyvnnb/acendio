package handler

type CreateReleaseHTTPReq struct {
	GitCommit string `json:"git_commit"`
	GitBranch string `json:"git_branch"`
	Builder   string `json:"builder"`
}