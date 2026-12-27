---
id: 01MARYB1HTM4DY9VB26M6X5G3V
title: "Der Hinweis 'board was set up by an older version' kommt hoechstens einmal am Tag, fuer alle Worktrees zusammen"
status: human
ready: true
creator: Sascha
goal: "Nach einem Update von jaira sagt der Hinweis einmal am Tag pro Repository Bescheid, statt bei jedem Befehl in jedem Worktree."
context: |-
  Heute druckt jeder jaira-Befehl auf stderr 'this board was set up by an older version of jaira', bis 'jaira update' in genau diesem Arbeitsbaum lief.
  Folge: Ein neuer Worktree hat den Stempel nicht. Fast jeder Agent bekommt die Zeile bei jedem Aufruf und meldet sie weiter.
  Aufgefallen: 25.12.2026, Probelauf mit mehreren Agenten in eigenen Worktrees. Im Code nachgelesen, nicht nachgestellt.
  Ursache: nudgeIfStale (internal/cli/update.go) vergleicht release.Stamped(StateDir) mit release.Current. Der Stempel (core/release/release.go, Stamp) liegt je Arbeitsbaum und nie in git. 'jaira update' im Haupt-Checkout hilft den Worktrees also nicht.
  Bleiben muss: Der Hinweis selbst, denn nur 'jaira update' zeigt die Release-Notes mit den Zeilen, die Handeln verlangen. Ebenso das automatische Nachziehen der Lanes je Arbeitsbaum (Stempel lanes-refreshed).
  Gemeldet, aber offen: Der Hinweis soll auch in einem Checkout kommen, in dem 'jaira update' schon lief. Dafuer gibt es noch keine Erklaerung.
definition-of-done: "Zwei Befehle am selben Tag drucken den Hinweis zusammen einmal, auch aus zwei Worktrees desselben Repositorys; Test"
tags:
  - cli
blocked-by: []
related: []
commits:
  - a8044c4be94176dab9ff362a73bc1d89d67f518a
  - ffad0291d7c3c7c2a9e4f87faa7ae762ea07acdb
created-at: 2026-12-26T10:28:59Z
updated-at: 2026-12-26T19:39:54Z
assignee: ""
updated-by: Sascha
claimed-by: NVV6MG-3137136
claimed-at: 2026-12-26T14:13:24Z
executed-by: opus-5-6 medium
outcome-what: "The hint to run 'jaira update' is given once per local day for all worktrees of a repository; --json, --background and --dry-run neither print nor use it up."
outcome-why: "Every new worktree lacks the stamp, so nearly every agent got the line on every command and passed it on."
outcome-resolves: "One mark per day in the state directory all worktrees share (release.HintToday), taken with O_EXCL."
review-summary: "Delta review from a8044c4be. The hint to run 'jaira update' now comes once a day for all worktrees of a repository: the first command of the day creates a mark file named after the local date in the shared state directory, and later commands see it and stay quiet. --json, --background and --dry-run neither print the hint nor use it up. New in this round: the cleanup removes only marks older than today's, so processes in two time zones no longer delete each other's mark; a test covers both orders."
review-gaps: |-
  note: edge: internal/cli/update.go:79 - after the refresh line, which already points at 'jaira update', the next command prints the hint as well (seen with two builds). TestAutomaticRefresh in updateauto_test.go demands exactly that, so taking the day's mark there is a rule to decide, not a slip
  note: edge: internal/cli/update.go:92 - a call without --json whose stderr goes to /dev/null uses up the day's hint unread: spawn.sh:782 (show --brief), server.sh:219 and :545 (fetch --quiet), :464 and :485 (pull). It comes back the next day; the fix needs a rule for how such a caller says nobody reads it
  note: limit: 'jaira update' stamps only its own working tree, so a worktree with a board of its own where it never ran still brings one hint a day for the repository
  note: elsewhere: CLAUDE.md and AGENTS.md, uncommitted in this worktree - the installed jaira 0.7.1 rewrote the jaira section and dropped the lines on 'jaira set' and 'jaira dod --add' that core/board/announce.go has; no code of this ticket does it, keep both files out of the commit
