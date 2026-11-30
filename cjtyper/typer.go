// TODO: 2. Naming...
package cjtyper

import (
	"slices"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type CommitMsg struct {
	Input   string
	Correct bool
}
type CheckState int8

const (
	Viable    CheckState = 0
	Matched   CheckState = 1
	Unmatched CheckState = -1

	maxLetters = 5 // TODO: make configurable for terms later
)

var (
	correctStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("40"))
	incorrectStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
)

type Model struct {
	// TODO: use CommitKeys field instead of boolean
	CommitBySpace bool

	textInput textinput.Model
	State     CheckState
	active    bool

	codes []string
}

func New() Model {
	ti := textinput.New()
	ti.Focus()

	return Model{
		textInput:     ti,
		CommitBySpace: true,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(tea.RequestBackgroundColor, textinput.Blink)
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if !m.active {
			return m, nil
		}
		key := msg.Key()

		// TODO: what about if pasted?
		n := len([]rune(m.textInput.Value()))
		if key.Code == tea.KeyEnter || (m.CommitBySpace && key.Code == tea.KeySpace) {
			m.Blur()
			msg := CommitMsg{
				Input:   m.textInput.Value(),
				Correct: m.State == Matched,
			}
			return m, func() tea.Msg { return msg }
		} else if len(msg.Text) == 0 {
			m.textInput, cmd = m.textInput.Update(msg)
		} else if n < maxLetters {
			text := []rune(strings.ToLower(msg.Text))[0]
			if letter, ok := ToLetter(text); ok {
				msg.Text = string(letter)
				m.textInput, cmd = m.textInput.Update(msg)
			}
		}

		m.checkInput()

	case tea.BackgroundColorMsg:
		// TODO: how to inherit custom styles?
		styles := textinput.DefaultStyles(msg.IsDark())
		m.textInput.SetStyles(styles)
	}
	return m, cmd
}

func (m Model) View() string {
	ti := m.textInput
	s := ti.Styles()
	switch m.State {
	case Matched:
		if !m.active {
			s.Focused.Text = correctStyle
		}
	case Unmatched:
		s.Focused.Text = incorrectStyle
	}
	ti.SetStyles(s)
	return ti.View()
}

func (m *Model) checkInput() {
	if len(m.codes) == 0 {
		m.State = Viable
		return
	}

	code := ToKeys(m.textInput.Value())
	if slices.Contains(m.codes, code) {
		m.State = Matched
	} else if slices.ContainsFunc(m.codes, func(expected string) bool { return strings.HasPrefix(expected, code) }) {
		m.State = Viable
	} else {
		m.State = Unmatched
	}
}

func (m *Model) SetCodes(codes []string) {
	m.codes = slices.Clone(codes)
	m.textInput.SetValue("")
}

func (m *Model) Focus() {
	m.active = true
}

func (m *Model) Blur() {
	m.active = false
}
