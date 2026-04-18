package domain

type ApplyIngressParams struct {
	Domains    []string
	TargetPort int
}