---
id: 01MAYSJ6Z7QWBFFHHW58NP4YQC
title: "Kleine Pfad- und Loeschfehler: Projektname mit Klammern, /archive/ im Pfad, Loeschen im TUI"
status: optimize
ready: true
creator: alex
assignee: Sascha
goal: "jaira arbeitet in jedem Projektordner gleich, und Loeschen warnt ueberall."
context: |-
  Gefunden beim Vergleich mit PR 392 (kinan9011, 2026-12-28), auf master im Code nachgelesen, nicht nachgestellt. Der PR hat eine eigene Loesung; sie ist Vorlage, uebernommen wird nur dieses Stueck, mit Nennung im Commit.
  1. core/lane/lane.go (z.B. Zeile 633) sucht mit filepath.Glob ueber den ganzen Pfad: heisst der Projektordner 'app [neu]', findet jaira die eigenen Lanes nicht. Ebenso boards.go, share.go.
  2. core/link/link.go PlaceOf: '/archive/' irgendwo im Pfad gilt als Archiv, auch wenn das Projekt selbst in so einem Ordner liegt. Ebenso internal/cli/tickets.go.
  3. core/lane/order.go: 'lanes remove' loescht <id>.md und uebergeht 'nicht gefunden'; eine Lane in einer anders benannten Datei bleibt.
  4. internal/tui/model.go (etwa 2937): Loeschen im Board prueft nicht, ob andere Tickets darauf zeigen; 'jaira delete' tut es.
  5. core/selfupdate/cache.go Stale: eine Pruefung mit Datum in der Zukunft wird nie erneuert.
definition-of-done: "Je Punkt 1 bis 5 ein Test, der vorher rot ist"
tags:
  - core
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T17:00:57Z
updated-at: 2026-12-28T18:18:06Z
updated-by: Sascha
claimed-by: NVV6MG-2802896
claimed-at: 2026-12-28T17:34:09Z
outcome-what: "Fuenf Pfad- und Loeschfehler behoben: Ordnernamen werden aufgelistet statt als Muster gelesen; der Ort eines Tickets kommt aus den Ordnern direkt ueber der Datei; 'lanes remove' loescht die Datei, die die Lane haelt; X im TUI verweigert, wenn andere Tickets darauf zeigen; eine Release-Pruefung aus der Zukunft wird erneuert, das Kind wird abgeholt. Geprueft: Nebenlaeufigkeit, Fehlerwege, ungewoehnliche Eingaben, Rechte."
outcome-why: "In Projektordnern mit [ oder unter archive/ verhielt jaira sich falsch, und das Board loeschte ohne die Pruefung der CLI."
outcome-resolves: "Punkte 1 bis 5 des Tickets; 1, 3 und 5 aus PR 392 uebernommen, 2 und 4 selbst gebaut."
executed-by: opus-5-6 medium
review-summary: "none"
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Kleine Pfad- und Loeschfehler: Projektname mit Klammern, /archive/ im Pfad, Loeschen im TUI

## Definition of Done

- [x] Je Punkt 1 bis 5 ein Test, der vorher rot ist
  proof: 1 core/lane/folder_name_test.go TestLanesAreReadFromTheirOwnFolderWhateverItsNameIs, core/session/load_test.go; 2 core/link/place_test.go, internal/cli/filedaway_test.go; 3 core/lane/remove_test.go TestRemoveDeletesTheFileThatHoldsTheLane; 4 internal/tui/delete_test.go TestDeleteRefusesATicketOthersPointAt; 5 core/selfupdate/cache_test.go TestPollCacheReplacesAFutureTimestamp; alle gegen 07bbabdaa rot
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/NP4YQC.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 17:32 · Sascha** — Alex 2026-12-28: was sich aus PR 392 direkt uebernehmen laesst, jetzt uebernehmen. Weg: 'git cherry-pick -n -x <sha>' in dieser Reihenfolge (Ref refs/scratch/pr392 liegt lokal), .jaira/, core/web/ui/dist und die Notizen des PRs weglassen, Konflikte auf master aufloesen, dann mit dem urspruenglichen Autor committen (git commit --author), im Betreff die ID dieses Tickets, im Text 'cherry picked from <sha>, PR 392'. Erst lesen, dann uebernehmen: was nicht zu master passt, bleibt weg, mit Grund in einer Notiz. Commits: Punkt 1 und 3: 4c9dbd690 256406b28 56b10f77d f433c8c2e (d978406fb nur, soweit es nicht den Web-Editor betrifft); Punkt 5: ab54c23f9 und dazu 2aea8c7c8. Punkt 2 und 4 selbst bauen.
- **2026-12-28 17:34 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 17:56 · Sascha** — Aus PR 392 weggelassen: Web-Lane-Editor (web_config.go samt Tests), master hat keinen; .jaira/ und Notizen des PRs; der Test aus 2aea8c7c8 (startet eine umbenannte Kopie des Test-Binaries, die auf master wegen testing.Testing() nichts startet) - dafuer ein eigener kleiner Test. Remove: die Absage bei zwei Lane-Dateien steht jetzt vor dem Speichern von new-tickets, das es im PR noch nicht gab.
- **2026-12-28 17:56 · Sascha** — Entscheidungen: X im TUI verweigert wie 'jaira delete' (nennt die Tickets und den Weg mit --force), statt nur zu warnen; die Pruefung liegt jetzt in core/ticket ReferencesTo, erkennt auch ein Kuerzel statt der vollen ID. Geschwister von Punkt 1 mitbehoben: core/session Load, core/release Cut, selfupdate Sweep (Windows, nur mit go vet geprueft). Rot-Nachweis: alle neuen Tests gegen 07bbabdaa gelaufen, alle rot; ausgenommen der Zombie-Test, der die neue Funktion braucht.
- **2026-12-28 17:56 · Sascha** — waiting: Tests internal/tui und internal/cli (Hintergrundlauf) since 17:56
- **2026-12-28 18:16 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 18:17 · Sascha** — critique: core/release/notes/NP4YQC.md nennt den abgeholten Kindprozess von jaira web nicht - Zeile ergaenzen. Sonst nichts: weitere Stellen mit <id>.md (share.go, corrections.go, lane.go:974) schreiben oder pruefen ausgelieferte Dateien und loeschen nichts.
- **2026-12-28 18:17 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 18:17 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 18:18 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
