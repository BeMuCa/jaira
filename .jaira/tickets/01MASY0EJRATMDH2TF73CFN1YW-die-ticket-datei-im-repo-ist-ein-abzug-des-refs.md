---
id: 01MASY0EJRATMDH2TF73CFN1YW
title: "Die Ticket-Datei im Repo ist ein Abzug des Refs: jaira schreibt sie beim Commit, die CI prueft sie"
status: in-progress
ready: true
creator: Sascha
goal: "Commits und PRs zeigen das Ticket neben dem Code, ohne dass jemand die Datei pflegt oder sie vom Ref abweicht."
context: |-
  Heute ist die Ticket-Datei Schreibort und Kopie zugleich. Kopien bleiben in git status liegen, und eine alte Kopie sieht aus wie der gueltige Stand.
  Zu bauen: jaira erzeugt die Datei beim Commit aus dem Ref, logbook und archive ebenso. Von Hand schreibt niemand hinein. Die CI prueft das.
  Rahmen (Entscheidung Alex 2026-12-26, Weg B, Ticket AMJB8G): geschrieben wird ein Ticket nur auf seinem Ref, einer git-Referenz unter refs/jaira/. Die Datei unter .jaira/tickets/ ist nur noch ein Abzug davon.
  Zwei Refs je Ticket: refs/jaira/tickets/<ID> ist der vom Remote bestaetigte Stand, refs/jaira-local/tickets/<ID> der sofortige (kommt mit MHERA9).
  Die CI darf nicht 'Datei gleich Ref' pruefen: der Ref laeuft nach dem Commit weiter (Notizen, Lanes), das waere fast immer rot. Pruefbar ist, ob die Datei ein Stand ist, den der Ref einmal hatte; das kann gitref.Had in core/gitref/gitref.go. So faellt eine von Hand geaenderte Datei auf, eine nur aeltere nicht.
  Im Plan zu klaeren:
  - Wer schreibt die Datei: ein git-Hook oder ein jaira-Befehl. Hooks kommen mit git clone nicht mit.
  - PRs aus einem Fork: das CI-Token darf dort nicht in den Branch schreiben, die CI kann nur pruefen. Die Refs muss sie vom Remote des Boards holen.
  - Refs gelandeter Tickets loescht 'jaira snapshot'. Ohne Ref darf die Pruefung nicht rot werden.
  Loest ab: DPSFGE (Ticket-Kopien in git status) und JDFAGN (Idee, Datei erst ab signoff; diese Regel hat Alex am 2026-12-26 ersetzt).
  Nicht ohne das Migrations-Ticket ausliefern, das diesem folgt: sonst gehen Aenderungen verloren, die nur in vorhandenen Dateien stehen.
definition-of-done: "Ein Commit mit Code traegt die Ticket-Datei im Stand des Refs, ohne Handarbeit; Test"
tags:
  - concurrency
  - ci
blocked-by:
  - 01MASY0ABFWQ2FWCFGXXJ1ZPNG
related:
  - 01M4TRC37SNBER05X090DPSFGE
  - 01MAFVBRSS1BA83MVN84JDFAGN
follows: 01M5GFB0CEC5NVDXHQWSAMJB8G
commits:
  - faf9694dce1e033fe2c515132f6419790308e119
created-at: 2026-12-26T19:42:26Z
updated-at: 2026-12-28T05:05:00Z
assignee: alex
assigned-by: alex
updated-by: alex
claimed-by: NVV6MG-1682294
claimed-at: 2026-12-28T04:43:05Z
executed-by: opus-5-6 medium
outcome-what: "Schreibbefehle schreiben das Ticket auf seinen Ref und lassen die Datei im Checkout liegen. Ein pre-commit- und ein post-commit-Hook, die claim, pull, take und share je Klon einrichten, legen die Ticket-Datei im Stand des Refs in jeden Commit mit Code; 'jaira export <id>' tut es von Hand. logbook, archive und reject schreiben aus dem Ref. Die CI (scripts/check-ticket-refs.sh) lehnt eine Ticket-Datei ab, die nie ein Stand ihres Refs war."
outcome-why: "Datei und Ref waren zwei Stellen fuer dasselbe Ticket und liefen auseinander; jemand musste die Datei pflegen und mitcommitten. Jetzt gibt es eine Stelle, und die Datei ist ein Abzug davon."
outcome-resolves: "Ein PR zeigt das Ticket neben dem Code, ohne dass jemand die Datei anfasst, und git status bleibt nach jaira-Befehlen sauber."
review-summary: "internal/cli/export.go:115 ticketsOfCommit takes every staged ticket file, also while a merge is committed (MERGE_HEAD): the files master brings are rewritten to their newest ref state and land in this branch's diff - during a merge take only the ticket the branch is named after; internal/cli/export.go ensureCommitHooks tells to add 'jaira export --hook pre-commit' to a foreign hook: under husky (sh -e) or without jaira on a teammate's machine it stops the commit, and a board in a subdirectory is not found - print 'jaira [-C ./dir] export --hook pre-commit || true'; scripts/check-ticket-refs.sh says only 'edited' for a state that was committed offline and never sent - name that case in the message"
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Die Ticket-Datei im Repo ist ein Abzug des Refs: jaira schreibt sie beim Commit, die CI prueft sie

