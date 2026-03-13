package output

import (
	"fmt"
	"io"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/xsicx/brandcheck/internal/domain"
)

var (
	plainTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA"))

	plainSection = lipgloss.NewStyle().
			Bold(true).
			Underline(true).
			Foreground(lipgloss.Color("#FAFAFA"))

	plainAvailable = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#04B575"))

	plainTaken = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF4672"))

	plainError = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFBD2E"))

	plainURL = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262"))

	plainSummary = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262"))
)

const (
	checkMark = "\u2713"
	crossMark = "\u2717"
	warnMark  = "\u26A0"
)

func RenderPlain(w io.Writer, name string, results []domain.CheckResult) {
	var b strings.Builder

	b.WriteString(plainTitle.Render(fmt.Sprintf("BrandCheck — Results for %q", name)))
	b.WriteString("\n")

	social := filterCategory(results, "social")
	domains := filterCategory(results, "domain")

	if len(social) > 0 {
		b.WriteString("\n")
		b.WriteString(plainSection.Render("Social Networks"))
		b.WriteString("\n")
		for _, r := range social {
			b.WriteString(renderPlainRow(r))
		}
	}

	if len(domains) > 0 {
		b.WriteString("\n")
		b.WriteString(plainSection.Render("Domains"))
		b.WriteString("\n")
		for _, r := range domains {
			b.WriteString(renderPlainRow(r))
		}
	}

	avail, taken, errors := 0, 0, 0
	for _, r := range results {
		switch r.Status {
		case domain.StatusAvailable:
			avail++
		case domain.StatusTaken:
			taken++
		case domain.StatusError:
			errors++
		}
	}
	b.WriteString("\n")
	summary := fmt.Sprintf("%d/%d available", avail, len(results))
	if taken > 0 {
		summary += fmt.Sprintf(" \u00b7 %d taken", taken)
	}
	if errors > 0 {
		summary += fmt.Sprintf(" \u00b7 %d error", errors)
	}
	b.WriteString(plainSummary.Render(summary))
	b.WriteString("\n")

	_, _ = fmt.Fprint(w, b.String())
}

func renderPlainRow(r domain.CheckResult) string {
	var prefix, status string
	var style lipgloss.Style

	switch r.Status {
	case domain.StatusAvailable:
		prefix = checkMark
		status = "available"
		style = plainAvailable
	case domain.StatusTaken:
		prefix = crossMark
		status = "taken"
		style = plainTaken
	case domain.StatusError:
		prefix = warnMark
		status = "error"
		style = plainError
	default:
		prefix = "?"
		status = "unknown"
		style = plainError
	}

	name := fmt.Sprintf("%-16s", r.Platform.Name)
	statusStr := fmt.Sprintf("%-12s", status)

	detail := ""
	if r.Error != nil {
		detail = plainError.Render(r.Error.Error())
	} else if r.ProfileURL != "" {
		detail = plainURL.Render(r.ProfileURL)
	}

	return fmt.Sprintf("  %s %s %s %s\n",
		style.Render(prefix), style.Render(name), style.Render(statusStr), detail)
}

func filterCategory(results []domain.CheckResult, category string) []domain.CheckResult {
	var out []domain.CheckResult
	for _, r := range results {
		if r.Platform.Category == category {
			out = append(out, r)
		}
	}
	return out
}
