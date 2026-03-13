package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/spinner"

	"github.com/xsicx/brandcheck/internal/domain"
	"github.com/xsicx/brandcheck/internal/usecase"
)

type checkerState struct {
	platform domain.Platform
	spinner  spinner.Model
	result   *domain.CheckResult
}

type Model struct {
	name       string
	states     []checkerState
	checkFuncs []usecase.CheckFunc
	completed  int
	quitting   bool
}

func NewModel(name string, checkFuncs []usecase.CheckFunc, platforms []domain.Platform) Model {
	states := make([]checkerState, len(platforms))
	for i, p := range platforms {
		s := spinner.New(
			spinner.WithSpinner(spinner.Dot),
			spinner.WithStyle(spinnerStyle),
		)
		states[i] = checkerState{
			platform: p,
			spinner:  s,
		}
	}
	return Model{
		name:       name,
		states:     states,
		checkFuncs: checkFuncs,
	}
}

func (m Model) ErrorCount() int {
	count := 0
	for _, s := range m.states {
		if s.result != nil && s.result.Status == domain.StatusError {
			count++
		}
	}
	return count
}

func (m Model) Init() tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(m.states)+1)

	for i, fn := range m.checkFuncs {
		idx := i
		f := fn
		cmds = append(cmds, func() tea.Msg {
			result := f()
			return CheckResultMsg{Index: idx, Result: result}
		})
	}

	if len(m.states) > 0 {
		cmds = append(cmds, m.states[0].spinner.Tick)
	}

	return tea.Batch(cmds...)
}
