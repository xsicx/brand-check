package domain

import "time"

type Status int

const (
	StatusUnknown   Status = iota
	StatusAvailable
	StatusTaken
	StatusError
)

func (s Status) String() string {
	switch s {
	case StatusAvailable:
		return "available"
	case StatusTaken:
		return "taken"
	case StatusError:
		return "error"
	default:
		return "unknown"
	}
}

type Platform struct {
	Name     string
	Category string
	Icon     string
	URL      string
}

type CheckResult struct {
	Platform   Platform
	Status     Status
	ProfileURL string
	Duration   time.Duration
	Error      error
	Cached     bool
}

type InputError struct{ Msg string }

func (e *InputError) Error() string { return e.Msg }

type BrandQuery struct {
	Name      string
	Platforms []string
}
