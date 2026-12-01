package tui

import (
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/loissascha/dzli/internal/favorites"
)

func key(s string) tea.KeyPressMsg { return tea.KeyPressMsg{Code: rune(s[0]), Text: s} }

func TestDeletionRequiresConfirmationAndSuccessfulSave(t *testing.T) {
	saves := 0
	m := favoritesModel{
		entries: []favorites.Entry{{Name: "A"}, {Name: "B"}},
		save:    func([]favorites.Entry) error { saves++; return errors.New("disk full") },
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
