---
id: 01MAF0R31VY3PY34Z8RH9KX208
title: "reap.sh erkennt einen Merge auch in weiteren Repos, die das Board nennt"
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Fertige Tabs und Worktrees werden auch dann aufgeraeumt, wenn der Code eines Tickets in einem anderen Repo gemergt wurde als dem mit dem Board."
context: |-
  reap.sh fragt nur die Forge des Repos, in dem das Board liegt (merged_head in core/role/builtin/jaira-dispatcher/scripts/reap.sh).
  Liegt der Code eines Tickets in einem darin geklonten eigenen Repo, meldet reap.sh fuer immer 'waiting <ID>: feat/<id> has no merged pull request'. In einem anderen Projekt lagen am 18.12.2026 dadurch 25 fertige Tabs und wurden von Hand geschlossen.
  Vorschlag des Teamleads jenes Projekts (22.12.2026): eine committete Datei .jaira/repos, ein Pfad je Zeile relativ zum Haupt-Checkout, Leerzeilen und # erlaubt. Ohne Datei bleibt alles wie heute. Name und Format sind noch nicht entschieden.
  Kosten: ein glab-Aufruf dauerte dort rund 15 s, das Cockpit gibt reap.sh 120 s. Ein Aufruf je Ticket und Repo passt nicht, eine Liste der Merges je Repo und Lauf vielleicht.
  Forge je Repo: eigenes jaira.forge, sonst der Host von origin, sonst jaira.forge des Board-Repos.
definition-of-done: Alex hat Name und Format der Datei bestaetigt
tags:
  - roles
blocked-by: []
related: []
commits: []
created-at: 2026-12-22T13:58:39Z
updated-at: 2026-12-22T18:10:45Z
updated-by: Sascha
claimed-by: NX2CFP-110803
claimed-at: 2026-12-22T17:49:27Z
outcome-what: reap.sh liest .jaira/repos und zaehlt einen Merge in jedem genannten Repo; Worktrees und Branches dort werden mit aufgeraeumt; Klone im Ticket-Worktree werden vorher geprueft
outcome-why: "Tickets, deren Code in einem anderen Repo liegt, blieben fuer immer waiting und ihre Tabs offen"
outcome-resolves: "Alle DoD-Punkte mit Tests in core/role/reap_repos_test.go; Nebenlaeufigkeit, Fehlerpfade, Eingaben und Rechte durchgesehen"
review-summary: none
review-gaps: "none; geprueft: Repo-Ermittlung (read_forge, land_remote, default_base, landed_head) wird fuer weitere Repos wiederverwendet, nicht kopiert; keine toten Zweige"
test-verdict: "fail: glab/gh koennen beim falschen Host fragen (kein --hostname); sonst Suite und Live-Lauf gruen"
hunt-verdict: "fail: bughunt done at 988526f15, 4 change, 2 davon Blocker"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# reap.sh erkennt einen Merge auch in weiteren Repos, die das Board nennt

## Definition of Done

- [x] Alex hat Name und Format der Datei bestaetigt
  proof: Entscheidung Alex 22.12.2026, Notiz am Ticket
