package cjtyper

import (
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type CheckState int8
type CommitMsg struct {
	Input   string
	Correct bool
	// TODO: add elapsed time
}
type keymap struct {
	Commit key.Binding
}

const (
	Viable    CheckState = 0
	Matched   CheckState = 1
	Unmatched CheckState = -1
)

type Model struct {
	MarkWrongKey bool
	KeyMap       keymap

	correctStyle   lipgloss.Style
	incorrectStyle lipgloss.Style

	textInput textinput.Model
	State     CheckState
	active    bool

	codes []string
}

func New() Model {
	ti := textinput.New()
	ti.Focus()
	ti.CharLimit = 5
	kmap := keymap{Commit: key.NewBinding(key.WithKeys("enter", "space"), key.WithHelp("space", "commit"))}

	m := Model{
		textInput:    ti,
		KeyMap:       kmap,
		MarkWrongKey: true,
	}
	m.SetStyles(DefaultStyles(true))

	return m
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if !m.active {
			return m, nil
		}

		// commit
		if key.Matches(msg, m.KeyMap.Commit) {
			m.Blur()
			msg := CommitMsg{
				Input:   m.textInput.Value(),
				Correct: m.State == Matched,
			}
			return m, func() tea.Msg { return msg }
		} else if len(msg.Text) == 0 {
			m.textInput, cmd = m.textInput.Update(msg)
		} else {
			for _, r := range []rune(strings.ToLower(msg.Text)) {
				if letter, ok := ToLetter(r); ok {
					msg.Text = string(letter)
					m.textInput, cmd = m.textInput.Update(msg)
				}
			}
		}
		m.checkInput()

	case tea.PasteMsg:
		if !m.active {
			return m, nil
		}
		msg.Content = ToLetters(msg.Content)
		m.textInput, cmd = m.textInput.Update(msg)
		m.checkInput()
	}
	return m, cmd
}

func (m Model) View() string {
	ti := m.textInput
	s := ti.Styles()
	switch m.State {
	case Matched:
		if !m.active {
			s.Focused.Text = m.correctStyle
		}
	case Unmatched:
		if m.MarkWrongKey || !m.active {
			s.Focused.Text = m.incorrectStyle
		}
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
	matchPrefix := slices.ContainsFunc(m.codes, func(expected string) bool { return strings.HasPrefix(expected, code) })
	if slices.Contains(m.codes, code) {
		m.State = Matched
	} else if len(code) == 0 || matchPrefix {
		m.State = Viable
	} else {
		m.State = Unmatched
	}
}

/* Public Methods */

type Styles struct {
	Input              textinput.Styles
	Correct, Incorrect lipgloss.Style
}

func DefaultStyles(isDark bool) Styles {
	lightDark := lipgloss.LightDark(isDark)
	return Styles{
		Input:     textinput.DefaultStyles(isDark),
		Correct:   lipgloss.NewStyle().Foreground(lightDark(lipgloss.Color("28"), lipgloss.Color("82"))),
		Incorrect: lipgloss.NewStyle().Foreground(lightDark(lipgloss.Color("160"), lipgloss.Color("203"))),
	}
}

func (m Model) Styles() Styles {
	return Styles{
		Input:     m.textInput.Styles(),
		Correct:   m.correctStyle,
		Incorrect: m.incorrectStyle,
	}
}

func (m *Model) SetStyles(styles Styles) {
	m.textInput.SetStyles(styles.Input)
	m.correctStyle = styles.Correct
	m.incorrectStyle = styles.Incorrect
}

func (m *Model) SetCodes(codes []string) {
	m.codes = slices.Clone(codes)
	m.textInput.SetValue("")
	m.checkInput()
}

func (m *Model) Focus() {
	m.active = true
}

func (m *Model) Blur() {
	m.active = false
}
