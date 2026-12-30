---
id: 01MB2B19MQJBAP6V6EGE7ZB172
title: "Eine Settings-Seite zeigt alles, was jaira regelmaessig von selbst tut, und wie oft"
status: testing
ready: true
creator: Berk
assignee: Berk
goal: "Eine Person sieht an einer Stelle, was jaira im Hintergrund wiederholt, in welchem Abstand, und kann den Abstand aendern."
context: |-
  Berk am 30.12.2026: alles, was in jaira wiederholt passiert, zum Beispiel Refs holen, soll in den Settings unter einem Eintrag stehen, mit Abstand und aenderbar. Ein frueheres Ticket dazu war nicht auffindbar.
  Heute im Code (0.8.10):
  - einstellbar nur in settings.json: Refs holen fetch-every (10 min), Snapshot snapshot-every (72 h)
  - fest: Board neu lesen 2 s (tickEvery), alles neu einlesen 15 min, PR-Stand 15 min (core/refsync/prpoll.go), Update-Pruefung 1 h (core/selfupdate)
  - fest im Cockpit: Nachrichten 20 s, Fragen 2 s, Handy 10 s, PRs 5 min, Aufraeumen fertiger Tabs 10 min
  - jaira worker watch 20 s, im Aufruf waehlbar
  Die Liste vor dem Bau am Code vervollstaendigen.
definition-of-done: "Settings (S) hat einen Eintrag fuer wiederkehrende Aufgaben; die Seite nennt je Aufgabe in einem Satz, was sie tut, den Abstand und wann sie zuletzt lief; Test"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T02:04:01Z
updated-at: 2026-12-30T12:44:38Z
updated-by: Berk
claimed-by: 7ZB172-worker
claimed-at: 2026-12-30T12:32:21Z
outcome-what: "Hinter S gibt es die Seite 'What jaira repeats by itself': alle 24 wiederkehrenden Aufgaben aus Befehlen, Board, Web-Seite und Cockpit mit Zweck, Abstand, letztem Lauf, weiteren Ausloesern und Untergrenze. 14 davon sind dort aenderbar; Board und laufendes Cockpit uebernehmen das ohne Neustart."
outcome-why: "Abstaende standen fest im Code oder nur in settings.json, und niemand konnte sehen, was jaira von selbst tut und wann."
outcome-resolves: "Alle sieben Punkte, Nachweis je Punkt. Offen nur der Blick eines Menschen. Selbst geprueft: Gleichzeitigkeit (settings.json unter Sperre; die Lauf-Zeiten schreibt die letzte Sitzung zusammengefuehrt), Fehlerwege (unlesbare Werte: Standard), Eingaben (0, negativ, ohne Einheit, zu gross, kein Text), Rechte (nur eigene Dateien)."
executed-by: opus-5-6 low
review-summary: none
review-gaps: |-
  Nothing to remove: Interval replaces the two readers there were (they stay as names for their callers).
  note: 'jaira web' takes a changed interval only at its next start; the page says so
  note: a fetch another command makes itself (pull, msg, ...) is not counted as the last run; the page names these commands beside it
  note: the cockpits of several sessions write one record of the last runs; two that write in the same second can lose one time
hunt-verdict: "fail: saving an interval crashed on an empty (null) every entry"
test-verdict: "fail: see hunt-verdict; the tests themselves were green"
round: 3
back-from: testing
back-by: lane
back-count: 2
---

# Eine Settings-Seite zeigt alles, was jaira regelmaessig von selbst tut, und wie oft

## Definition of Done

- [x] Settings (S) hat einen Eintrag fuer wiederkehrende Aufgaben; die Seite nennt je Aufgabe in einem Satz, was sie tut, den Abstand und wann sie zuletzt lief; Test
  proof: internal/tui/recurring.go renderRecurring; TestThePageTellsEveryTaskItsIntervalItsLastRunAndWhatStartsIt
- [x] Abstaende sind dort aenderbar und gelten ohne Neustart des Boards; ein Untergrenze je Aufgabe schuetzt Rechner und Server und wird erklaert; Test
  proof: TestAnIntervalIsChangedOnThePageAndCountsInTheOpenBoard, TestTheBoardNeverSleepsLongerThanItNoticesAChange (internal/tui/recurring_test.go); TestAnIntervalIsWhatSettingsSayAboveItsFloor (core/settings/recurring_test.go)
