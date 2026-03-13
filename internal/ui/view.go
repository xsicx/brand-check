package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/xsicx/brandcheck/internal/domain"
)

func (m Model) View() tea.View {
	if m.quitting {
		return tea.NewView("")
	}

	var b strings.Builder

	b.WriteString("\n")
	b.WriteString(titleStyle.Render(fmt.Sprintf("  BrandCheck — Checking %q", m.name)))
	b.WriteString("\n")

	socialStates := filterByCategory(m.states, "social")
	domainStates := filterByCategory(m.states, "domain")

	if len(socialStates) > 0 {
		b.WriteString("\n")
		b.WriteString("  ")
		b.WriteString(sectionHeaderStyle.Render("Social Networks"))
		b.WriteString("\n")
		for _, s := range socialStates {
			b.WriteString(renderRow(s))
		}
	}

	if len(domainStates) > 0 {
		b.WriteString("\n")
		b.WriteString("  ")
		b.WriteString(sectionHeaderStyle.Render("Domains"))
		b.WriteString("\n")
		for _, s := range domainStates {
			b.WriteString(renderRow(s))
		}
	}

	b.WriteString("\n")
	progress := fmt.Sprintf("  [%d/%d complete]", m.completed, len(m.states))
	hint := "  Press q to quit"
	b.WriteString(statusBarStyle.Render(progress + hint))
	b.WriteString("\n")

	v := tea.NewView(b.String())
	v.AltScreen = true
	return v
}

func filterByCategory(states []checkerState, category string) []checkerState {
	var out []checkerState
	for _, s := range states {
		if s.platform.Category == category {
			out = append(out, s)
		}
	}
	return out
}

func renderRow(s checkerState) string {
	if s.result == nil {
		return fmt.Sprintf("  %s Checking %s...\n", s.spinner.View(), s.platform.Name)
	}

	r := s.result
	var prefix, status string
	var style lipgloss.Style

	switch r.Status {
	case domain.StatusAvailable:
		prefix = checkMark
		status = "available"
		style = availableStyle
	case domain.StatusTaken:
		prefix = crossMark
		status = "taken"
		style = takenStyle
	case domain.StatusError:
		prefix = warnMark
		status = "error"
		style = errorStyle
	default:
		prefix = "?"
		status = "unknown"
		style = errorStyle
	}

	name := fmt.Sprintf("%-16s", s.platform.Name)
	statusStr := fmt.Sprintf("%-12s", status)

	url := ""
	if r.ProfileURL != "" {
		url = urlStyle.Render(r.ProfileURL)
	}

	cached := ""
	if r.Cached {
		cached = cachedStyle.Render(" (cached)")
	}

	errStr := ""
	if r.Error != nil {
		errStr = errorStyle.Render(fmt.Sprintf(" — %s", r.Error))
	}

	return fmt.Sprintf("  %s %s %s %s%s%s\n",
		style.Render(prefix), style.Render(name), style.Render(statusStr), url, cached, errStr)
}
