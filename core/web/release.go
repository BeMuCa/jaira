package web

import (
	"net/http"

	"github.com/BeMuCa/jaira/core/release"
)

// Change is one line of a release's notes; Important is the "- ! " marker, a
// change the reader must act on.
type Change struct {
	Text      string `json:"text"`
	Important bool   `json:"important,omitzero"`
}

// ReleaseVersion is one release's notes.
type ReleaseVersion struct {
	Version string   `json:"version"`
	Changes []Change `json:"changes"`
}

// ReleaseInfo is what the page shows about the binary's release: its notes
// (newest first), how many of them nobody read yet, and a newer published
// release when the update check knows one. Unread is the same count the
// terminal board opens its notes with: the seen record is the one
// release.NotesSeen reads, so reading them in either clears both.
type ReleaseInfo struct {
	Current string `json:"current"`
	// Latest is set only when it is newer than Current.
	Latest string `json:"latest,omitzero"`
	// Since is the version the unread notes start after; Unread counts the
	// versions from the top of Notes that are new to the reader.
	Since  string           `json:"since,omitzero"`
	Unread int              `json:"unread"`
	Notes  []ReleaseVersion `json:"notes"`
}

func (h *Hub) handleRelease(w http.ResponseWriter, r *http.Request) {
	_, hd := h.repo(w, r.PathValue("repo"))
	if hd == nil {
		return
	}
	info := ReleaseInfo{Current: release.Current, Notes: []ReleaseVersion{}}
	if hd.StateDir != "" {
		var unread []release.Entry
		info.Since, unread = release.Pending(hd.StateDir)
		info.Unread = len(unread)
	}
	for _, e := range release.Notes() {
		v := ReleaseVersion{Version: e.Version, Changes: []Change{}}
		for _, c := range e.Changes {
			text, imp := release.Important(c)
			v.Changes = append(v.Changes, Change{Text: text, Important: imp})
		}
		if len(v.Changes) > 0 {
			info.Notes = append(info.Notes, v)
		}
	}
	if h.Latest != nil && release.Current != "dev" {
		if latest, ok := h.Latest(); ok && release.Newer(latest, release.Current) {
			info.Latest = latest
		}
	}
	writeJSON(w, http.StatusOK, info)
}

// handleReleaseSeen records the running version as read, the same file the
// terminal board writes when its notes are closed.
func (h *Hub) handleReleaseSeen(w http.ResponseWriter, r *http.Request) {
	_, hd := h.repo(w, r.PathValue("repo"))
	if hd == nil {
		return
	}
	if hd.StateDir != "" {
		_ = release.MarkNotesSeen(hd.StateDir)
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
