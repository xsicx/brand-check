package domain

import (
	"context"
	"time"
)

type Checker interface {
	Check(ctx context.Context, name string) (CheckResult, error)

	Platform() Platform
}

type NameValidator interface {
	ValidateName(name string) error
}

type CheckerConfig struct {
	Timeout   time.Duration
	UserAgent string
	Options   map[string]string
}