- [x] Ein Ticket gilt als gemergt, wenn mindestens ein Repo einen gemergten Pull Request seines Branches hat und keines einen offenen oder Commits hinter dem gemergten Stand; das Ticket muss weiter in done sein; Test
  proof: heads_in_repos in reap.sh; core/role/reap_repos_test.go TestReapWithNamedRepositoriesReaps, TestReapWithNamedRepositoriesKeeps (merged nowhere, open there, open in the board's, given back)
- [x] Jeder Branch wird mit dem gemergten Stand seines eigenen Repos verglichen; eigene, nie gemergte Commits im Board-Repo behalten das Ticket; Test
  proof: TestReapWithNamedRepositoriesKeeps: commits past the merge there, own commits in the board's, own commits there
- [x] Worktrees in den weiteren Repos folgen den heutigen Regeln: nicht committete Arbeit, losgeloester HEAD oder laufende Arbeit behalten das Ticket; Test
  proof: scan_repos in reap.sh; TestReapWithNamedRepositoriesKeeps: uncommitted there, detached there, busy there, uncommitted in the clone itself
- [x] Fehlt ein genanntes Repo oder antwortet seine Forge nicht: 'kept <ID>: <Repo>: <Grund>', nie als 'nichts da' gelesen; Test
  proof: add_repo, ask_forge in reap.sh; TestReapWithNamedRepositoriesKeeps: not there, forge does not answer, the board's forge does not answer, forge does not know it
- [x] --dry-run nennt je Ticket das Repo, dessen Merge zaehlte; Test
  proof: TestReapCountsAMergeInANamedRepository: 'merged AB12CD: sub'
- [x] Hoechstens ein Forge-Aufruf je Repo und Lauf fuer die Merges, oder begruendet anders; ohne die Datei ist die Ausgabe wie heute; Test
  proof: TestReapCountsAMergeInANamedRepository (ein graphql-Aufruf je Repo bei zwei Tickets), TestReapWithAnEmptyReposFileIsAsBefore
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/9KX208.md
- [x] Eingabeklassen von .jaira/repos: Leerzeilen, #, CRLF, Leerzeichen im Pfad, letzte Zeile ohne Umbruch, doppelte Zeile, das Board-Repo selbst, Ordner ohne eigenes .git (nie das Board-Repo darum herum lesen); Test
  proof: TestReapReadsTheReposFile; TestReapWithNamedRepositoriesKeeps: no .git of its own
- [x] Regel: ein Ticket zu lange behalten ist besser als eine Arbeit zu verlieren; eine Forge-Antwort in unerwarteter Form behaelt das Ticket; Test
  proof: ask_forge in reap.sh; TestReapWithNamedRepositoriesKeeps: another shape, no answer at all, an error in the answer, more than one page
- [x] Ein eigenes Repo (Klon, Submodul) in einem Worktree des Tickets behaelt das Ticket, solange es etwas haelt, das auf keinem Remote liegt oder hinter dem gemergten Stand ist; jede Forge wird auf dem Host von origin gefragt; Test
  proof: nested und ask_forge in reap.sh; TestReapWithNamedRepositoriesKeeps (a clone inside ...), TestReapAsksTheForgeOfOriginsHost

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] reap.sh: Forge-/Fork-Ermittlung in eine Funktion, je Repo aufrufbar
- [x] .jaira/repos lesen, jedes Repo pruefen, Grund merken wenn unbrauchbar
- [x] ein GraphQL-Aufruf je Repo fuer alle Ticket-Branches, Antwort streng lesen
- [x] Urteil je Ticket ueber alle Repos, Worktrees und Branches der weiteren Repos pruefen und entfernen
- [x] Tests fuer jedes DoD-Item
- [x] Hilfetext, Teamlead-Skill, Release-Note, shipped.sha256

