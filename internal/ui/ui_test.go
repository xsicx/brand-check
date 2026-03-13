package ui

import (
	"regexp"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/spinner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/xsicx/brandcheck/internal/domain"
	"github.com/xsicx/brandcheck/internal/usecase"
)

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(s string) string {
	return ansiRe.ReplaceAllString(s, "")
}

func testModel() Model {
	platforms := []domain.Platform{
		{Name: "GitHub", Category: "social", Icon: "GH", URL: "https://github.com"},
		{Name: "Twitter/X", Category: "social", Icon: "TW", URL: "https://x.com"},
		{Name: "acmecorp.com", Category: "domain", Icon: "DNS", URL: ""},
	}
	fns := make([]usecase.CheckFunc, len(platforms))
	for i, p := range platforms {
		p := p
		fns[i] = func() domain.CheckResult {
			return domain.CheckResult{
				Platform: p,
				Status:   domain.StatusAvailable,
				Duration: 100 * time.Millisecond,
			}
		}
	}
	return NewModel("acmecorp", fns, platforms)
}

func TestNewModel_InitializesStates(t *testing.T) {
	m := testModel()
	assert.Equal(t, "acmecorp", m.name)
	assert.Len(t, m.states, 3)
	assert.Equal(t, 0, m.completed)
	for _, s := range m.states {
		assert.Nil(t, s.result, "result should be nil before checks run")
	}
}

func TestInit_ReturnsBatchCmd(t *testing.T) {
	m := testModel()
	cmd := m.Init()
	require.NotNil(t, cmd, "Init should return a non-nil Cmd")
}

func TestUpdate_CheckResultMsg_UpdatesState(t *testing.T) {
	m := testModel()
	result := domain.CheckResult{
		Platform:   domain.Platform{Name: "GitHub", Category: "social"},
		Status:     domain.StatusAvailable,
		ProfileURL: "https://github.com/acmecorp",
		Duration:   50 * time.Millisecond,
	}

	msg := CheckResultMsg{Index: 0, Result: result}
	updated, _ := m.Update(msg)
	um := updated.(Model)

	assert.Equal(t, 1, um.completed)
	require.NotNil(t, um.states[0].result)
	assert.Equal(t, domain.StatusAvailable, um.states[0].result.Status)
	assert.Equal(t, "https://github.com/acmecorp", um.states[0].result.ProfileURL)
	assert.Nil(t, um.states[1].result)
	assert.Nil(t, um.states[2].result)
}

func TestUpdate_AllComplete_SendsAllCompleteMsg(t *testing.T) {
	m := testModel()

	for i := 0; i < len(m.states); i++ {
		msg := CheckResultMsg{
			Index: i,
			Result: domain.CheckResult{
				Platform: m.states[i].platform,
				Status:   domain.StatusTaken,
			},
		}
		updated, _ := m.Update(msg)
		m = updated.(Model)
	}

	assert.Equal(t, len(m.states), m.completed)
}

func TestUpdate_SpinnerTickMsg_UpdatesActiveSpinners(t *testing.T) {
	m := testModel()

	tickMsg := spinner.TickMsg{Time: time.Now(), ID: m.states[0].spinner.ID()}
	updated, cmd := m.Update(tickMsg)
	um := updated.(Model)

	assert.Len(t, um.states, 3)
	assert.NotNil(t, cmd)
}

func TestUpdate_KeyPressQ_Quits(t *testing.T) {
	m := testModel()

	msg := tea.KeyPressMsg{Code: 'q'}
	updated, cmd := m.Update(msg)
	um := updated.(Model)

	assert.True(t, um.quitting)
	assert.NotNil(t, cmd, "should return tea.Quit command")
}

func TestUpdate_OutOfBoundsIndex_Ignored(t *testing.T) {
	m := testModel()

	msg := CheckResultMsg{Index: 999, Result: domain.CheckResult{}}
	updated, _ := m.Update(msg)
	um := updated.(Model)
	assert.Equal(t, 0, um.completed, "out-of-bounds index should be ignored")
}

func TestView_ShowsHeader(t *testing.T) {
	m := testModel()
	view := m.View()
	plain := stripANSI(view.Content)
	assert.Contains(t, plain, "BrandCheck")
	assert.Contains(t, plain, "acmecorp")
}

func TestView_ShowsSections(t *testing.T) {
	m := testModel()
	view := m.View()
	plain := stripANSI(view.Content)
	assert.Contains(t, plain, "Social Networks")
	assert.Contains(t, plain, "Domains")
}

func TestView_ShowsProgressCounter(t *testing.T) {
	m := testModel()
	view := m.View()
	plain := stripANSI(view.Content)
	assert.Contains(t, plain, "[0/3 complete]")
}

func TestView_ShowsResultAfterComplete(t *testing.T) {
	m := testModel()
	msg := CheckResultMsg{
		Index: 0,
		Result: domain.CheckResult{
			Platform:   domain.Platform{Name: "GitHub", Category: "social"},
			Status:     domain.StatusAvailable,
			ProfileURL: "https://github.com/acmecorp",
		},
	}
	updated, _ := m.Update(msg)
	um := updated.(Model)

	view := um.View()
	plain := stripANSI(view.Content)
	assert.Contains(t, plain, checkMark)
	assert.Contains(t, plain, "available")
	assert.Contains(t, plain, "[1/3 complete]")
}

func TestView_ShowsTakenResult(t *testing.T) {
	m := testModel()
	msg := CheckResultMsg{
		Index: 1,
		Result: domain.CheckResult{
			Platform: domain.Platform{Name: "Twitter/X", Category: "social"},
			Status:   domain.StatusTaken,
		},
	}
	updated, _ := m.Update(msg)
	um := updated.(Model)

	view := um.View()
	plain := stripANSI(view.Content)
	assert.Contains(t, plain, crossMark)
	assert.Contains(t, plain, "taken")
}

func TestErrorCount_NoErrors(t *testing.T) {
	m := testModel()
	assert.Equal(t, 0, m.ErrorCount())

	for i := range m.states {
		msg := CheckResultMsg{
			Index:  i,
			Result: domain.CheckResult{Platform: m.states[i].platform, Status: domain.StatusAvailable},
		}
		updated, _ := m.Update(msg)
		m = updated.(Model)
	}
	assert.Equal(t, 0, m.ErrorCount())
}

func TestErrorCount_WithErrors(t *testing.T) {
	m := testModel()

	statuses := []domain.Status{domain.StatusAvailable, domain.StatusTaken, domain.StatusError}
	for i, status := range statuses {
		msg := CheckResultMsg{
			Index:  i,
			Result: domain.CheckResult{Platform: m.states[i].platform, Status: status},
		}
		updated, _ := m.Update(msg)
		m = updated.(Model)
	}
	assert.Equal(t, 1, m.ErrorCount())
}

func TestView_QuittingReturnsEmpty(t *testing.T) {
	m := testModel()
	m.quitting = true
	view := m.View()
	assert.Empty(t, view.Content)
}