test-verdict: "pass: round 2, build, vet (Linux, Windows) and affected tests with -race green (RC=0), whole suite: not run yet; real binary, 8 commands taking turns between Kiritimati and Pago_Pago: 2 hints, one per date (was one per command)"
hunt-verdict: "pass: stop-after-fix, no hunt in round 2; round 1 hunted at a8044c4be, 0 blocker"
review-verdict: "accept: the fix-now of round 1 is closed, the new test fails without the fix; all definition-of-done items hold, no blocker. Whole suite not run yet"
review-round: 2
review-verdict-gaps: |-
  note: edge: internal/cli/update.go:79 - after the refresh line, which already points at 'jaira update', the next command prints the hint as well (seen with two builds). TestAutomaticRefresh in updateauto_test.go demands exactly that, so taking the day's mark there is a rule to decide, not a slip
  note: edge: internal/cli/update.go:92 - a call without --json whose stderr goes to /dev/null uses up the day's hint unread: spawn.sh:782 (show --brief), server.sh:219 and :545 (fetch --quiet), :464 and :485 (pull). It comes back the next day; the fix needs a rule for how such a caller says nobody reads it
  note: limit: 'jaira update' stamps only its own working tree, so a worktree with a board of its own where it never ran still brings one hint a day for the repository
  note: elsewhere: CLAUDE.md and AGENTS.md, uncommitted in this worktree - the installed jaira 0.7.1 rewrote the jaira section and dropped the lines on 'jaira set' and 'jaira dod --add' that core/board/announce.go has; no code of this ticket does it, keep both files out of the commit
review-check: "All steps in one terminal, in the root of this repository on branch feat/6x5g3v. Nothing touches your real board.\n1. Build an old and a new jaira:\n   T=$(mktemp -d); for v in 9.9.8 9.9.9; do go build -ldflags \"-X main.version=$v\" -o \"$T/$v\" ./cmd/jaira; done\n2. Make a scratch board with the old one, and a worktree beside it:\n   export JAIRA_HOME=\"$T/home\"; git init -q \"$T/r\"; git -C \"$T/r\" -c user.name=x -c user.email=x@x commit -q --allow-empty -m i; \"$T/9.9.8\" -C \"$T/r\" init; git -C \"$T/r\" worktree add -q \"$T/w\"; mkdir -p \"$T/w/.jaira/tickets\"\n3. Run: \"$T/9.9.9\" -C \"$T/r\" list --json\n   You see JSON and no line \"set up by an older version of jaira\".\n4. Run: \"$T/9.9.9\" -C \"$T/r\" list\n   You see that line once.\n5. Run the command of step 4 again, then: \"$T/9.9.9\" -C \"$T/w\" list\n   Neither prints the line.\n6. Play the next day by renaming the mark: for f in \"$T\"/home/repo/*/update-hint-*; do mv \"$f\" \"${f%/*}/update-hint-2000-01-01\"; done\n   Run step 4 again: the line is back, once.\n7. Two time zones in turn: rm \"$T\"/home/repo/*/update-hint-*; for i in 1 2 3; do for z in Pacific/Kiritimati Pacific/Pago_Pago; do TZ=$z \"$T/9.9.9\" -C \"$T/r\" list; done; done\n   You see the line at most 3 times in these 6 commands, never in the last 3.\n8. Clean up: unset JAIRA_HOME; rm -rf \"$T\""
round: 3
back-from: done
back-by: person
back-count: 1
stop-after-fix: "true"
given-back: 0 before round 2
question: "reject? reason: RNQRJB von Berk loest es schon, in 0.7.2"
rejected-kind: obsolete
rejected-why: "RNQRJB von Berk hat dasselbe schon in 0.7.2 geloest: der Hinweis kommt einmal je Board und Version. Entschieden von Alex am 2026-12-26 im Chat ('да отклони'), vom Teamlead ausgefuehrt."
rejected-by: Sascha
rejected-at: "2026-12-26T19:39:54Z"
---

