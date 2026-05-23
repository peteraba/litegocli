// Package browser implements litegocli's interactive schema browser. It is a
// small bubbletea program that lists tables on the left and shows column
// metadata on the right. Pressing Enter returns a `SELECT * FROM <name>`
// snippet to the REPL.
package browser

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/peter/litegocli/internal/db"
)

// Run launches the TUI and blocks until the user quits. The returned string is
// either empty (cancelled) or a SQL snippet the caller should pre-fill into
// the prompt.
func Run(schema *db.Schema) (string, error) {
	if schema == nil || len(schema.Tables) == 0 {
		return "", nil
	}
	m := initialModel(schema)
	prog := tea.NewProgram(m, tea.WithAltScreen())
	final, err := prog.Run()
	if err != nil {
		return "", err
	}
	if mm, ok := final.(model); ok && mm.chosen {
		return fmt.Sprintf("SELECT * FROM %s LIMIT 100;", mm.tables[mm.cursor].Name), nil
	}
	return "", nil
}

type model struct {
	tables []db.Table
	cursor int
	chosen bool
	filter string
	width  int
	height int
}

func initialModel(s *db.Schema) model {
	return model{tables: s.Tables}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc", "q":
			return m, tea.Quit
		case "enter":
			m.chosen = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.filtered())-1 {
				m.cursor++
			}
		case "/":
			// Toggle into filter mode by clearing and starting fresh
			m.filter = ""
		case "backspace":
			if len(m.filter) > 0 {
				m.filter = m.filter[:len(m.filter)-1]
			}
		default:
			if len(msg.String()) == 1 {
				m.filter += msg.String()
				m.cursor = 0
			}
		}
	}
	return m, nil
}

func (m model) filtered() []db.Table {
	if m.filter == "" {
		return m.tables
	}
	var out []db.Table
	f := strings.ToLower(m.filter)
	for _, t := range m.tables {
		if strings.Contains(strings.ToLower(t.Name), f) {
			out = append(out, t)
		}
	}
	return out
}

func (m model) View() string {
	tables := m.filtered()
	if m.cursor >= len(tables) {
		m.cursor = 0
	}

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("63"))
	selectedStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	dimStyle := lipgloss.NewStyle().Faint(true)

	var left strings.Builder
	left.WriteString(titleStyle.Render("Tables") + "\n")
	for i, t := range tables {
		marker := "  "
		name := t.Name
		if i == m.cursor {
			marker = "> "
			name = selectedStyle.Render(name)
		}
		fmt.Fprintf(&left, "%s%s\n", marker, name)
	}
	if len(tables) == 0 {
		left.WriteString(dimStyle.Render("(no matching tables)\n"))
	}

	var right strings.Builder
	right.WriteString(titleStyle.Render("Columns") + "\n")
	if len(tables) > 0 {
		t := tables[m.cursor]
		right.WriteString(dimStyle.Render(t.Type+" "+t.Name) + "\n")
		for _, c := range t.Columns {
			right.WriteString("  " + c + "\n")
		}
	}

	leftBox := lipgloss.NewStyle().Width(25).MarginRight(2).Render(left.String())
	rightBox := lipgloss.NewStyle().Render(right.String())
	body := lipgloss.JoinHorizontal(lipgloss.Top, leftBox, rightBox)

	footer := dimStyle.Render(
		"Enter: queue SELECT  •  /+text: filter  •  q/Esc: cancel" +
			fmt.Sprintf("    filter: %q", m.filter),
	)
	return body + "\n\n" + footer + "\n"
}
