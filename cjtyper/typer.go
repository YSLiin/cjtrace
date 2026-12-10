// TODO: cjtyper tests for keystroke translation, the cap, viability tracking and the verdict. cjtyper/ has no _test.go yet.
package cjtyper

import (
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var lastId atomic.Int64

type flashedMsg struct {
	id      int
	correct bool
}
type FlashedMsg struct{ Correct bool }
type CommitMsg struct {
	Id      int
	Input   string
	Correct bool
	// TODO: add elapsed time and the key committed
}
type keymap struct {
	Commit key.Binding
}

type bufferCheck int8

const (
	unmatched bufferCheck = iota
	viable
	matched
)

type Model struct {
	MarkWrongKey bool
	KeyMap       keymap

	id             int
	textInput      textinput.Model
	correctStyle   lipgloss.Style
	incorrectStyle lipgloss.Style

	codes    []string
	state    bufferCheck
	flashing bool
}

func New() Model {
	ti := textinput.New()
	ti.Focus()
	ti.CharLimit = 5
	kmap := keymap{Commit: key.NewBinding(key.WithKeys("enter", "space"), key.WithHelp("space", "commit"))}

	m := Model{
		id:           nextId(),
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
		if key.Matches(msg, m.KeyMap.Commit) {
			m.Blur()
			m.flashing = true

			correct := m.state == matched
			commit := CommitMsg{
				Id:      m.id,
				Input:   m.textInput.Value(),
				Correct: correct,
			}
			return m, tea.Batch(
				func() tea.Msg { return commit },
				tea.Tick(500*time.Millisecond, func(t time.Time) tea.Msg { return flashedMsg{id: m.id, correct: correct} }),
			)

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
		msg.Content = ToLetters(msg.Content)
		m.textInput, cmd = m.textInput.Update(msg)
		m.checkInput()

	case flashedMsg:
		if msg.id != m.id {
			return m, nil
		}
		m.flashing = false
		cmd = func() tea.Msg { return FlashedMsg{Correct: msg.correct} }
	}
	return m, cmd
}

func (m Model) View() string {
	ti := m.textInput
	s := ti.Styles()
	switch {
	case m.flashing && m.state == matched:
		s.Blurred.Text = m.correctStyle
	case m.flashing && m.state != matched:
		s.Blurred.Text = m.incorrectStyle
	case m.MarkWrongKey && m.state == unmatched:
		s.Focused.Text = m.incorrectStyle
	}
	ti.SetStyles(s)
	return ti.View()
}

func (m *Model) checkInput() {
	if len(m.codes) == 0 {
		m.state = viable
		return
	}

	code := ToKeys(m.textInput.Value())
	matchPrefix := slices.ContainsFunc(m.codes, func(expected string) bool { return strings.HasPrefix(expected, code) })
	if slices.Contains(m.codes, code) {
		m.state = matched
	} else if len(code) == 0 || matchPrefix {
		m.state = viable
	} else {
		m.state = unmatched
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

func (m Model) Id() int {
	return m.id
}

func (m Model) Styles() Styles {
	return Styles{
		Input:     m.textInput.Styles(),
		Correct:   m.correctStyle,
		Incorrect: m.incorrectStyle,
	}
}

func (m Model) Viable() bool {
	return m.state == viable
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
	m.textInput.Focus()
}

func (m *Model) Blur() {
	m.textInput.Blur()
}

func nextId() int {
	return int(lastId.Add(1))
}
