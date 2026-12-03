// TODO: cjtyper tests for keystroke translation, the cap, viability tracking and the verdict. cjtyper/ has no _test.go yet.
package cjtyper

import (
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type flashDoneMsg struct{}
type CommitMsg struct {
	Input   string
	Correct bool
	// TODO: add elapsed time and the key committed

	viable bool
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

// TODO: add an id to make it trackable in the program
type Model struct {
	MarkWrongKey bool
	KeyMap       keymap

	textInput      textinput.Model
	correctStyle   lipgloss.Style
	incorrectStyle lipgloss.Style

	codes    []string
	state    bufferCheck
	commit   CommitMsg
	flashing bool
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
		// commit
		if key.Matches(msg, m.KeyMap.Commit) {
			m.Blur()
			m.commit = CommitMsg{
				Input:   m.textInput.Value(),
				Correct: m.state == matched,
			}

			// flash before committing
			m.flashing = true
			return m, tea.Tick(500*time.Millisecond, func(t time.Time) tea.Msg { return flashDoneMsg{} })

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

	// TODO: Send 2 messages, flash and commit, at the same time using tea.Batch(), and update the view only after flashdone.
	// - The verdict is a fact at commit time. Holding it back makes the host wait 500ms for a purely visual effect, leaving it no way to opt out.
	// - A game may want its own feedback, such as a sound or a score bump, at the moment of commit, not after the typer's animation.
	// - Elapsed time and tests stay free of the tick.
	//
	// The typer sends a FlashedMsg when the flash ends, and the host waits for it before swapping the prompt and calling SetCodes.
	case flashDoneMsg:
		// done flashing, now commit
		m.flashing = false
		cmd = func() tea.Msg {
			return m.commit
		}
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
