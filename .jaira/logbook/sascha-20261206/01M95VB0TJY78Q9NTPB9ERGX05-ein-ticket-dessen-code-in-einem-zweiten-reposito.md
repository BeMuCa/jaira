---
id: 01M95VB0TJY78Q9NTPB9ERGX05
title: "Ein Ticket, dessen Code in einem zweiten Repository liegt, kommt ohne Handarbeit nach done"
status: done
ready: true
creator: Sascha
assignee: Sascha
goal: "Commits, die in einem anderen Git-Repository als dem des Boards liegen, zaehlen fuer die Lane done; die Abnahme im Cockpit geht ohne 'jaira set <id> commits=' von Hand durch."
context: |-
  Heute: 'jaira move <id> --to done' (auch der Accept-Knopf im Cockpit) lehnt ab mit 'requires the commits that carry this change, and git has none', wenn der Code des Tickets in einem anderen Repository liegt als das Board.
  Grund: core/gate/gate.go (RequiresCommits, um Zeile 378) fragt nur DeriveCommits, und das sucht nur im Repository des Boards. Die Commits im zweiten Repository nennen die ID, aber dieses git sieht sie nicht.
  Die Meldung raet 'Commit the change with the ticket file alongside it' - im zweiten Repository gibt es keine Ticketdatei, der Rat fuehrt ins Leere.
  Ausloeser 06.12.: ein Ticket mit 15 Commits in einem eigenen Repository ohne Remote. Der Worker hat 'jaira set <id> commits=<15 shas>' von Hand gesetzt, erst dann ging die Abnahme.
  Arbeit ueber mehrere Repositories ist haeufig (Alex 06.12.), das ist kein Einzelfall.
  Vorschlag aus der anderen Session: Ticketfeld 'repo=<pfad>'. Offen: ein Pfad ist maschinenlokal und gehoert eigentlich nicht ins geteilte Ticket. Alternativen: Eintrag '<repo-name>@<sha>' in commits, oder die Ablehnung erkennt den Fall und nennt '--commits'.
definition-of-done: "Ein Ticket, dessen Commits nur in einem zweiten Repository liegen, erreicht done ohne 'jaira set commits=' von Hand; ein Test baut den Fall"
tags:
  - gates
  - cockpit
blocked-by: []
related: []
commits:
  - e153adb7dc0576f635d38666e1e35c949db7ed90
  - 864f14e787af59ad91c8e42005f270c7b4f7e5dd
  - 1886773d5b870f0e71e6653ea4b44cae41afc8f4
  - dfa1fab066dfb25fd08ef5c10e70b402ea69be5e
