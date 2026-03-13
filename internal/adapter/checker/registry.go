package checker

import (
	"net/http"

	"github.com/xsicx/brandcheck/internal/adapter/checker/domaincheck"
	"github.com/xsicx/brandcheck/internal/adapter/checker/github"
	"github.com/xsicx/brandcheck/internal/adapter/checker/instagram"
"github.com/xsicx/brandcheck/internal/adapter/checker/reddit"
	"github.com/xsicx/brandcheck/internal/adapter/checker/telegram"
	"github.com/xsicx/brandcheck/internal/adapter/checker/tiktok"
	"github.com/xsicx/brandcheck/internal/adapter/checker/twitter"
	"github.com/xsicx/brandcheck/internal/adapter/checker/youtube"
	"github.com/xsicx/brandcheck/internal/domain"
	"github.com/xsicx/brandcheck/internal/infrastructure/whois"
)

type Registry struct {
	checkers []domain.Checker
}

func NewDefaultRegistry(httpClient *http.Client, whoisClient whois.WHOISClient, cfg domain.CheckerConfig) *Registry {
	return &Registry{
		checkers: []domain.Checker{
			github.NewChecker(httpClient, cfg),
			twitter.NewChecker(httpClient, cfg),
			instagram.NewChecker(httpClient, cfg),
			tiktok.NewChecker(httpClient, cfg),
			youtube.NewChecker(httpClient, cfg),
			reddit.NewChecker(httpClient, cfg),
			telegram.NewChecker(httpClient, cfg),

			domaincheck.NewChecker(whoisClient, cfg, ".com"),
			domaincheck.NewChecker(whoisClient, cfg, ".net"),
			domaincheck.NewChecker(whoisClient, cfg, ".org"),
			domaincheck.NewChecker(whoisClient, cfg, ".io"),
		},
	}
}

func (r *Registry) All() []domain.Checker {
	return r.checkers
}

func (r *Registry) ByName(names []string) []domain.Checker {
	if len(names) == 0 {
		return r.checkers
	}

	lookup := make(map[string]struct{}, len(names))
	for _, n := range names {
		lookup[n] = struct{}{}
	}

	var filtered []domain.Checker
	for _, c := range r.checkers {
		if _, ok := lookup[c.Platform().Name]; ok {
			filtered = append(filtered, c)
		}
	}
	return filtered
}
