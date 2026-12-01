// Package workshop inspects Steam-owned downloads and stages launcher-owned links.
package workshop

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/loissascha/dzli/internal/server"
	"github.com/loissascha/dzli/internal/steam"
	"github.com/loissascha/dzli/internal/vdf"
)

type Item struct {
	Mod    server.Mod
	Path   string
	Ready  bool
	Reason string
	// Known means Steam records this item locally, not that the current account
	// is subscribed. InspectionFailed prevents suggesting subscriptions when
	// local state could not be read reliably.
	Known            bool
	InspectionFailed bool
}

func (i Item) NeedsSubscriptionGuidance() bool {
	return !i.Ready && !i.Known && !i.InspectionFailed
}

type Snapshot struct {
	Items []Item
}

func (s Snapshot) NeedsSubscriptionGuidance() bool {
	for _, item := range s.Items {
		if item.NeedsSubscriptionGuidance() {
			return true
		}
	}
	return false
}

func (s Snapshot) Ready() bool {
	for _, item := range s.Items {
		if !item.Ready {
			return false
		}
	}
	return true
}

// Inspect uses Steam's installed/details manifest entries, not folder existence
// alone. It cannot prove freshness against the Workshop service or a server's
// pinned version. Steam must be online and allowed to finish its own updates.
func Inspect(libraries []string, mods []server.Mod) Snapshot {
	type libraryState struct {
		path string
		app  vdf.Object
		err  error
	}
	states := make([]libraryState, 0, len(libraries))
	for _, library := range libraries {
		doc, err := vdf.Read(filepath.Join(library, "steamapps", "workshop", "appworkshop_"+steam.AppID+".acf"))
		app := doc.Child("appworkshop")
		if err == nil && app.Get("appid") != steam.AppID {
			err = fmt.Errorf("invalid Workshop app ID")
		}
		states = append(states, libraryState{library, app, err})
	}
	snapshot := Snapshot{Items: make([]Item, 0, len(mods))}
	for _, mod := range mods {
		id := strconv.FormatUint(mod.ID, 10)
		item := Item{Mod: mod, Reason: "no local Steam item record; subscription may be needed"}
		for _, state := range states {
			path := filepath.Join(state.path, "steamapps", "workshop", "content", steam.AppID, id)
			if state.err != nil {
				if !os.IsNotExist(state.err) {
					item.InspectionFailed = true
					if !item.Known {
						item.Reason = "cannot read Workshop manifest: " + state.err.Error()
					}
				} else if info, err := os.Stat(path); err == nil && info.IsDir() {
					if !item.Known && !item.InspectionFailed {
						item.Reason = "files exist but Steam has no installation manifest; subscription may be needed"
					}
				}
				continue
			}
			installed := state.app.Child("workshopitemsinstalled").Child(id)
			if installed == nil {
				if state.app.Child("workshopitemdetails").Child(id) != nil && !item.Known {
					item.Known = true
					item.Reason = "Steam records this item but installation is incomplete; check Steam Downloads"
				}
				continue
			}
			item.Known = true
			item.Path = path
			item.Reason = readyReason(state.app, installed, id, path)
			if item.Reason == "" {
				item.Ready = true
				break
			}
		}
		snapshot.Items = append(snapshot.Items, item)
	}
	return snapshot
}

func readyReason(app, installed vdf.Object, id, path string) string {
	for _, flag := range []string{"needsupdate", "needsdownload"} {
		if value := app.Get(flag); value != "" && value != "0" {
			return "Steam reports pending Workshop updates; check Steam Downloads"
		}
	}
	if toDownload, err := strconv.ParseUint(app.Get("bytestodownload"), 10, 64); err == nil && toDownload > 0 {
		downloaded, _ := strconv.ParseUint(app.Get("bytesdownloaded"), 10, 64)
		if downloaded < toDownload {
			return "Steam is downloading Workshop content"
		}
	}
	if toStage, err := strconv.ParseUint(app.Get("bytestostage"), 10, 64); err == nil && toStage > 0 {
		staged, _ := strconv.ParseUint(app.Get("bytesstaged"), 10, 64)
		if staged < toStage {
			return "Steam is installing Workshop content"
		}
	}
	manifest := installed.Get("manifest")
	if manifest == "" || manifest == "0" {
		return "Steam has not recorded a completed installation"
	}
	details := app.Child("workshopitemdetails").Child(id)
	if wanted := details.Get("manifest"); wanted != "" && wanted != "0" && wanted != manifest {
		return "installed Workshop version differs from Steam's expected version"
	}
	if update, err := strconv.ParseUint(details.Get("timeupdated"), 10, 64); err == nil {
		installedAt, _ := strconv.ParseUint(installed.Get("timeupdated"), 10, 64)
		if update > installedAt {
			return "Steam reports a newer Workshop item version"
		}
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return "installed Workshop files are missing"
	}
	meta, err := os.Stat(filepath.Join(path, "meta.cpp"))
	if err != nil || !meta.Mode().IsRegular() {
		return "mod metadata (meta.cpp) is missing"
	}
	entries, err := os.ReadDir(path)
	if err != nil || len(entries) < 2 {
		return "mod content is incomplete or unreadable"
	}
	return ""
}
