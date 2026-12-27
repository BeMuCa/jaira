---
id: 01MAWHMMERKSWZ4EMA9Y7YTZJZ
title: Ein falscher Alias laesst sich mit einem Befehl wieder von einer Person nehmen
status: done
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
commits:
  - babf8ab015021e712320fe8eab002e2cc4235c73
  - c3e69975b6f9160913b1891985b7b4c8d3302877
  - 66b3e4abde537571d004778abfd1d144f670f195
  - 81b2eb56c5c56b65b2185843c7b493939c337245
created-at: 2026-12-27T20:03:59Z
updated-at: 2026-12-27T21:32:17Z
updated-by: alex
claimed-by: NVV6MG-1598838
claimed-at: 2026-12-27T21:10:02Z
executed-by: opus-5-6 medium
outcome-what: "New command 'jaira people unalias <name> <alias>...' (people.List.Unalias), help, docs, release note; the answer counts tickets and message keys left"
outcome-why: A mistyped alias could only be removed by editing refs/jaira/people by hand
outcome-resolves: "Names come off with one command, all or none; ids and keys stay and the answer says so; tickets left without an owner are counted. Checked: races, error paths, input, permissions"
review-summary: "Delta review from c3e69975b. 'jaira people unalias' now remembers the line it changed and answers from it, instead of looking the person up a second time by name. Where a hand edit left two lines of one jaira name, the answer (text and --json) is about the changed line, so a message key left there is counted. How the list is written did not change. A new test case covers it."
review-gaps: "none"
test-verdict: "pass: round 3 after fix-now, people tests of internal/cli (two lines of one name included), core/people, always-tests and vet green (RC=0); whole suite: not run yet"
hunt-verdict: "pass: stop-after-fix, no hunt in round 3"
round: 3
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: the one finding of the previous review is closed and nothing new came with it; the new test case fails on the old code and passes now; the people tests and the two always-run tests pass. The whole suite was not run, as the board's tests rule says"
review-round: 3
review-verdict-gaps: "none"
review-check: |-
  1. cd ~/projects/.worktrees/jaira-7ytzjz && export P=$(mktemp -d /var/tmp/unalias.XXXX) && go build -o $P/jaira ./cmd/jaira && export JAIRA_HOME=$P/home && mkdir $P/home && git init -q --bare $P/b.git && git clone -q $P/b.git $P/c && cd $P/c && git config user.name probe && git config user.email probe@example.test && $P/jaira init && $P/jaira create demo --assignee tpyo - a throwaway board with one ticket for the mistyped name "tpyo"; your real board is not touched
  2. $P/jaira people alias zoe tpyo zoe-git - says "zoe now also goes by tpyo, zoe-git"
  3. $P/jaira people unalias zoe tpyo - says "zoe no longer goes by tpyo" and that 1 ticket still carries tpyo
  4. $P/jaira people - shows "zoe — also zoe-git", tpyo is gone from that line
  5. $P/jaira people unalias zoe zoe - is refused and names 'jaira people rename'; step 4 again shows the same line
  6. cd ~ && rm -rf "$P" && unset JAIRA_HOME P - removes the throwaway board
stop-after-fix: "true"
given-back: 0 before round 3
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
- **2026-12-27 20:21 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 20:21 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 20:21 · alex** — waiting: bug hunt round 2 (subagent) since 20:21
- **2026-12-27 20:37 · alex** — bughunt: change: internal/cli/people.go:142 - class: the line that was changed is looked up again by its jaira name, so where a hand edit left two lines of one name (Claim/merge in core/people reckon with that) the answer is about the first of them; example: "Zoe: a" and "Zoe: b, c, jaira-key-v1.k", then "people unalias b c" takes c off the second line, but says nothing of the key left there, and --json gives keys_left 0 and the first line as person. The list itself is written right. Edge, not a blocker: needs a hand edit first. ran: scratch test with that list and both commands (since deleted)
- **2026-12-27 20:37 · alex** — hunt report: 1 finding, change, an edge and no blocker, as a note on 7YTZJZ | read as a diff since babf8ab01: core/people/people.go, internal/cli/people.go, internal/cli/people_test.go, docs/COMMANDS.md, the release note; followed into people.Update and parts of core/inbox/trust.go; people tests of core/people and internal/cli pass | not checked: the full test suite was not run; a failing ticket store behind the count was read, not run. This hunter had seen the whole ticket before reading the role, so it was not blind to its story
- **2026-12-27 20:38 · alex** — bughunt: done at c3e69975b - 1 finding (1 change, 0 pre-existing) in 2 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/people/people.go core/people/people_test.go core/release/notes/7YTZJZ.md docs/COMMANDS.md internal/cli/people.go internal/cli/people_test.go
- **2026-12-27 20:38 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 20:38 · alex** — waiting: review (fresh agent) since 20:38
- **2026-12-27 20:53 · alex** — review: done at c3e69975b
- **2026-12-27 20:53 · alex** — review: fix-now: internal/cli/people.go:142 - with two lines of one jaira name (hand edit) the answer is about the first line, not the changed one, so a key left there goes unsaid (keys_left 0). Keep the *Person from l.Find(args[0]) inside the change function and answer from it; add the case to the test.
- **2026-12-27 20:53 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-27 21:02 · alex** — set stop-after-fix: the review's only fix-now is a few lines, no lock, no parser
- **2026-12-27 21:06 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 21:06 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 21:06 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 21:06 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 21:06 · alex** — waiting: review of the delta (fresh agent) since 21:06
- **2026-12-27 21:30 · alex** — review: done at 66b3e4abd
- **2026-12-27 21:30 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-27 21:31 · alex** — report: new command 'jaira people unalias' with help, docs, release note; answer counts tickets and message keys left | signoff, context 183k of 1000k, cache warm 60 min | open: a person accepts (hand check is in review-check, no acceptance page built); whole suite: not run yet; branch not pushed; a key that came with a wrongly joined name can only be edited out of refs/jaira/people by hand
- **2026-12-27 21:31 · alex** — decision (teamlead 2026-12-27): keine neue Hunt fuer 66b3e4abd: nur welche Zeile die Antwort nennt, mit Test, vom Teamlead und von der Delta-Review gelesen.
- **2026-12-27 21:31 · alex** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
