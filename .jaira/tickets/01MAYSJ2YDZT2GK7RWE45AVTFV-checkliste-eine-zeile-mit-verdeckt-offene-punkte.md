---
id: 01MAYSJ2YDZT2GK7RWE45AVTFV
title: "Checkliste: eine Zeile mit # verdeckt offene Punkte vor dem Tor"
status: testing
ready: true
creator: alex
assignee: Sascha
goal: Kein offener Punkt der Definition of Done bleibt ungezaehlt.
context: |-
  core/ticket/schema.go, checklistUnder: jede Zeile, die mit '#' anfaengt, gilt als Ueberschrift und beendet die Liste. Steht unter der Definition of Done '#79 ist die Ursache', zaehlen die offenen Punkte darunter nicht, und das Ticket kommt durch das Tor.
  Dazu: eine Zeile 'proof:' in einer spaeteren Notiz ohne Ueberschrift dazwischen ersetzt den Beleg des letzten Punkts.
  Gefunden beim Vergleich mit PR 392 (kinan9011, 2026-12-28), auf master im Code nachgelesen, nicht nachgestellt. Der PR hat eine eigene Loesung; sie ist Vorlage, uebernommen wird nur dieses Stueck, mit Nennung im Commit. Dort: core/ticket/sections.go.
definition-of-done: "Nur eine echte Markdown-Ueberschrift ('#' bis '######' mit Leerzeichen) beendet die Liste; '#79 ...' nicht; Test"
tags:
  - core
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T17:00:53Z
updated-at: 2026-12-28T18:27:28Z
updated-by: Sascha
claimed-by: NVV6MG-2771529
claimed-at: 2026-12-28T17:30:07Z
executed-by: opus-5-6 medium
outcome-what: "The checklist walk of PR 392 (kinan9011) decides which section a line stands in, for every reader and writer in core/ticket. On top: a proof counts only right below its item, indented text of an item is no heading, and resume, show --notes-last and the cockpit read notes to the next '## '."
outcome-why: "Any line starting with # ended a checklist, so open items below '#79 is the cause' were not counted and the ticket passed the gate; a proof: line in a later remark replaced the evidence."
outcome-resolves: "Open items below such a line, a subheading, a code comment or an item's own text are counted. Checked: unusual input (CRLF, fences, 200k fence lines, glued names), old against new on 986 real tickets without a difference; error paths, concurrency and permissions: nothing changed, the code is pure string work inside the existing lock."
review-summary: none
review-gaps: "removed sectionLine.sub (written, never read) and the four exported heading lists nothing outside core/ticket used any more; the body walk already runs once per ticket. Left: ParsePlanItems and its siblings, used by tests and the CLI"
---

# Checkliste: eine Zeile mit # verdeckt offene Punkte vor dem Tor

## Definition of Done

- [x] Nur eine echte Markdown-Ueberschrift ('#' bis '######' mit Leerzeichen) beendet die Liste; '#79 ...' nicht; Test
  proof: core/ticket/sections.go scanSections; TestSectionsOfHeadings ('hash reference between items', 'comment in an item', fences), TestAnOpenBoxBelowAPlanOrDoneLineAlwaysBlocks
- [x] Eine 'proof:'-Zeile gilt nur direkt unter ihrem Punkt; Test
  proof: core/ticket/schema.go checklistIn; TestSectionsOfHeadings ('proof below a remark', 'second proof', 'proof stays with its item')
- [x] Alle Stellen, die Abschnitte lesen oder schreiben, benutzen dieselbe Regel
  proof: checklists read and written: scanSections (TestCheckboxReadersAndWritersAgree); notes: ticket.NoteSpan in AppendNote, Notes, internal/cli progressNotes and trimNotes (TestNotesAreReadPastALineThatIsNoSection); cockpit hooks/board.ts NOTES_END
- [x] core/release/notes/<ID>.md sagt, dass offene Tickets dadurch abgelehnt werden koennen
  proof: core/release/notes/5AVTFV.md, first line

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 17:30 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 17:31 · Sascha** — decision (worker 2026-12-28): one rule, ticket.Heading: column 0, 1-6 '#', space or tab, then text. Column 0 because jaira itself indents a line to make it plain text (AppendNote, AddItem); an indented '# comment' in an item no longer ends the list. The Progress section keeps ending only at '## ' (level 2), as Notes always read it: a stored note on this board has '# Prompt' at column 0. Proof counts only on the line right below its item, the line SetItemProof writes. Not covered: a '# comment' at column 0 inside a code fence still ends the list; the criterion defines the rule by its line, and fences need a parser of their own (PR 392 has one).
- **2026-12-28 17:32 · Sascha** — Alex 2026-12-28: was sich aus PR 392 direkt uebernehmen laesst, jetzt uebernehmen. Weg: 'git cherry-pick -n -x <sha>' in dieser Reihenfolge (Ref refs/scratch/pr392 liegt lokal), .jaira/, core/web/ui/dist und die Notizen des PRs weglassen, Konflikte auf master aufloesen, dann mit dem urspruenglichen Autor committen (git commit --author), im Betreff die ID dieses Tickets, im Text 'cherry picked from <sha>, PR 392'. Erst lesen, dann uebernehmen: was nicht zu master passt, bleibt weg, mit Grund in einer Notiz. Commits: 1e2f8b84f 1b0a1a376 304455b15 a14313e1b 688b61994.
- **2026-12-28 17:49 · Sascha** — decision (worker 2026-12-28): Alex' note outranks my first note: the five commits of PR 392 are on the branch with their author, adapted to master; my own Heading rule is dropped. Replaced by theirs: subheadings stay in their section, '#' in a code fence is no heading, indented headings count. Left out: ReadsAsStructure, core/edit, the web board's move panel (not on master); the PR's StripChecklistSections that keeps prose in the detail view (a UI change of its own); its notes and tickets. Added on top: a proof counts only on the line right below its item (theirs still took one after a remark); text indented inside a list item is no heading unless it names a checklist ('  # install' below a criterion hid the next one, and jaira dod --add writes exactly that); jaira resume, show --notes-last and the cockpit read notes to the next '## '. Compared old against new on 986 real tickets of this machine: no list changed.
- **2026-12-28 17:49 · Sascha** — waiting: go tests, cockpit tests and web build (background, load 25) since 17:49
- **2026-12-28 18:06 · Sascha** — waiting: go tests in three small parts, cockpit and page tests (all queued behind other repositories) since 18:06. Before: internal/cli ran into go test's 10 minute limit with no failing test; now -timeout 40m as in CI.
- **2026-12-28 18:15 · Sascha** — testing scope (teamlead 2026-12-28): the machine is full, so run here only the tests written or changed plus core/ticket, core/gate, core/move. NOT run here: the wide internal/cli, cockpit and page runs; the pull request's CI runs the whole suite on three systems, and the teamlead merges only when it is green.
- **2026-12-28 18:25 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 18:26 · Sascha** — critique: nothing to send back. Weighed: the walk is larger than a one-line heading rule, but the person chose the PR's version and its tests hold the cases; the note reader is one function (ticket.NoteSpan) for core and CLI.
- **2026-12-28 18:26 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 18:27 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