## Definition of Done

- [x] Ein Commit mit Code traegt die Ticket-Datei im Stand des Refs, ohne Handarbeit; Test
  proof: internal/cli/export_test.go:75 TestACommitWithCodeCarriesTheTicketFile
- [x] logbook und archive schreiben ihre Datei aus dem Ref; Test
  proof: internal/cli/export_test.go:370 TestLogbookAndArchiveWriteTheRefsState
- [x] Die CI wird rot, wenn eine Ticket-Datei nie ein Stand ihres Refs war, und bleibt gruen, wenn der Ref nur weitergelaufen oder schon geloescht ist; die Faelle sind getestet, auch fuer einen PR aus einem Fork
  proof: scripts/check_ticket_refs_test.go:14 TestCheckTicketRefs (je Fall auch aus einem Fork); Job ticket-refs in .github/workflows/ci.yaml
- [x] In einem Checkout, der das Ticket nicht bearbeitet, hinterlaesst kein jaira-Befehl eine Ticket-Datei in git status; Test
  proof: internal/cli/export_test.go:348 TestNoCommandTouchesTheTicketFileOfAnotherCheckout, internal/cli/export_test.go:401 TestCreateWithoutANetworkLeavesNoFile
- [x] CLAUDE.md (Satz 'Storage: Markdown with frontmatter, inside the repo'), der Agenten-Block und die Rollen beschreiben den neuen Weg
  proof: CLAUDE.md:14, core/board/announce.go:135, core/role/builtin/jaira-role-lane/SKILL.md:99; core/board TestAgentNoteNamesProofAndTheUnsharedBoardCaveat
- [ ] go test fuer die beruehrten Pakete gruen, mit -race; Release-Notiz unter core/release/notes/<ID>.md
- [x] Der Hook schreibt nie ueber einen fremden pre-commit-Hook und haelt keinen Commit auf: ohne jaira, ohne Ref, auf einem privaten Board und bei Fehlern geht der Commit durch; Test
  proof: internal/cli/export_test.go:272 TestAForeignHookIsLeftAlone, internal/cli/export_test.go:233 TestTheHookNeverStopsACommit
- [x] Auch 'git commit <pfad>' und 'git commit -a' tragen die Ticket-Datei, und danach ist git status sauber; auch in einem verknuepften Worktree und mit Leerzeichen im Pfad; Test
  proof: internal/cli/export_test.go:75 TestACommitWithCodeCarriesTheTicketFile, internal/cli/export_test.go:120 TestTheHookWorksInALinkedWorktreeWithASpaceInItsPath
- [x] Was nur in einer Ticket-Datei steht, geht nicht verloren: der naechste Schreibbefehl nimmt es auf den Ref, der Hook hebt die Datei vorher auf; Test
  proof: internal/cli/export_test.go:309 TestWhatOnlyTheFileHoldsIsNotLost

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/refsync Base: liefert den Ref-Stand auch, wenn die Datei ihm gleicht; nur eine Datei mit etwas, was der Ref nie hatte, bleibt Grundlage. core/ticket mutate: schreibt dann nur den Ref, die Datei bleibt liegen; fileAway schreibt aus dem Ref
- [x] Die uebrigen Schreiber von Ticket-Dateien durchgehen: takeMerged, TakeRefused (fetch), create ohne Netz, sendFile; keiner aendert eine Kopie in einem fremden Checkout
- [x] Befehl 'jaira export [id...]': schreibt Ticket-Dateien aus dem Ref und stellt sie in den Index; --hook waehlt selbst: Ticket des Branches und Ticket-Dateien im Index; nur wenn der Commit Code traegt
- [x] pre-commit- und post-commit-Hook je Klon einrichten (claim, pull, take, move, share), fremde Hooks und core.hooksPath ausserhalb von .git nie anfassen; Fehler halten keinen Commit auf
- [x] scripts/check-ticket-refs.sh mit Test und CI-Job: rot bei einem Stand, den der Ref nie hatte; gruen bei altem Stand, fehlendem Ref, Fork; an den letzten echten PRs dieses Repos gegenpruefen
- [x] CLAUDE.md, core/agentfile, Rollen, README, docs/COMMANDS.md, docs/AGENTS.md, Release-Notiz, shipped.sha256

