package link

import (
	"path/filepath"
	"testing"
)

// Where the project itself lives says nothing about the ticket.
func TestPlaceOfReadsOnlyTheFoldersAboveTheFile(t *testing.T) {
	for _, project := range []string{"/work/app", "/work/archive/app", "/work/logbook/tickets/app", "/work/.jaira/archive/app"} {
		for file, want := range map[string]Place{
			"tickets/x.md":             PlaceBoard,
			"archive/x.md":             PlaceArchive,
			"logbook/as-20260823/x.md": PlaceLogbook,
			"logbook/archive/x.md":     PlaceLogbook,
			"logbook/tickets/x.md":     PlaceLogbook,
			"sync/as-20260823/x.md":    PlaceLogbook,
		} {
			path := filepath.Join(project, ".jaira", file)
			if got := PlaceOf(path); got != want {
				t.Errorf("PlaceOf(%s) = %s, want %s", path, got, want)
			}
		}
	}
}
