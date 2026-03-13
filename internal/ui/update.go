package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/spinner"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case CheckResultMsg:
		if msg.Index >= 0 && msg.Index < len(m.states) {
			r := msg.Result
			m.states[msg.Index].result = &r
			m.completed++
		}

		if m.completed >= len(m.states) {
			return m, func() tea.Msg { return AllCompleteMsg{} }
		}
		return m, nil

	case AllCompleteMsg:
		return m, nil

	case spinner.TickMsg:
		var cmds []tea.Cmd
		for i := range m.states {
			if m.states[i].result != nil {
				continue
			}
			var cmd tea.Cmd
			m.states[i].spinner, cmd = m.states[i].spinner.Update(msg)
			if cmd != nil {
				cmds = append(cmds, cmd)
			}
		}
		return m, tea.Batch(cmds...)

	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		}

	case ErrorMsg:
		m.quitting = true
		return m, tea.Quit
	}

	return m, nil
}
