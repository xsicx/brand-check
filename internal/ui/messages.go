package ui

import "github.com/xsicx/brandcheck/internal/domain"

type CheckResultMsg struct {
	Index  int
	Result domain.CheckResult
}

type AllCompleteMsg struct{}

type ErrorMsg struct {
	Err error
}
