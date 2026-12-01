package tui

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/loissascha/dzli/internal/favorites"
)

type favoritesModel struct {
	entries       []favorites.Entry
	cursor        int
	width, height int
	confirm       bool
	saving        bool
	selected      *favorites.Entry
	err           error
	message       string
	save          func([]favorites.Entry) error
}

type favoritesSaved struct {
	entries []favorites.Entry
	err     error
}

func Favorites(ctx context.Context, entries []favorites.Entry, save func([]favorites.Entry) error) (*favorites.Entry, error) {
	if err := RequireTerminal(); err != nil {
		return nil, err
	}
	model := favoritesModel{entries: entries, width: 80, height: 24, save: save}
	result, err := tea.NewProgram(model, tea.WithContext(ctx)).Run()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, err
	}
	final := result.(favoritesModel)
	return final.selected, final.err
}

func (m favoritesModel) Init() tea.Cmd { return nil }

func (m favoritesModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case favoritesSaved:
		m.saving = false
		if msg.err != nil {
			m.message = "Could not save: " + msg.err.Error()
		} else {
			m.entries = msg.entries
			if m.cursor >= len(m.entries) && m.cursor > 0 {
				m.cursor--
			}
			m.message = "Favorite removed."
		}
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		if m.saving {
			return m, nil
		}
		key := msg.String()
		if key == "ctrl+c" {
			m.err = context.Canceled
			return m, tea.Quit
		}
		if m.confirm {
			switch key {
			case "y", "Y":
				entries := append([]favorites.Entry{}, m.entries[:m.cursor]...)
				entries = append(entries, m.entries[m.cursor+1:]...)
				m.confirm = false
				m.saving = true
				m.message = "Saving…"
				return m, func() tea.Msg {
					return favoritesSaved{entries: entries, err: m.save(entries)}
				}
			case "n", "N", "esc", "q":
				m.confirm = false
			}
			return m, nil
		}
		switch key {
		case "q", "esc":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor+1 < len(m.entries) {
				m.cursor++
			}
		case "enter":
			if len(m.entries) > 0 {
				entry := m.entries[m.cursor]
				m.selected = &entry
				return m, tea.Quit
			}
		case "d", "delete":
			m.confirm = len(m.entries) > 0
		}
	}
	return m, nil
}

func (m favoritesModel) View() tea.View {
	var b strings.Builder
	b.WriteString("dzli · favorites\n\n")
	if len(m.entries) == 0 {
		b.WriteString("No favorites yet. Use dzli favorites add <host:port> --query-port <port>.\n")
	}
	rows := max(1, m.height-8)
	start := max(0, m.cursor-rows+1)
	end := min(len(m.entries), start+rows)
	for i := start; i < end; i++ {
		entry := m.entries[i]
		prefix := "  "
		if i == m.cursor {
			prefix = "> "
		}
		line := fmt.Sprintf("%s%s · %s (query %d)", prefix, entry.Name, entry.Address, entry.QueryPort)
		b.WriteString(lipgloss.NewStyle().MaxWidth(max(1, m.width)).Render(line) + "\n")
	}
	if m.confirm {
		fmt.Fprintf(&b, "\nRemove %q? y / n", m.entries[m.cursor].Name)
	} else {
		b.WriteString("\n↑/↓ or j/k select · enter connect · d remove · q quit")
	}
	if m.message != "" {
		b.WriteString("\n" + m.message)
	}
	v := tea.NewView(b.String())
	v.AltScreen = true
	return v
}
