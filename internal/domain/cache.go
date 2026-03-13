package domain

import "time"

type Cache interface {
	Get(platform string, name string) (CheckResult, bool)

	Set(platform string, name string, result CheckResult, ttl time.Duration)
}
