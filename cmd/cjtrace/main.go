package main

import (
	"log"
	"math/rand/v2"
	"time"

	"github.com/ysliin/cjtrace/cjdict"
	"github.com/ysliin/cjtrace/cjtyper"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type Model struct {
	dataset map[rune]cjdict.CjCode
	pool    []rune
	idx     int

	prompt string
	typer  cjtyper.Model
}
type focusMsg struct{ viable, passed bool }

func (m Model) Init() tea.Cmd {
	return tea.Batch(tea.RequestBackgroundColor, m.typer.Init())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		}

	case cjtyper.CommitMsg:
		// TODO: move the flash into typer and keep only State modified in checkInput
		viable := m.typer.State == cjtyper.Viable
		if msg.Correct {
			m.typer.State = cjtyper.Matched
		} else {
			m.typer.State = cjtyper.Unmatched
		}
		return m, tea.Tick(500*time.Millisecond, func(t time.Time) tea.Msg {
			return focusMsg{viable: viable, passed: m.typer.State == cjtyper.Matched}
		})

	case focusMsg:
		if msg.passed {
			m.idx++
			if m.idx == len(m.pool) {
				return m, tea.Quit
			}
			char := m.pool[m.idx]
			m.typer.SetCodes(m.dataset[char].Codes)
			m.prompt = string(char)
		} else if msg.viable {
			m.typer.State = cjtyper.Viable
		}
		m.typer.Focus()
		return m, nil

	case tea.BackgroundColorMsg:
		m.typer.SetStyles(cjtyper.DefaultStyles(msg.IsDark()))
	}

	var cmd tea.Cmd
	m.typer, cmd = m.typer.Update(msg)
	return m, cmd
}

func (m Model) View() tea.View {
	return tea.NewView(
		lipgloss.JoinVertical(
			lipgloss.Left,
			m.prompt+" "+m.typer.View(),
			"Press ctrl+c to exit...",
		),
	)
}

func main() {
	// TODO: get real Char from the dictionary
	// dataset := cjdict.GetChars()
	dataset := map[rune]cjdict.CjCode{
		'晶': {Codes: []string{"aaa"}},
		'明': {Codes: []string{"ab"}},
	}
	pool := []rune{'晶', '明'}
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })

	char := pool[0]
	typer := cjtyper.New()
	typer.MarkWrongKey = true
	typer.SetCodes(dataset[char].Codes)
	typer.Focus()

	model := Model{
		dataset: dataset,
		pool:    pool,
		idx:     0,
		typer:   typer,
		prompt:  string(char),
	}
	if _, err := tea.NewProgram(model).Run(); err != nil {
		log.Fatalln(err)
	}
}
