---
id: 01MAWHMMERKSWZ4EMA9Y7YTZJZ
title: Ein falscher Alias laesst sich mit einem Befehl wieder von einer Person nehmen
status: critique
ready: true
creator: alex
assignee: alex
goal: "Wer sich bei 'jaira people alias' vertippt, nimmt den falschen Namen mit einem Befehl wieder weg, ohne die geteilte Liste von Hand zu aendern."
context: |-
  Alex am 2026-12-27: nach 'jaira people alias' stand ein Tippfehler als weiterer Name in der Liste, und es gibt keinen Weg zurueck.
  'jaira people' kennt nur alias, rename und trust. Der Teamlead hat den Namen von Hand auf refs/jaira/people entfernt.
  Der Code: core/people/people.go, List.Alias und List.Rename; der Befehl daneben in internal/cli.
  Achtung: in derselben Zeile stehen die id des Rechners und die Schluessel fuer den Chat (jaira-key-, jaira-ok-).
definition-of-done: "'jaira people unalias <name> <alias>...' nimmt nur diese Namen aus der Zeile der Person und sendet die Liste wie alias; ids und Nachrichten-Schluessel bleiben; Test"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-27T20:03:59Z
updated-at: 2026-12-27T20:20:59Z
updated-by: alex
claimed-by: NVV6MG-199120
claimed-at: 2026-12-27T20:07:30Z
executed-by: opus-5-6 medium
outcome-what: "New command 'jaira people unalias <name> <alias>...' (people.List.Unalias), help, docs, release note; the answer counts tickets and message keys left"
outcome-why: A mistyped alias could only be removed by editing refs/jaira/people by hand
outcome-resolves: "Names come off with one command, all or none; ids and keys stay and the answer says so; tickets left without an owner are counted. Checked: races, error paths, input, permissions"
review-summary: none
review-gaps: "none: checked for duplicates (removal elsewhere only in Rename and the inbox model test, both different jobs); ticketsUnder uses List.Same/Find; 'changed' in --json is always true, kept to match alias and rename"
test-verdict: "pass: people tests of internal/cli and core/people green with -race (RC=0), wintrap and role always-tests green, vet green, whole suite: not run yet; DoD 1-4 verified in the tree; binary on a scratch board: name comes off (rc 0), refusals rc 3/5/2 and unreachable remote rc 3 leave the list unchanged, two parallel unalias from two clones both land"
hunt-verdict: "fail: bughunt done at babf8ab01, 1 change blocker (keys that came with a taken-off name stay unmentioned), 1 edge (JSON null)"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# Ein falscher Alias laesst sich mit einem Befehl wieder von einer Person nehmen

## Definition of Done

- [x] 'jaira people unalias <name> <alias>...' nimmt nur diese Namen aus der Zeile der Person und sendet die Liste wie alias; ids und Nachrichten-Schluessel bleiben; Test
  proof: core/people TestUnalias; internal/cli TestUnaliasTakesANameOffAndCountsItsTickets
- [x] Der jaira-Name selbst, ein Name, den die Person nicht hat, und ein Name mit jaira-key- oder jaira-ok- werden mit klarer Meldung abgelehnt; die Liste bleibt dann unveraendert; Test
  proof: core/people TestUnalias (refusal rows); internal/cli TestUnaliasTakesANameOffAndCountsItsTickets (ref unchanged)
- [x] Tragen Tickets den Namen noch, sagt der Befehl wie viele es sind, denn sie gehoeren danach niemandem mehr aus der Liste; Test
  proof: internal/cli TestUnaliasTakesANameOffAndCountsItsTickets; ticketsUnder in internal/cli/people.go
- [x] 'jaira people --help' und core/release/notes/<ID>.md nennen den Befehl
  proof: newPeopleUnaliasCmd in internal/cli/people.go; core/release/notes/7YTZJZ.md
- [x] Bleiben Nachrichten-Schluessel auf der Zeile, sagt die Antwort wie viele und dass einer mit dem weggenommenen Namen gekommen sein kann; --json gibt leere Listen statt null; Test
  proof: internal/cli TestUnaliasTakesANameOffAndCountsItsTickets (keys_left, aliases [], 'lone')

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-27 20:07 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-27 20:11 · alex** — decisions: 'carries the name' = assignee or creator on a ticket of the board (the fields that say whose it is), counted per removed name, filed-away tickets not. All names go or none. Exit 3 for the jaira name, 5 for a name the person does not have, 2 for an id/key. A name another line still holds (hand edit) counts 0: its tickets are somebody's. If the removed name is the git user.name of a computer, 'jaira whoami --set' there adds it again - Claim did that before.
- **2026-12-27 20:11 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 20:11 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 20:12 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 20:12 · alex** — waiting: bug hunt (subagent) since 20:12
- **2026-12-27 20:15 · alex** — bughunt: change: blocker: core/people/people.go:282 (Unalias), message at internal/cli/people.go:143 - class: undoing an alias that took over a key-only line (Alias->join, people.go:266) removes the name but leaves that person's message keys on the line, says nothing, and no command can take them off; example: grace's line holds only her key (jaira writes it by itself), 'people alias zoe grace' by mistake, 'people unalias zoe grace' -> exit 0 'zoe no longer goes by grace', yet the line stays 'zoe: zoe-git, <grace's key>'. 'people trust zoe' still shows grace's key as confirmed, 'msg zoe ...' is sent encrypted to grace's computer, grace's line is gone until her next inbox, and when zoe publishes her real key it is NOT CONFIRMED, so zoe cannot open the message. Marked change although join is older: the alias withdrawn while its key stays is a state only the new command makes. The help does say nothing else on the line changes, but not that keys came with the name; at least the answer has to say so. ran: scratch test in internal/cli with two clones, two homes and the commands above (since deleted)
- **2026-12-27 20:15 · alex** — bughunt: change: internal/cli/people.go:139 - class: a nil collection goes out as JSON null where 'jaira people --json' normalises to an empty list (printPeople, people.go:366); example: 'people unalias zoe zoe-git --json' that takes the last alias prints "aliases": null, so a script iterating over person.aliases fails; same line: "tickets" is null when ticketsUnder returns early with an error (read, not run). Edge, not a blocker. ran: people unalias zoe zoe-git --json in a scratch test
- **2026-12-27 20:15 · alex** — hunt report: 2 findings, both change (1 blocker, 1 edge), as notes on 7YTZJZ | read whole: core/people (people.go, store.go, people_test.go), internal/cli/people.go with its tests; callers and callees read where the path led (core/inbox/trust.go in large part, ticket.Store.List, refs.go); docs/COMMANDS.md and the release note only as the diff | not checked: a failing ticket store behind the count (tickets: null) was read, not run; the full test suite was not run
- **2026-12-27 20:15 · alex** — bughunt: done at babf8ab01 - 2 findings (2 change, 0 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/people/people.go core/people/people_test.go core/release/notes/7YTZJZ.md docs/COMMANDS.md internal/cli/people.go internal/cli/people_test.go
- **2026-12-27 20:16 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 20:20 · alex** — note for the person: a key that came with a wrongly joined name can only be edited out of refs/jaira/people by hand. The list does not record which name a key came with, and item 1 keeps keys on the line, so unalias says it instead of guessing. A command to take one key off a line would be a ticket of its own.
- **2026-12-27 20:20 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
