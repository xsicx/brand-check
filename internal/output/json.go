package output

import (
	"encoding/json"
	"io"

	"github.com/xsicx/brandcheck/internal/domain"
)

type jsonResult struct {
	Platform   string `json:"platform"`
	Category   string `json:"category"`
	Status     string `json:"status"`
	ProfileURL string `json:"profile_url"`
	DurationMs int64  `json:"duration_ms"`
	Error      string `json:"error,omitempty"`
	Cached     bool   `json:"cached"`
}

func RenderJSON(w io.Writer, results []domain.CheckResult) error {
	out := make([]jsonResult, len(results))
	for i, r := range results {
		var errStr string
		if r.Error != nil {
			errStr = r.Error.Error()
		}
		out[i] = jsonResult{
			Platform:   r.Platform.Name,
			Category:   r.Platform.Category,
			Status:     r.Status.String(),
			ProfileURL: r.ProfileURL,
			DurationMs: r.Duration.Milliseconds(),
			Error:      errStr,
			Cached:     r.Cached,
		}
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