# Der Hinweis 'board was set up by an older version' kommt hoechstens einmal am Tag, fuer alle Worktrees zusammen

## Definition of Done

- [x] Zwei Befehle am selben Tag drucken den Hinweis zusammen einmal, auch aus zwei Worktrees desselben Repositorys; Test
  proof: TestTheUpdateHintComesOnceADayForAllWorktrees (two real worktrees with separate state dirs)
- [x] Am naechsten Tag kommt der Hinweis wieder, solange 'jaira update' nicht lief; Test
  proof: TestTheUpdateHintComesOnceADayForAllWorktrees (day 1 hints again, silent after update); TestHintTodayIsTrueOncePerLocalDay
- [x] Das automatische Nachziehen der Lanes laeuft weiter in jedem Arbeitsbaum und meldet, was es geaendert hat; Test
  proof: TestEveryWorktreeIsStillRefreshedAfterTheDaysHint
- [x] Release-Notiz unter core/release/notes/<ID>.md
  proof: core/release/notes/6X5G3V.md
- [x] Befehle mit --json und --dry-run drucken den Hinweis nicht und verbrauchen ihn nicht (Cockpit und Hintergrund-Fetch wuerden ihn sonst ungelesen schlucken); Test
  proof: TestUnreadCommandsLeaveTheUpdateHintToTheNext
- [x] Gleichzeitige Befehle drucken zusammen einen Hinweis; laesst sich die Tagesmarke nicht schreiben, kommt der Hinweis trotzdem (lieber doppelt als verloren); Test
  proof: TestHintTodayIsTrueForOneOfManyAtOnce, TestHintTodayIsTrueWhenTheMarkCannotBeWritten

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Tagesmarke in core/release: HintToday(dir, now), O_EXCL-Datei je Datum, aeltere Marken weg; Tests
- [x] nudgeIfStale: Hinweis nur nach gewonnener Marke im RepoStateDir, still bei --json und --dry-run
- [x] Tests ueber zwei echte Worktrees: einmal am Tag, naechster Tag, Lanes-Nachziehen je Baum
- [x] README-Abschnitt 'Bringing a board up to date' und Release-Notiz