## Progress
- **2026-12-22 15:40 · Sascha** — Entscheidung Alex 22.12.2026: Datei .jaira/repos, committet, ein Pfad je Zeile relativ zum Haupt-Checkout; Leerzeilen und # erlaubt; ohne Datei bleibt alles wie heute.
- **2026-12-22 17:49 · Sascha** — Teamlead 22.12.2026: gestartet, feat/9kx208 setzt auf feat/0xsyxv (2ddbdc03c) auf, weil beide core/role/reap_test.go aendern; deren Commits gehoeren nicht hierher. DoD 1 ist entschieden (.jaira/repos, Notiz). Keine Namen oder Pfade aus anderen Projekten in Code, Tests, Ticket oder Release-Note. Hoechstens 4 schwere Prozesse gleichzeitig.
- **2026-12-22 17:49 · Sascha** — parent session: uds:/run/user/1000/cc-socks/9143.sock
- **2026-12-22 17:52 · Sascha** — Offene Entscheidungen: keine fuer Alex. Selbst entschieden: (1) .jaira/repos wird vom Haupt-Checkout gelesen (wie .jaira/worktree-teardown), Pfade sind relativ zu ihm. (2) Mit der Datei fragt reap.sh je Repo EINMAL per GraphQL (gh api graphql / glab api graphql) nach allen Ticket-Branches: genau und ohne Listenlimit; eine 'letzte 100 Merges'-Liste wuerde alte Merges uebersehen. gh repo view (Fork?) bleibt ein zweiter Aufruf je GitHub-Repo wie heute. (3) Ohne die Datei bleibt der heutige Weg (mr list je Ticket) unveraendert. (4) Steht .jaira/pr auf none, gilt je Repo die heutige Landing-Regel statt der Forge. (5) Worktree eines weiteren Repos gehoert zum Ticket, wenn der Branch dort ausgecheckt ist, er in einem Worktree des Tickets liegt, oder losgeloest ist und die Ticket-ID im Pfad traegt. (6) Hat der Haupt-Checkout eines weiteren Repos den Branch aus, wird er geprueft, aber nie entfernt.
- **2026-12-22 18:00 · Sascha** — Abfragen gegen echte Forges geprueft: gh api graphql an BeMuCa/jaira und glab api graphql an gitlab-org/cli liefern genau die Form, die ask_forge liest. Grenze: bei GitLab wird das Projekt aus der origin-URL gelesen; ist origin dort ein Fork, werden die Merge Requests des Fork gefragt. shipped-history.sh --write sortiert fremde Zeilen um; darum nur die zwei eigenen Zeilen eingetragen.
- **2026-12-22 18:01 · Sascha** — critique: zwei Abfragewege (merged_head je Ticket, ask_forge je Repo) bleiben bewusst: ohne .jaira/repos muss alles wie heute sein (DoD 7). Verworfen: 'letzte 100 Merges' je Repo, uebersieht alte Merges.
- **2026-12-22 18:02 · Sascha** — testing: class: die Forge-Abfrage geht an den falschen Host; example: origin git@no.gitlab.invalid:g/x.git, 'glab api graphql' fragt ohne Login fuer diesen Host gitlab.com ('gitlab does not know g/x'); gibt es dort ein gleichnamiges Projekt, zaehlen dessen Merges. gh api hat dasselbe mit GitHub Enterprise. fix: --hostname aus origin (gitlab) bzw. aus gh repo view url (github) mitgeben, Test ueber beide
- **2026-12-22 18:02 · Sascha** — waiting: bughunt (Subagent) und Suite mit -race since 19:02
- **2026-12-22 18:03 · Sascha** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/reap.sh:641 and :768 - class: data loss - a repository of .jaira/repos that sits in the ticket's worktree as a clone of its own (not a git worktree of the listed clone; e.g. cloned there by worktree-setup) is never looked at: scan_repos lists only 'git worktree list' of the main checkout's clone, and where the path is git-ignored uncommitted.sh does not show it either; example: <ticket worktree>/sub is an ignored clone on feat/ab12cd with a commit past the merged head and an uncommitted file, sub's pull request is merged: reap.sh prints 'removed <ticket worktree>' and commit and file are gone, with no 'kept'. Marked change because a merge in sub alone now reaches the 'worktree remove --force'; without .jaira/repos the same ticket stays 'waiting' and the clone survives (a merge in the board's own repository already removed it before); ran: scratch Go tests on the reposRig, with and without .jaira/repos
- **2026-12-22 18:04 · Sascha** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/reap.sh:517 (landed_head, :335) with :756-763 - class: wrong result - under .jaira/pr none a landing in a further repository is only recognised while the local branch exists there, and reap.sh deletes that branch itself before the board's worktree is removed; example 1: the board's worktree cannot be removed (ran with 'git worktree lock'), the run says 'deleted branch feat/ab12cd in sub' and 'kept: removing ... failed', and after the unlock every later run says 'waiting AB12CD: feat/ab12cd has not landed in any repository of .jaira/repos', so worktree, branch and records stay for good, against the comment at :782 that the next round comes back; example 2: a person deleted the landed local branch in sub, same line for ever; ran: scratch Go tests on the reposRig with noneOnBase
- **2026-12-22 18:04 · Sascha** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/reap.sh:553 and :756-763 - class: a worktree git still registers in a further repository but whose folder is gone (deleted by hand, never pruned) is skipped by scan_repos, and 'git branch -D' then refuses the branch as used by that worktree; example: rm -rf of sub's worktree, pull request merged: tabs are closed, then 'kept AB12CD: deleting branch feat/ab12cd in sub failed' on every run, the board's worktree and the records never go; ran: scratch Go test, two runs in a row
- **2026-12-22 18:04 · Sascha** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/reap.sh:392 - class: exit status of a loop - tickets="$(for f ...; do [ -f "$f" ] && ticket_of "$f"; done | sort -u)" takes the loop's last status through pipefail, and set -e ends the script with exit 1 and no output when the last entry of jaira/panes/ is no regular file (or has gone since the glob, e.g. --dry-run, which takes no lock, beside a real run: read, not run); the old 'for t in $(...)' ignored that status; example: a directory jaira/panes/zz: exit 1, nothing printed, where the script before this change printed 'waiting AB12CD' and exit 0; happens without .jaira/repos too; ran: scratch Go test against both versions of the script
- **2026-12-22 18:04 · Sascha** — hunt report: 4 findings, all change, 2 of them blockers, as notes on 9KX208 | read whole: reap.sh, reap_repos_test.go, 9KX208.md; read as a diff: jaira-teamlead/SKILL.md (prose); shipped.sha256 only as commit stat (generated hashes), and no part of the role package beyond the reap/close-tab/uncommitted parts reap.sh calls | not checked: the GraphQL queries against a real GitHub or GitLab (stubs only), a GitLab fork whose merge requests live in the parent project (ask_forge asks origin's path only), a GitLab under a sub-path URL, macOS bash 3.2, Git Bash
- **2026-12-22 18:04 · Sascha** — bughunt: done at 988526f15 - 4 findings (4 change, 0 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/9KX208.md core/role/builtin/jaira-dispatcher/scripts/reap.sh core/role/builtin/jaira-teamlead/SKILL.md core/role/reap_repos_test.go core/shipped/shipped.sha256
- **2026-12-22 18:10 · Sascha** — Runde 2 behoben: alle vier bughunt-Funde und der Host-Fund. Landing unter none wird in weiteren Repos auch ohne lokalen Branch erkannt; deren Branches gehen erst nach dem Board-Worktree. Grenze: ohne .jaira/repos bleibt ein ignorierter Klon im Worktree ungeprueft wie bisher (DoD 7).
