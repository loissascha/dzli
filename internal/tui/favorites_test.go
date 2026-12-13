package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/loissascha/dzli"
)

func key(s string) tea.KeyPressMsg { return tea.KeyPressMsg{Code: rune(s[0]), Text: s} }

func TestDeletionRequiresConfirmationAndSuccessfulSave(t *testing.T) {
	saves := 0
	m := favoritesModel{
		entries: []dzli.Favorite{{Name: "A"}, {Name: "B"}},
		remove:  func(string) error { saves++; return errors.New("disk full") },
	}
	updated, _ := m.Update(key("d"))
	m = updated.(favoritesModel)
	if !m.confirm || saves != 0 {
		t.Fatal("delete did not wait for confirmation")
	}
	updated, _ = m.Update(key("n"))
	m = updated.(favoritesModel)
	if m.confirm || len(m.entries) != 2 || saves != 0 {
		t.Fatal("cancel changed favorites")
	}
	updated, _ = m.Update(key("d"))
	m = updated.(favoritesModel)
	updated, save := m.Update(key("y"))
	m = updated.(favoritesModel)
	if !m.saving || save == nil || saves != 0 {
		t.Fatal("save should run outside Update")
	}
	updated, _ = m.Update(save())
	m = updated.(favoritesModel)
	if saves != 1 || len(m.entries) != 2 || m.message == "" {
		t.Fatal("failed save removed favorite")
	}
}

func TestFavoriteCountsAsyncRefreshAndRemoval(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{}, 4)
	m := favoritesModel{
		ctx: ctx, width: 120, height: 24,
		query: func(ctx context.Context, target dzli.Target) (dzli.ServerInfo, error) {
			started <- struct{}{}
			<-ctx.Done()
			return dzli.ServerInfo{}, ctx.Err()
		},
	}
	for i := range 6 {
		m.entries = append(m.entries, dzli.Favorite{
			Name:   fmt.Sprintf("Server %d", i),
			Target: dzli.Target{Address: fmt.Sprintf("localhost:%d", 2302+i), QueryPort: 27016},
		})
	}
	updated, cmd := m.Update(refreshFavorites{})
	m = updated.(favoritesModel)
	batch := cmd().(tea.BatchMsg)
	if len(batch) != 4 || len(m.queue) != 2 {
		t.Fatal("queries were not limited to four")
	}
	results := make(chan tea.Msg, 4)
	for _, command := range batch {
		go func(command tea.Cmd) { results <- command() }(command)
	}
	for range 4 {
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatal("query did not start")
		}
	}
	updated, _ = m.Update(key("j"))
	m = updated.(favoritesModel)
	if m.cursor != 1 || !strings.Contains(m.View().Content, "Players: …") {
		t.Fatal("list not navigable while queries pending")
	}
	oldCtx, generation := m.queryContext, m.generation
	initial := m.entries
	m.load = func() ([]dzli.Favorite, error) {
		entries := append([]dzli.Favorite{}, initial...)
		entries[1].Name = "Renamed externally"
		return entries, nil
	}
	updated, reload := m.Update(key("r"))
	updated, _ = updated.Update(reload())
	m = updated.(favoritesModel)
	if oldCtx.Err() == nil || m.cursor != 1 || m.generation == generation || m.entries[1].Name != "Renamed externally" {
		t.Fatal("refresh did not cancel old work or preserve selection")
	}
	for range 4 {
		select {
		case result := <-results:
			updated, cmd = m.Update(result)
			m = updated.(favoritesModel)
			if cmd != nil || len(m.counts) != 0 {
				t.Fatal("stale result changed refreshed state")
			}
		case <-time.After(time.Second):
			t.Fatal("old query was not cancelled")
		}
	}
	target := m.entries[1].Target
	updated, _ = m.Update(favoriteInfo{target: target, generation: m.generation, info: dzli.ServerInfo{Players: 42, MaxPlayers: 60}})
	m = updated.(favoritesModel)
	if m.cursor != 1 || !strings.Contains(m.View().Content, "Players: 42/60") {
		t.Fatal("result did not update in place")
	}
	updated, _ = m.Update(favoriteInfo{target: target, generation: m.generation, err: errors.New("timeout")})
	m = updated.(favoritesModel)
	if !strings.Contains(m.View().Content, "Players: Unavailable") {
		t.Fatal("failure not displayed")
	}
	removed := m.entries[0].Target
	updated, _ = m.Update(favoritesSaved{entries: m.entries[1:]})
	m = updated.(favoritesModel)
	updated, _ = m.Update(favoriteInfo{target: removed, generation: m.generation})
	m = updated.(favoritesModel)
	if _, ok := m.counts[removed]; ok {
		t.Fatal("late result restored removed favorite")
	}
	cancel()
	if m.queryContext.Err() == nil {
		t.Fatal("page cancellation did not reach queries")
	}
}
