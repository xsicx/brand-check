package usecase

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/xsicx/brandcheck/internal/domain"
)

const (
	minNameLen = 1
	maxNameLen = 39
	cacheTTL   = 5 * time.Minute
)

var validNameRe = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

type CheckerProvider interface {
	All() []domain.Checker
	ByName(names []string) []domain.Checker
}

type CheckBrandUseCase struct {
	provider CheckerProvider
	cache    domain.Cache
	noCache  bool
}

func NewCheckBrandUseCase(provider CheckerProvider, cache domain.Cache, noCache bool) *CheckBrandUseCase {
	return &CheckBrandUseCase{
		provider: provider,
		cache:    cache,
		noCache:  noCache,
	}
}

func ValidateInput(name string) error {
	if len(name) < minNameLen || len(name) > maxNameLen {
		return &domain.InputError{Msg: fmt.Sprintf("name must be between %d and %d characters, got %d", minNameLen, maxNameLen, len(name))}
	}
	if !validNameRe.MatchString(name) {
		return &domain.InputError{Msg: "name must contain only alphanumeric characters, hyphens, and underscores"}
	}
	return nil
}

type CheckFunc func() domain.CheckResult

func (uc *CheckBrandUseCase) MakeCheckFuncs(ctx context.Context, query domain.BrandQuery) ([]CheckFunc, error) {
	if err := ValidateInput(query.Name); err != nil {
		return nil, err
	}

	checkers := uc.provider.ByName(query.Platforms)
	fns := make([]CheckFunc, 0, len(checkers))

	for _, c := range checkers {
		if v, ok := c.(domain.NameValidator); ok {
			if err := v.ValidateName(query.Name); err != nil {
				platform := c.Platform()
				validationErr := err
				fns = append(fns, func() domain.CheckResult {
					return domain.CheckResult{
						Platform: platform,
						Status:   domain.StatusError,
						Error:    validationErr,
					}
				})
				continue
			}
		}

		fn := func() domain.CheckResult {
			platform := c.Platform()

			if !uc.noCache && uc.cache != nil {
				if cached, ok := uc.cache.Get(platform.Name, query.Name); ok {
					cached.Cached = true
					return cached
				}
			}

			result, _ := c.Check(ctx, query.Name)

			if !uc.noCache && uc.cache != nil && result.Status != domain.StatusError {
				uc.cache.Set(platform.Name, query.Name, result, cacheTTL)
			}

			return result
		}
		fns = append(fns, fn)
	}

	return fns, nil
}

func (uc *CheckBrandUseCase) PlatformsFor(query domain.BrandQuery) ([]domain.Platform, error) {
	if err := ValidateInput(query.Name); err != nil {
		return nil, err
	}
	checkers := uc.provider.ByName(query.Platforms)
	platforms := make([]domain.Platform, len(checkers))
	for i, c := range checkers {
		platforms[i] = c.Platform()
	}
	return platforms, nil
}

func (uc *CheckBrandUseCase) RunAll(ctx context.Context, query domain.BrandQuery) ([]domain.CheckResult, error) {
	fns, err := uc.MakeCheckFuncs(ctx, query)
	if err != nil {
		return nil, err
	}

	results := make([]domain.CheckResult, 0, len(fns))
	for _, fn := range fns {
		results = append(results, fn())
	}

	return results, nil
}