## Progress
- **2026-12-26 13:41 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1756451.sock
- **2026-12-26 13:43 · Sascha** — decision (plan): the day's mark lives in RepoStateDir (~/.jaira/repo/<key>), which every worktree of a clone shares; taken with O_EXCL on a file named after the local date, so two processes at once print one line without a lock. No version in the mark: two jaira versions on one machine would otherwise print in turns.
- **2026-12-26 13:43 · Sascha** — decision (plan): a command with --json neither prints the hint nor uses it up. Reason: the cockpit polls 'list/lanes/boards --json' every few seconds and cuts the line out (OLDER_BUILD in core/mod/builtin/jaira-cockpit/hooks/board.ts), and background fetch/snapshot run with --json into /dev/null; the first of them each day would swallow the one hint and nobody would read it. --dry-run is silent too: it promised to write nothing, so it could not mark the day. The lane-refresh line still comes under --json.
- **2026-12-26 13:43 · Sascha** — decision (plan): 'jaira update' keeps stamping only its own working tree. A worktree where it never ran still gives the repository one hint a day, also when update ran in the main checkout. Smallest reading of the ticket; the alternative is a stamp per repository.
- **2026-12-26 14:02 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 14:03 · Sascha** — critique: read the whole diff. Limit let stand: a click in the cockpit that runs jaira without --json (jaira() in hooks/register.tsx) can still use up the day's hint unread; rare beside its polls, which all pass --json.
- **2026-12-26 14:03 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 14:03 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 14:06 · Sascha** — waiting: bug hunt (background agent) since 14:06
- **2026-12-26 14:09 · Sascha** — bughunt: change: internal/cli/update.go:92 - class: a jaira call without --json whose stderr is thrown away takes the day's hint and nobody reads it; the comment above says only --json/--background callers are unread. Shipped callers: core/role/builtin/jaira-dispatcher/scripts/spawn.sh:782 (show --brief 2>/dev/null, on a spawn), server.sh:219 and :545 (fetch --quiet), :464 and :485 (pull). Example: spawn.sh is the first call of the day, then no command prints the hint until tomorrow. Old callers, but losing the hint for the day is new. Edge: comes back next day. ran: 'jaira show <id> --brief 2>/dev/null' on a stale scratch board, then 'jaira list': stderr empty
- **2026-12-26 14:09 · Sascha** — bughunt: change: core/release/release.go:257 - class: the cleanup removes every mark that is not the caller's own date, newer ones included, so two processes with different local dates delete each other's mark. Example: one agent under TZ=Pacific/Kiritimati and one under TZ=Pacific/Pago_Pago (same with a UTC container sharing ~/.jaira in the hours the dates differ): the hint is back on every alternating command; two processes across midnight give one line too many. Edge: doubled, never lost. ran: 'TZ=<a> jaira list; TZ=<b> jaira list' three times: 6 hints in 6 commands
- **2026-12-26 14:09 · Sascha** — bughunt: change: internal/cli/update.go:84 - class: the refresh line that carries the pointer ("- 'jaira update' shows what else changed") does not take the day's mark, so the pointer comes again. Example: first command after an upgrade updates a lane and points at 'jaira update', the very next command prints the hint as well; every worktree with a board of its own that refreshes something points at it once more. The branch is older, the once-a-day promise over it is new. Edge: at most one hint line too many per day. ran: board made by build 9.9.8 with an old testing lane, then 'list' twice with 9.9.9: refresh line with pointer, then the hint
- **2026-12-26 14:09 · Sascha** — bughunt: change: CLAUDE.md:51 and AGENTS.md:24 (not committed) - class: an installed jaira older than the source rewrites the jaira section and drops text the source already has. Example: the working tree loses the five lines 'a ticket changes after capture through the CLI' (cc0961a66, still in core/board/announce.go:57); a 'git add -A' would take them out of master. Marked change only because it is uncommitted; no code of this ticket does it. Edge: leave both files out of the commit. ran: git diff HEAD -- AGENTS.md CLAUDE.md; jaira --version (0.7.1)
- **2026-12-26 14:09 · Sascha** — hunt report: 4 findings, all change, none a blocker, as notes on 6X5G3V; correction to the first: spawn.sh:782 runs only for an explain or discuss chat, not on every spawn | read whole: core/release/release.go, internal/cli/update.go, root.go, hint_test.go, updatehint_test.go; in part: update_test.go, README.md (its diff), the rest of package internal/cli (callers only) | not checked: Windows, a state directory that cannot be written (only the ticket's own test). The hunter saw the full ticket and its notes before reading the hunt rules, so this read was not blind
- **2026-12-26 14:09 · Sascha** — bughunt: done at a8044c4be - 4 findings (4 change, 0 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md README.md core/release/hint_test.go core/release/notes/6X5G3V.md core/release/release.go internal/cli/root.go internal/cli/update.go internal/cli/update_test.go internal/cli/updatehint_test.go
- **2026-12-26 14:10 · Sascha** — testing: CLAUDE.md and AGENTS.md in this worktree were rewritten by the installed jaira 0.7.1, not by this ticket; they stay out of every commit.
- **2026-12-26 14:10 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 14:10 · Sascha** — waiting: review lane (fresh background agent) since 14:10
- **2026-12-26 14:13 · Sascha** — review: tests run: go test ./core/release ./internal/wintrap; ./core/role TestEveryInstalledFileIsAShippedVersion; ./internal/cli -run 'Hint|Update|Nudge|Stale|Refresh|Worktree|DryRun'; -race on the HintToday tests - all green. Real builds 9.9.8/9.9.9: 20 commands at once gave 1 hint, a read-only state directory gave it every time. Not checked: Windows
- **2026-12-26 14:13 · Sascha** — review: done at a8044c4be
- **2026-12-26 14:13 · Sascha** — review: fix-now: core/release/release.go:257 - HintToday must remove only marks older than today's (name < today), not newer ones; add a test case with two time zones in turn. Leave CLAUDE.md and AGENTS.md out of the commit
- **2026-12-26 14:13 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-26 14:15 · Sascha** — stop-after-fix set by the worker: the fix-now of the review is a one-line change plus a test
- **2026-12-26 14:15 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 14:15 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 14:15 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 14:17 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 14:17 · Sascha** — waiting: review lane, round 2 (fresh background agent) since 14:17
- **2026-12-26 14:31 · Sascha** — review: tests run: go test ./core/release ./internal/wintrap; ./core/role TestEveryInstalledFileIsAShippedVersion; ./internal/cli -run 'Hint|Update|Nudge|Stale|Refresh|Worktree|DryRun'; -race on the HintToday tests; vet - all green. With the old comparison the time zone test fails (8 hints in 8 turns). Real builds 9.9.8/9.9.9: 2 hints in 8 commands taking turns between two zones. Not run: whole suite, Windows
- **2026-12-26 14:31 · Sascha** — review: done at ffad0291d
- **2026-12-26 14:31 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-26 14:32 · Sascha** — report: the 'jaira update' hint comes once per local day for all worktrees of a repository; --json, --background and --dry-run neither print nor use it up | signoff, context 207k of 1000k, cache warm 60 min | open: whole suite not run yet, Windows not run; two edges and one limit in review-gaps for the person; AGENTS.md/CLAUDE.md uncommitted here, rewritten by the installed jaira 0.7.1
- **2026-12-26 14:59 · Sascha** — bughunt: change: core/release/release.go:261 - class: a later date's process deletes the mark of a day that is still running in another time zone (or on a clock running behind), so that day's hint comes twice; example: UTC-11 on 12-26 gets the hint, UTC+14 on 12-27 gets it and removes the 12-26 mark, UTC-11 gets the 12-26 hint again, then quiet: 3 hints for 2 dates. core/release/hint_test.go:37 says 'each day's hint comes once' while its limit of 3 lets this through. Edge: one extra line per date change, no loop. Keeping marks up to a day or two old closes it. ran: go test -overlay with a scratch test on ./core/release (12-26 true, 12-27 true, 12-26 true, then false)
- **2026-12-26 14:59 · Sascha** — hunt report: 1 finding (1 change, edge, no blocker), a note on 6X5G3V | read as a diff since a8044c4be: core/release/release.go, core/release/hint_test.go, AGENTS.md, CLAUDE.md; nothing read whole, no new file | the uncommitted AGENTS.md/CLAUDE.md change is the one the last round already reported and is still in the worktree; Windows not run
- **2026-12-26 14:59 · Sascha** — bughunt: done at ffad0291d - 1 finding (1 change, 0 pre-existing) in 1 module, follow-up hunt; concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md README.md core/release/hint_test.go core/release/notes/6X5G3V.md core/release/release.go internal/cli/root.go internal/cli/update.go internal/cli/update_test.go internal/cli/updatehint_test.go
- **2026-12-26 16:33 · Sascha** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
- **2026-12-26 16:41 · Sascha** — Teamlead 2026-12-26: abgenommen, aber nicht gemergt. Berk hat denselben Fehler inzwischen mit RNQRJB behoben (0659043ef, in 0.7.2): der Hinweis kommt einmal je Board und Version, --json schweigt. Beide Wege schliessen sich aus; der von Berk ist draussen, kleiner und ruhiger. Rest: ein neuer Worktree zeigt die Zeile noch einmal.
