package domain

type CreateReleaseParams struct {
	AppID     string
	Version   int
	GitCommit string
	GitBranch string
	Builder   string
}