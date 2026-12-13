package tui

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/loissascha/dzli"
)

type favoritesModel struct {
	entries       []dzli.Favorite
	cursor        int
	width, height int
	confirm       bool
	saving        bool
	selected      *dzli.Favorite
	err           error
	message       string
	remove        func(string) error
	load          func() ([]dzli.Favorite, error)
	ctx           context.Context
	query         func(context.Context, dzli.Target) (dzli.ServerInfo, error)
	counts        map[dzli.Target]favoriteInfo
	queue         []dzli.Favorite
	generation    int
	cancelQueries context.CancelFunc
	queryContext  context.Context
}

type refreshFavorites struct{}

type favoritesLoaded struct {
	entries []dzli.Favorite
	err     error
}

type favoriteInfo struct {
	target     dzli.Target
	generation int
	info       dzli.ServerInfo
	err        error
}

type favoritesSaved struct {
	entries []dzli.Favorite
	err     error
}

func Favorites(ctx context.Context, entries []dzli.Favorite, client *dzli.Client) (*dzli.Favorite, error) {
	if err := RequireTerminal(); err != nil {
		return nil, err
	}
	programCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	model := favoritesModel{entries: entries, width: 80, height: 24, remove: client.RemoveFavorite, load: client.Favorites, ctx: programCtx, query: client.QueryInfo}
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

func (m favoritesModel) Init() tea.Cmd {
	return func() tea.Msg { return refreshFavorites{} }
}

func (m *favoritesModel) refreshCounts() tea.Cmd {
	if m.query == nil {
		return nil
	}
	if m.cancelQueries != nil {
		m.cancelQueries()
	}
	m.queryContext, m.cancelQueries = context.WithCancel(m.ctx)
	m.generation++
	m.counts = make(map[dzli.Target]favoriteInfo)
	m.queue = append([]dzli.Favorite{}, m.entries...)
	var commands []tea.Cmd
	for range min(4, len(m.queue)) {
		commands = append(commands, m.nextQuery())
	}
	return tea.Batch(commands...)
}

func (m *favoritesModel) nextQuery() tea.Cmd {
	for len(m.queue) > 0 {
		entry := m.queue[0]
		m.queue = m.queue[1:]
		present := false
		for _, current := range m.entries {
			if current.Target == entry.Target {
				present = true
				break
			}
		}
		if !present {
			continue
		}
		ctx, query, generation := m.queryContext, m.query, m.generation
		return func() tea.Msg {
			info, err := query(ctx, entry.Target)
			return favoriteInfo{target: entry.Target, generation: generation, info: info, err: err}
		}
	}
	return nil
}

func (m favoritesModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case refreshFavorites:
		cmd := m.refreshCounts()
		return m, cmd
	case favoritesLoaded:
		m.saving = false
		if msg.err != nil {
			m.message = "Could not reload: " + msg.err.Error()
			return m, nil
		}
		m.message = ""
		if len(m.entries) > 0 {
			for i, entry := range msg.entries {
				if entry.Address == m.entries[m.cursor].Address {
					m.cursor = i
					break
				}
			}
		}
		m.entries = msg.entries
		m.cursor = max(0, min(m.cursor, len(m.entries)-1))
		cmd := m.refreshCounts()
		return m, cmd
	case favoriteInfo:
		if msg.generation != m.generation {
			return m, nil
		}
		for _, entry := range m.entries {
			if entry.Target == msg.target {
				m.counts[msg.target] = msg
				break
			}
		}
		cmd := m.nextQuery()
		return m, cmd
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
				entries := append([]dzli.Favorite{}, m.entries[:m.cursor]...)
				entries = append(entries, m.entries[m.cursor+1:]...)
				m.confirm = false
				m.saving = true
				m.message = "Saving…"
				return m, func() tea.Msg {
					return favoritesSaved{entries: entries, err: m.remove(m.entries[m.cursor].Address)}
				}
			case "n", "N", "esc", "q":
				m.confirm = false
			}
			return m, nil
		}
		switch key {
		case "r":
			if m.cancelQueries != nil {
				m.cancelQueries()
			}
			m.generation++
			m.saving = true
			m.message = "Refreshing…"
			return m, func() tea.Msg {
				entries, err := m.load()
				return favoritesLoaded{entries: entries, err: err}
			}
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
		players := "…"
		if result, ok := m.counts[entry.Target]; ok {
			if result.err != nil {
				players = "Unavailable"
			} else {
				players = fmt.Sprintf("%d/%d", result.info.Players, result.info.MaxPlayers)
			}
		}
		line := fmt.Sprintf("%s%s · Players: %s · %s (query %d)", prefix, entry.Name, players, entry.Address, entry.QueryPort)
		b.WriteString(lipgloss.NewStyle().MaxWidth(max(1, m.width)).Render(line) + "\n")
	}
	if m.confirm {
		fmt.Fprintf(&b, "\nRemove %q? y / n", m.entries[m.cursor].Name)
	} else {
		b.WriteString("\n↑/↓ or j/k select · enter connect · r refresh · d remove · q quit")
	}
	if m.message != "" {
		b.WriteString("\n" + m.message)
	}
	v := tea.NewView(b.String())
	v.AltScreen = true
	return v
}