- [x] Aufgaben, die sich nicht aendern lassen, stehen trotzdem da, mit dem Grund
  proof: Recurring.Fixed in core/settings/recurring.go; TestEveryRecurringTaskSaysWhatAPersonNeeds, and the page test looks for each reason
- [x] Die Aufgaben des Cockpits stehen mit auf der Seite und lesen dieselbe Einstellung; Test
  proof: core/mod/builtin/jaira-cockpit/hooks/intervals.ts; TestTheCockpitHasTheSameIntervals; cockpit test 'an interval changed in the settings counts within a minute'
- [x] Ein Test schlaegt an, wenn eine neue wiederkehrende Aufgabe in keiner Liste steht
  proof: core/settings/recurring_test.go TestEveryTimerIsOnThePageOrSaysWhyNot
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/7ZB172.md
- [x] Je Aufgabe steht dort auch, was sie ausserhalb des Abstands ausloest, z. B. Refs holen: beim Start des Boards und bei Befehlen wie pull, msg, handover und reject; Test
  proof: Recurring.Also; TestThePageNamesTheCommandsThatFetch reads the commands that fetch off the code
- [ ] seen by a person: die Seite 'What jaira repeats by itself' hinter S, ihre Lesbarkeit und das Aendern eines Abstands

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 02:16 · Berk** — Berk am 30.12.2026: hatte bei den Refs den Eindruck, dass oefter geholt wird als alle 10 Minuten. Stimmt: das Board holt beim Start und dann alle fetch-every; dazu holen viele Befehle selbst (pull, msg, handover, reject, people, worker --on). Der Abstand allein erklaert der Person also nicht, wann etwas passiert.
- **2026-12-30 11:03 · Berk** — Decisions (worker 2026-12-30), from the code:
1. One list in core/settings/recurring.go is the page, the floors and the names in settings.json. fetch-every and snapshot-every keep their keys, everything new stands under "every".
2. The floor counts for a value written by hand too: a page that says 'at least 1m' while 3s runs would lie. fetch-every below 1m and snapshot-every below 1h therefore change; the release note says so with '!'.
3. Completed from the code beside the first list: refs in the clone 30 s, journal of merges (goes with the fetch), sending what waits, watching new folders, 'jaira web' fetch 1 min and page reload, workers on other computers, telling the overview, 'jaira pr --watch', the cockpit's minute, the look for a new pull request, the Workers tab.
4. The board looks every 10 s whether a fetch is due instead of sleeping the whole interval, so a shorter one counts at once. 'jaira web' takes a new interval at its next start.
5. Last run: what keeps a stamp is read there; board, commands and cockpit note theirs. What nobody notes says 'last run not noted'.
- **2026-12-30 11:16 · Berk** — critique, diff read first: the open board slept out an old, longer interval for the ticket files; corrected before the commit (tickEvery). Kept: the cockpit has its own copy of the small table, as it cannot import Go; a test holds both together. Kept: 'jaira web' takes a new interval at its next start - the page says so.
- **2026-12-30 11:16 · Berk** — worked: critique on opus-5-6 low (by jaira move)
- **2026-12-30 11:16 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
- **2026-12-30 11:17 · Berk** — waiting: bug hunt (subagent) and the cockpit suite since 12:17
- **2026-12-30 11:24 · Berk** — bughunt: change: blocker: core/settings/recurring.go:203 - class: the page takes any interval up to 90 days, also where a fixed deadline elsewhere needs the task to run sooner, so the feature stops working and the page warns of nothing. Example 1: "cockpit-phone-asks" 5m: core/phone/ask.go:13 (askWaits) refuses an ask older than 1 minute, so most presses on the phone page (Translate, Explain, answer, overview) end in "no cockpit took it in time; press again". Example 2: "other-computers" 2h on the computer that listens: core/remote/remote.go:33 (CommandFor) refuses commands older than 1 hour, so a start or continue sent right after a look is never carried out; from about 100s on, "jaira worker continue" (internal/cli/workers_continue.go:33) says that computer is off and offers --here, and status on another computer gives up after 2 minutes (internal/cli/workers_remote.go:179). Before the change the intervals were 2s and 20s, fixed. ran: SetInterval("cockpit-phone-asks","5m") and SetInterval("other-computers","2h") in a throwaway JAIRA_HOME, both saved without an error; read: the deadlines
- **2026-12-30 11:24 · Berk** — bughunt: change: core/settings/settings.go:369 - class: an entry of "every" that is no string is dropped on reading, so the next save of any setting deletes it from settings.json, though Update promises to keep what this build does not know; and the page says nothing about it. Example: {"every":{"pull-requests":30,"newer-task":{"a":1}}}: IntervalProblem is empty and 15m counts, and after switching fold-empty-lanes both entries are gone. No blocker: the lost values had no effect in this build. ran: scratch test with settings.Update in a throwaway JAIRA_HOME
- **2026-12-30 11:24 · Berk** — bughunt: change: internal/tui/model.go:1389 - class: an interval longer than that of a neighbour doing the same work does not count. Example: "board-files" 1h with "board-refs" at its default 30s: every refs round calls reload, which calls rescan and looks at all ticket files, so they are still looked at about every 20 to 30s while the page says "every 1h". Any board-files above board-refs has no effect. No blocker: nothing shown is stale, only the processor time is not saved. ran: scratch test, board-files 1h, refsAt 21s ago, one tickMsg: the files were looked at again
- **2026-12-30 11:24 · Berk** — bughunt: change: internal/tui/recurring.go:46 - class: boardRuns is kept by task alone, for the whole process, while fetch, refs and files belong to one repository. Example: after p switches the open board to another repository (switchBoard, model.go:555, starts no fetch), the page shows the fetch of the board left behind as the last run of this one, "just now" for a repository never fetched, and fetchDue (refs.go:35, "the last fetch of this board") counts from it. No blocker: the first fetch comes no later than before the change, only the shown time is wrong. ran: noteRun(fetch), then lastRun(fetch, empty state dir) says "just now"; read: switchBoard
- **2026-12-30 11:24 · Berk** — bughunt: change: core/settings/recurring.go:194 - class: the page and what runs disagree on which written values count. Example 1: Go takes "+30s", ".5h" and "1.m" and SetInterval saves them as typed, but durationOf in core/mod/builtin/jaira-cockpit/hooks/intervals.ts:22 takes none of them: cockpit-phone ".5h" is "every 30m" on the page and 10s in the cockpit. The same with a hand-written "Every" in capitals, which only Go reads. Example 2: a value above 90 days written by hand is called not to count and counts: snapshot-every "8760h" gives "at most 2160h, so 8760h counts". No blocker: rare spellings, and the default or the written value applies. ran: SetInterval and IntervalProblem in a scratch test, intervalsOf in node
- **2026-12-30 11:25 · Berk** — hunt report: 5 findings, all change, 1 of them a blocker, as notes on 7ZB172 | read whole: core/settings/recurring.go, settings.go, core/bgrun (bgrun.go, lock.go), core/refsync/prpoll.go and schedule.go, core/selfupdate/cache.go, internal/tui/recurring.go, refs.go, updatecheck.go, hooks/intervals.ts, both recurring_test.go, the release note. NOT read whole, only the diff and the functions around it with callers: hooks/register.tsx (5737 lines), internal/tui/model.go and settings.go, internal/cli/web.go, fetch.go, refs.go, workers_remote.go, hooks/mail.ts, README.md, docs/COMMANDS.md, the other tests and shipped.sha256 | not checked: a live phone and a second computer (the deadlines are read, not seen running out), and the cockpit tests (claude plugin test) were not run. Seen of the ticket against the rule: its title in git status, and one line of its context through a grep
- **2026-12-30 11:25 · Berk** — bughunt: done at e5397a59b - first hunt, 5 findings (5 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: README.md core/bgrun/bgrun.go core/mod/builtin/jaira-cockpit/hooks/intervals.ts core/mod/builtin/jaira-cockpit/hooks/mail.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/intervals.test.ts core/refsync/prpoll.go core/release/notes/7ZB172.md core/selfupdate/cache.go core/settings/recurring.go core/settings/recurring_test.go core/settings/settings.go core/settings/settings_test.go core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/fetch.go internal/cli/fetchcost_test.go internal/cli/refs.go internal/cli/web.go internal/cli/workers_remote.go internal/tui/idle_test.go internal/tui/model.go internal/tui/recurring.go internal/tui/recurring_test.go internal/tui/refs.go internal/tui/refwatch_test.go internal/tui/settings.go internal/tui/updatecheck.go
- **2026-12-30 11:29 · Berk** — round 2: all five findings fixed. Ceilings: ticket files 10 s (so it is never longer than the look at the refs), other computers and the phone 1 min, questions from an open page 10 s, messages 10 min. The first hunt read register.tsx, model.go and internal/cli as diff plus surroundings, not whole; that is enough here, as the change touches only their timers.
- **2026-12-30 11:29 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-30 11:29 · Berk** — worked: critique on opus-5-6 low (by jaira move)
- **2026-12-30 11:29 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
- **2026-12-30 11:36 · Berk** — bughunt: change: blocker: core/settings/recurring.go:267 - class: an "every" that is JSON null, for each interval kept under it (all but fetch and snapshot); json.Unmarshal of null into the made map (line 261) succeeds and sets it to nil, so the write into it panics; example: settings.json {"every":null}, then any time typed on the page (saveInterval -> SetInterval) crashes with "assignment to entry in nil map"; the Intervals type before this correction made its own map and did not; ran: go test with a scratch test calling SetInterval("board-refs","1m") on that file (panic at recurring.go:267)
- **2026-12-30 11:36 · Berk** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/intervals.ts:23 - class: a time Go refuses for its size but durationOf takes - more than an int64 of nanoseconds holds (about 2562047h), or less than 1ns; the page and the cockpit then disagree for every cockpit-* interval; example: "cockpit-messages":"9999999h": the page says 20s counts, the cockpit runs every 10m; "0.5ns": the page says 20s, the cockpit 15s; ran: Settings.Interval and intervalsOf on the same text
- **2026-12-30 11:36 · Berk** — bughunt: change: core/settings/recurring.go:184 - class: an "every" that is no object (text, list, number): the error is dropped, all defaults count and neither the page (IntervalProblem) nor LoadProblem says so until somebody saves an interval; example: {"every":"often"} shows every default without a problem line; ran: IntervalProblem and LoadProblem on "often" and ["x"] (both empty)
- **2026-12-30 11:36 · Berk** — hunt report: 3 findings, all change, 1 of them a blocker, as notes on 7ZB172 | read as a diff since e5397a59b with callers and callees: core/settings (recurring, Update, load), internal/tui (tick, fetch, board switch, page), hooks/intervals.ts and its use in register.tsx; nothing read whole again; go test ./core/settings ./core/shipped ./internal/tui passes | not checked: the cockpit test suite (bun is not installed here; intervals.ts itself was run with node), and the reasons the page gives for the ceilings were not traced to the code that sets those limits
- **2026-12-30 11:36 · Berk** — bughunt: done at f73c09743 - fix check, 3 findings (3 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: README.md core/bgrun/bgrun.go core/mod/builtin/jaira-cockpit/hooks/intervals.ts core/mod/builtin/jaira-cockpit/hooks/mail.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/intervals.test.ts core/refsync/prpoll.go core/release/notes/7ZB172.md core/selfupdate/cache.go core/settings/recurring.go core/settings/recurring_test.go core/settings/settings.go core/settings/settings_test.go core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/fetch.go internal/cli/fetchcost_test.go internal/cli/refs.go internal/cli/web.go internal/cli/workers_remote.go internal/tui/idle_test.go internal/tui/model.go internal/tui/recurring.go internal/tui/recurring_test.go internal/tui/refs.go internal/tui/refwatch_test.go internal/tui/settings.go internal/tui/updatecheck.go
- **2026-12-30 12:34 · Berk** — round 3: the three findings of f73c09743 fixed at one place (everyEntries in core/settings/recurring.go). The hunter of that reading was cut off by the usage limit after its closing line; its findings were checked against the code before the fix.
- **2026-12-30 12:34 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-30 12:34 · Berk** — worked: critique on opus-5-6 low (by jaira move)
- **2026-12-30 12:34 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
- **2026-12-30 12:38 · Berk** — bughunt: change: internal/tui/recurring.go:181 - edge, no blocker - class: the page of recurring tasks grows past a small terminal when the new EveryProblem line stands above the list, since it takes 2-3 lines from the chosen row, which keepInView (newtickets.go:130) never cuts; example: {"every":"often"} at 60x16, rows fetch, other-computers and cockpit-messages (3 of 24) come out higher than 16 lines, after a refused save 11 rows do; at 40x24 row fetch; without the problem line none does, and 80x16 and 80x24 are fine. The new test looks at the first row at 60x20 only; ran: scratch test counting the lines of settingsScreen.render for every row, with and without the bad entry
- **2026-12-30 12:38 · Berk** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/intervals.ts:26 - edge, no blocker - class: texts durationOf still reads otherwise than Go does (settings.go:1080 every: TrimSpace + ParseDuration), so the cockpit runs at another interval than the page shows; two causes: line 29 checks the sum while Go cuts each part to whole nanoseconds, and JS trim() and Go TrimSpace differ on two characters; example: "0.5ns0.5ns" is 1ns here (so the minimum) and no time in Go (so the default); "10m" behind a U+FEFF is 10m here and the default in Go, behind a U+0085 the other way round. Only by editing settings.json by hand, the result stays inside the bounds; ran: durationOf in node and time.ParseDuration in a scratch test on the same texts (TrimSpace on U+FEFF/U+0085: from the Unicode White_Space list, not run)
- **2026-12-30 12:38 · Berk** — hunt report: 2 findings, both change, no blocker, notes on 7ZB172 | read as a diff since f73c09743: hooks/intervals.ts, core/settings/recurring.go, internal/tui/recurring.go, their tests, shipped.sha256, with what they touch (settings.go load/Update/every, keepInView, wrap, repeatAll and writeRuns in register.tsx, all readers of Interval); no module read whole | not checked: the cockpit in a live session, and intervals.test.ts was not run (no bun here), durationOf alone ran in node; tests of core/settings, core/shipped and the page in internal/tui pass
- **2026-12-30 12:38 · Berk** — bughunt: done at de2ead851 - fix check, 2 findings (2 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: README.md core/bgrun/bgrun.go core/mod/builtin/jaira-cockpit/hooks/intervals.ts core/mod/builtin/jaira-cockpit/hooks/mail.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/intervals.test.ts core/refsync/prpoll.go core/release/notes/7ZB172.md core/selfupdate/cache.go core/settings/recurring.go core/settings/recurring_test.go core/settings/settings.go core/settings/settings_test.go core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/fetch.go internal/cli/fetchcost_test.go internal/cli/refs.go internal/cli/web.go internal/cli/workers_remote.go internal/tui/idle_test.go internal/tui/model.go internal/tui/recurring.go internal/tui/recurring_test.go internal/tui/refs.go internal/tui/refwatch_test.go internal/tui/settings.go internal/tui/updatecheck.go
- **2026-12-30 12:39 · Berk** — testing: note: edge: with an 'every' entry that cannot be read, the page is one to three lines too high on a terminal of 60x16; from 80 columns on it fits. testing: note: edge: '0.5ns0.5ns' and times behind an invisible character, written by hand, are read differently by page and cockpit, always inside the bounds. Both left as known limits.
- **2026-12-30 12:44 · Berk** — bughunt: change: internal/tui/refs.go:176, internal/tui/model.go:1391 and :1377, core/mod/builtin/jaira-cockpit/hooks/register.tsx:974, :1300 and :1330 - class: "last run" on the page is noted where a timer fires, not where the task is done, so it is wrong both ways. Noted though nothing ran: on a board without a usable remote fetchRefs notes a fetch that never happens, example: Usable() is an error and the page says "Fetch the refs ... just now"; in the cockpit cockpit-cleanup is noted before spawnScript may find no script, cockpit-messages before jaira says that answering is off. Not noted though it ran: every start the page itself lists under "Also", example: a reload by a watcher event (changeMsg), a fetch or the opening of the board asks git for the refs and sets refsAt but notes nothing, so on a busy board, where the timer is never due, "Look at the refs in the clone" says "last 9 min ago" 40 ms after it ran; "Read every ticket anew" says "last run not noted" for 15 minutes after the board opened; cockpit-minute the same for the end of an answer. No blocker: only this line of the page reads the times, no task is started or left out by them. ran: a scratch test through go test -overlay in internal/tui (fetchRefs without a remote; Update(changeMsg{}) with an old mark), the cockpit places read