created-at: 2026-12-06T14:15:16Z
updated-at: 2026-12-06T15:23:49Z
updated-by: Sascha
claimed-by: NX2CFP-48999
claimed-at: 2026-12-06T14:57:33Z
outcome-what: "Neuer Flag 'jaira move <id> --commits-from <dir>': sucht im zweiten Repository Commits, die das Ticket nennen, und schreibt sie als '<repo>@<sha>' in commits; die done-Ablehnung nennt den Weg; Repo.Diff zeigt solche Eintraege als 'in repository <name>'. Plan-Pruefung greift zusaetzlich beim Agenten-Move in requires-human-exit-Lanes (signoff)."
outcome-why: "Code in einem zweiten Repository blockierte die Abnahme, bis jemand shas von Hand setzte; offene Plan-Schritte fielen erst der Person beim Accept auf."
outcome-resolves: DoD1 Test TestMoveToDoneWithCommitsFromASecondRepository; DoD2 gate.go Meldung; DoD3 go test gruen + Notiz; DoD4 TestUnfinishedPlanRefusedBeforeThePersonsLane
review-summary: "Full review of 4 commits (e153adb7d..dfa1fab06). New 'jaira move --commits-from <dir>': it runs the existing commit-message search (CommitsForTicket, ticket-file source skipped) in a second git repository and appends what it finds to commits: as '<repo>@<sha>', where <repo> is the directory name of that repository's main checkout (Unicode letters, marks, digits, .-_ kept). No local path is stored. The board's own repository is refused (exit 2), and finding nothing is exit 4 with a hint. The commits gate is satisfied because the list is no longer empty, and MergeCommits/StampCommits keep the foreign entries at logbook time. Repo.Diff and the TUI commit block (detail pane + signoff screen) show them as 'in repository <name>' next to the local stat. The gate refusal for missing commits now names --commits-from. Separately, the open-plan check now also refuses an agent's move into the lane a person accepts in (acceptsWork: requires-human-exit, not a question lane, no agentic lane after it before the terminal lane, i.e. signoff on this board), but not a person's own move and not an earlier checkpoint. Tests: commitsfrom_test (real second repo to done), foreign_test, plan_test, gitstat_test; go test on gate, gitrepo, cli, tui, ticket passes."
round: 4
back-from: testing
back-by: lane
back-count: 2
review-gaps: |-
  note: limit: --commits-from searches only the branch checked out in that directory (plain git log, same as the board's own derivation); commits on another branch there give 'no commit there names' - point the flag at the worktree of that branch
  note: limit: one repository under two directory names (two clones, NFC vs NFD) records two names for the same sha; the ticket notes accept this as a label-only duplicate
  note: limit: DoD 4 says signoff/human; the human lane (question lane) is left out on purpose, per the decision note of 14:23, and the plan check stays off there
test-verdict: "pass: round 3 delta - go test ./core/gitrepo ./internal/cli ./internal/tui ./core/gate rc=0, go vet clean; full suite green in round 2"
hunt-verdict: "pass: stop-after-fix, no hunt in round 3"
stop-after-fix: "true"
review-verdict: "accept: all four DoD items hold in the code and tests; no blocker found in gate, gitrepo, move flag or TUI display"
review-round: 4
review-verdict-gaps: |-
  note: limit: --commits-from searches only the branch checked out in that directory (plain git log, same as the board's own derivation); commits on another branch there give 'no commit there names' - point the flag at the worktree of that branch
  note: limit: one repository under two directory names (two clones, NFC vs NFD) records two names for the same sha; the ticket notes accept this as a label-only duplicate
  note: limit: DoD 4 says signoff/human; the human lane (question lane) is left out on purpose, per the decision note of 14:23, and the plan check stays off there
review-check: "1. mkdir /tmp/other && cd /tmp/other && git init -q && git commit -q --allow-empty -m \"fix(<ID>): code here\"  2. in a jaira repo with a test ticket <ID> that has no commits: jaira move <ID> --to backlog --commits-from /tmp/other  3. jaira show <ID> - the commits row shows 'other@<sha>'  4. jaira move <ID> --commits-from . - refused: 'that is the board's own repository'  5. on a ticket with an open plan step, an agent move to signoff is refused with plan_incomplete; the same move with --force or from the board is not  6. go test ./core/gate -run Plan ./internal/cli -run CommitsFrom - both pass"
---

# Ein Ticket, dessen Code in einem zweiten Repository liegt, kommt ohne Handarbeit nach done

## Definition of Done

- [x] Ein Ticket, dessen Commits nur in einem zweiten Repository liegen, erreicht done ohne 'jaira set commits=' von Hand; ein Test baut den Fall
  proof: internal/cli/commitsfrom_test.go TestMoveToDoneWithCommitsFromASecondRepository; core/gitrepo/foreign.go CommitsElsewhere
- [x] Findet jaira wirklich keine Commits, nennt die Ablehnung in einer Zeile auch den Weg fuer Code in einem anderen Repository
  proof: core/gate/gate.go:420 refusal names --commits-from; asserted in TestMoveToDoneWithCommitsFromASecondRepository
- [x] go test ./... gruen; Release-Notiz unter core/release/notes/<ID>.md
  proof: go test ./... exit 0; core/release/notes/ERGX05.md
- [x] Die Plan-Pruefung der Terminal-Lane (core/gate/gate.go ~496) greift auch beim Move nach signoff/human, damit der Worker die Ablehnung bekommt und nicht die Person bei der Abnahme; Fehlerklasse: Gate-Pruefungen, die nur an der Terminal-Lane stehen, aber vor der Personen-Lane fallen muessten - Klasse getestet, Geschwister-Gates gegrept
  proof: core/gate/gate.go acceptsWork; core/gate/plan_test.go TestUnfinishedPlanRefusedBeforeThePersonsLane, TestUnfinishedPlanPassesAnEarlierCheckpoint

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] gitrepo: CommitsForTicket ohne Ticketpfad (nur Message-Suche) fuer ein zweites Repository
- [x] move --commits-from <dir>: Commits des zweiten Repos als <repo-name>@<sha> auf das Ticket, Pfad wird nicht gespeichert
- [x] Gate-Ablehnung nennt --commits-from in derselben Zeile; Repo.Diff zeigt name@sha als 'in repository name'
- [x] Plan-Pruefung auch beim Move nach requires-human-exit-Lanes (signoff), nicht nach human (requires-question)
- [x] Tests, Release-Notiz, go test ./...

## Progress
- **2026-12-06 14:20 · Sascha** — parent session: uds:/run/user/1000/cc-socks/69224.sock
- **2026-12-06 14:21 · Sascha** — decision (teamlead 06.12.): kein maschinenlokaler Pfad im geteilten Ticket; commits darf Eintraege aus einem anderen Repository tragen ('<repo-name>@<sha>'); Ablehnung nennt diesen Weg in einer Zeile. Modus bleibt autonom.
- **2026-12-06 14:22 · Sascha** — decision: Weg fuer DoD1 = 'jaira move <id> --commits-from <dir>' (auch auf jedem Move, z.B. in-progress->critique). jaira sucht dort Commits, die die ID nennen, und schreibt sie als '<basename des repo-toplevel>@<sha>' in commits. Grund: kein Pfad im geteilten Ticket (teamlead), kein Abtippen von shas; die Cockpit-Abnahme findet die Liste dann schon vor. Repo-Name = Verzeichnisname, weil das Ausloeser-Repo kein Remote hat.
- **2026-12-06 14:23 · Sascha** — decision DoD4: Plan-Pruefung zusaetzlich an Lanes mit requires-human-exit (signoff), nicht an human (requires-question: nimmt Fragen mitten in der Arbeit, wie der Hunt-Check daneben). Geschwister-Gates geprueft: DoD-komplett (requires-nonmodel-signal) bleibt nur terminal, weil DoD-Punkte oft die Abnahme durch die Person selbst sind; requires-commits bleibt nur terminal, weil im conversational-Modus die Person erst committet; outcome wird schon beim Verlassen von in-progress erzwungen (OutputOwed).
- **2026-12-06 14:30 · Sascha** — Geschwister: logbook.go:323 raet nach dem Ablegen noch 'jaira set commits=' - dort laeuft kein move mehr, darum unveraendert. Ein Verzeichnis innerhalb .git eines zweiten Repos wird abgelehnt (kein Arbeitsbaum) - gemeint ist ein Verzeichnis im Arbeitsbaum.
- **2026-12-06 14:31 · Sascha** — critique: foreign.go commonDir() dupliziert ticket/store.go commonGitDir - exportieren und wiederverwenden. Sonst gelassen: --commits-from auf move passt neben --commits; same-repository-Ablehnung bleibt (sonst Doppel-Eintraege sha und name@sha); TUI gitStat filtert Nicht-SHAs schon (view.go:1675).
- **2026-12-06 14:34 · Sascha** — bughunt: change: blocker: core/gate/gate.go:522 - class: the new plan check fires on every lane with requires-human-exit that does not take a question, not only on the last person's lane before done; a board may put a person's checkpoint anywhere in its order (humanexit_test.go TestHumanExitRuleFollowsTheContract), and a checkpoint before implementation (plan approval after pre-process) now refuses every agent move into it, because the plan's implement step is open there by design; example: lane todo marked requires-human-exit, ticket brainstorm -> todo with plan '- [ ] implement' is refused with plan_incomplete; ran: scratch test in core/gate setting todo.RequiresHumanExit=true, CheckAdvance(To: todo) returned plan_incomplete; blame: e153adb7d (ERGX05)
- **2026-12-06 14:34 · Sascha** — bughunt: change: internal/tui/view.go:1675 - class: gitStat.of passes only IsSHA entries to git and, when the stat is non-empty, the raw list is not printed, so <repo>@<sha> entries vanish from the commit block whenever the ticket also has local commits; same in internal/tui/signoff.go:122 (the screen a person accepts on) and internal/tui/view.go:1531 (detail pane); example: commits [abc1234, other@def5678] shows only abc1234's stat, nothing says a second-repository commit exists; ran: read (old code, reached by the new foreign entries)
- **2026-12-06 14:34 · Sascha** — bughunt: change: core/gitrepo/foreign.go:72 - class: the repository name is the local directory name of the main checkout, filtered to ASCII, not an identity of the repository; three cases: (a) a directory named only in non-ASCII letters cannot be used at all, (b) different repositories whose names differ only in non-ASCII letters get the same name (Groesse/Gruesse with umlauts -> Gr--e), (c) one repository cloned under two directory names (teammate A 'api', teammate B 'api-fork') records the same commit twice, api@sha and api-fork@sha, because MergeCommits compares whole strings; example: --commits-from ./проект exits 2 'cannot name the repository'; ran: jaira move <id> --to backlog --commits-from <repo dir named проект> (exit 2); (b),(c) read
- **2026-12-06 14:35 · Sascha** — hunt report: 3 findings, all change (1 blocker: plan check at mid-pipeline human-exit lanes), as bughunt notes on ERGX05 | read whole: core/gitrepo (foreign.go, derive.go, git.go), core/gate/gate.go CheckAdvance, internal/cli/flow.go move command, core/ticket/store.go CommonGitDir + trim.go MergeCommits/StampCommits, core/move/move.go commit stamping, TUI commit display; first hunt | not checked live: the TUI display (read only, no terminal session); the duplicate-name case across two teammates (needs two clones)
- **2026-12-06 14:35 · Sascha** — bughunt: done at 864f14e78 - 3 findings (3 change, 0 pre-existing) in 6 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/gate/gate.go core/gate/plan_test.go core/gitrepo/derive.go core/gitrepo/foreign.go core/gitrepo/foreign_test.go core/gitrepo/git.go core/release/notes/ERGX05.md core/ticket/store.go internal/cli/commitsfrom_test.go internal/cli/flow.go
- **2026-12-06 14:38 · Sascha** — testing: zurueck an in-progress fuer die 3 bughunt-change-Funde. Plan: (1) Plan-Pruefung nur an der Personen-Lane, nach der bis zur Terminal-Lane keine agentische Lane mehr kommt; (2) gitStat.of haengt Fremd-Eintraege an die Stat an; (3) Name behaelt Unicode-Buchstaben/Ziffern. Fund (c) zwei Klon-Namen eines Repos: bekannte Grenze - Doppeleintrag stoert nur die Lesbarkeit, ein Remote-basierter Name waere eine neue Regel fuer einen Randfall.
- **2026-12-06 14:42 · Sascha** — fix round 2: Plan-Pruefung nur an acceptsWork-Lane (keine agentische Lane mehr bis terminal); TUI gitStat.of nennt <repo>@<sha> neben der Stat (view.go + signoff.go nutzen beide of); Repo-Name behaelt Unicode-Buchstaben (проект bleibt проект).
- **2026-12-06 14:43 · Sascha** — waiting: bughunt round 2 (subagent) since 15:43
- **2026-12-06 14:47 · Sascha** — bughunt: change: core/gitrepo/foreign.go:85 - class: repository names whose letters carry combining marks (Unicode Mn/Mc) lose those marks to '-', so the comment's promise 'letters of any script survive' does not hold; example: 'परियोजना' is recorded as 'पर-य-जन-', and 'café' as a macOS checkout name (NFD) becomes 'cafe-' while the same repo on Linux (NFC) records 'café' - one repository under two names in commits:; label only (ForeignCommit readers git.go:144, view.go:1682 display it, nothing matches on it), so not a blocker; fix: also keep unicode.IsMark, or NFC-normalise first; ran: strings.Map with the same switch in a scratch program (prints 'पर-य-जन- cafe- café'); blame: 1886773d5 (names ERGX05)
- **2026-12-06 14:47 · Sascha** — hunt report: 1 finding, 1 change (edge, not a blocker), as a note on ERGX05 | read whole: internal/tui/view.go (gitStat and its two callers in view.go and signoff.go), internal/tui/gitstat_test.go; read as a diff since 864f14e78: core/gate/gate.go, core/gate/plan_test.go, core/gitrepo/foreign.go, core/gitrepo/foreign_test.go; no diff: derive.go, git.go, store.go, flow.go, commitsfrom_test.go, release note | not checked: terminal control characters in a hand-edited '<repo>@<sha>' name reach the TUI unfiltered, but the raw-list fallback printed commits: unfiltered before this change too, so left out; go test ./core/gate ./core/gitrepo ./internal/tui ./internal/cli passes
- **2026-12-06 14:47 · Sascha** — bughunt: done at 1886773d5 - 1 finding (1 change, 0 pre-existing) in 8 modules, follow-up hunt since 864f14e78; concurrency, error paths, input, permissions checked; files: core/gate/gate.go core/gate/plan_test.go core/gitrepo/derive.go core/gitrepo/foreign.go core/gitrepo/foreign_test.go core/gitrepo/git.go core/release/notes/ERGX05.md core/ticket/store.go internal/cli/commitsfrom_test.go internal/cli/flow.go internal/tui/gitstat_test.go internal/tui/view.go
- **2026-12-06 14:51 · Sascha** — fix round 3: unicode.IsMark behalten (परियोजना bleibt ganz). NFC/NFD-Unterschied (macOS vs Linux) bleibt bekannte Grenze wie zwei Klon-Namen - Normalisierung braucht golang.org/x/text, eine neue Abhaengigkeit fuer ein reines Etikett. stop-after-fix gesetzt (2 Zeilen, kein Lock, kein Parser).
- **2026-12-06 14:52 · Sascha** — waiting: review lane (fresh agent, Herdr tab via run-lane.sh) since 15:52
- **2026-12-06 14:58 · Sascha** — review: done at dfa1fab06
- **2026-12-06 14:58 · Sascha** — report: move --commits-from <dir> schreibt Commits eines zweiten Repos als <repo>@<sha>, done-Ablehnung nennt den Weg, TUI/Diff zeigen sie; Plan-Pruefung auch beim Agenten-Move in die Abnahme-Lane (signoff) | signoff, context 169k of 1000k, cache warm 60 min | 3 note-Grenzen fuer die Person (nur ausgecheckter Branch, zwei Namen eines Repos, human-Lane bewusst ausgenommen); Branch gepusht, PR offen fuer Alex
- **2026-12-06 15:17 · Sascha** — Accepted from signoff: angenommen:
- note: limit: --commits-from searches only the branch checked out in that directory (plain git log, same as the board's own derivation); commits on another branch there give 'no commit there names' - point the flag at the worktree of that branch
- note: limit: one repository under two directory names (two clones, NFC vs NFD) records two names for the same sha; the ticket notes accept this as a label-only duplicate
- note: limit: DoD 4 says signoff/human; the human lane (question lane) is left out on purpose, per the decision note of 14:23, and the plan check stays off there
- **2026-12-06 15:18 · Sascha** — cockpit: accepted by the person, signoff -> done
