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
updated-at: 2026-12-22T18:00:45Z
updated-by: Sascha
claimed-by: NX2CFP-110803
claimed-at: 2026-12-22T17:49:27Z
outcome-what: reap.sh liest .jaira/repos und zaehlt einen Merge in jedem genannten Repo; Worktrees und Branches dort werden mit aufgeraeumt
outcome-why: "Tickets, deren Code in einem anderen Repo liegt, blieben fuer immer waiting und ihre Tabs offen"
outcome-resolves: "Alle DoD-Punkte mit Tests in core/role/reap_repos_test.go; Nebenlaeufigkeit (reap.lock unveraendert), Fehlerpfade, ungewoehnliche Eingaben und Rechte durchgesehen"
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