## Progress
- **2026-12-28 04:13 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 04:16 · alex** — Offene Entscheidungen vor dem Plan: keine fuer eine Person. Aus dem Code entschieden: (1) Wer schreibt die Datei: ein pre-commit-Hook, den jaira je Klon selbst einrichtet (bei claim/pull/take/move/share), nach dem Vorbild des Merge-Treibers (internal/cli/share.go bindDriverIfShared, meldet sich laut); commit-msg geht nicht, git hat den Baum da schon geschrieben. Ein fremder Hook wird nie angefasst, jaira nennt dann die Zeile. Dahinter liegt ein Befehl, der auch von Hand geht. (2) Schreibbefehle fassen eine vorhandene Datei auf einem Ref-Board nicht mehr an; nur wenn sie etwas haelt, was der Ref nie hatte, bleibt es beim alten Weg, damit nichts verloren geht (Rest: MRBFRQ). (3) CI-Pruefung als Shell-Skript neben check-ticket-commits.sh, Refs vom Repo des PR-Ziels, ohne Schreibrecht, also auch fuer Forks. (4) pull und take legen weiter eine Datei an: sie sagen, dass dieser Checkout das Ticket bearbeitet.
- **2026-12-28 04:17 · alex** — worked: pre-process on opus-5-6 medium (by jaira move)
- **2026-12-28 04:37 · alex** — Stand 04:38: Kern, 'jaira export', beide Hooks und scripts/check-ticket-refs.sh stehen, mit Tests. Herausgefunden: (a) 'git commit <pfad>' nimmt einen eigenen Index, darum der zweite Hook post-commit; (b) ein Worktree eines geteilten Boards ohne Ticket-Datei nutzt das Board des Haupt-Checkouts, pull schrieb die Datei dorthin - jetzt in den Worktree (Store.InTree); (c) die CI-Pruefung an den letzten 14 gemergten PRs und 12 Branches: alles gruen; auf master hat sie 3 alte Dateien ohne Ref-Stand gefunden (01M11YYQ, 01M11YYR, 01M263PX), das ist MRBFRQ. Verworfen: Tickets des Hooks ueber claimed-by finden - die Session-ID enthaelt die ppid und ist je Bash-Aufruf eine andere. Offen: Texte, Suite.
- **2026-12-28 05:02 · alex** — in-progress: alles gebaut. Von der vollen cli-Suite fielen 9 Tests; 2 davon waren echte Fehler dieser Aenderung und sind behoben: 'jaira reject' mit Datei hier lehnte sich selbst ab (Store.holdWhere), und die Webseite meldete ein verlorenes Rennen als gesendet, weil sendFile die Datei statt des Geschriebenen verglich. Neu dazu: 'jaira create' ohne Netz laesst keine Datei mehr liegen (newOnRef). Grenze, dokumentiert: ein zweites Ticket auf demselben Branch braucht einmal 'jaira export <id>'.
- **2026-12-28 05:02 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 05:03 · alex** — critique (Runde 1), 3 Funde: (1) beim Commit eines Merges mit Konflikt nahm der Hook alle Ticket-Dateien aus master mit und hob sie auf ihren neuesten Stand - fremde Tickets im Diff des Branches; nur noch das Ticket des Branches. (2) Die Zeile fuer einen fremden Hook hielt unter husky oder ohne jaira auf dem Rechner den Commit auf und fand ein Board im Unterordner nicht. (3) Die CI-Meldung nennt den Fall 'offline committet, nie gesendet' nicht. Stehen gelassen: Hook nennt den Pfad des Programms, wie beim Merge-Treiber, mit jaira aus dem PATH als Ersatz.
- **2026-12-28 05:03 · alex** — worked: critique on opus-5-6 medium (by jaira move)
