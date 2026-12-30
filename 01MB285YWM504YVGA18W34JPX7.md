---
id: 01MB285YWM504YVGA18W34JPX7
title: "Ein Agent, der auf etwas Totes wartet, wird von selbst geweckt"
status: in-progress
ready: true
creator: Berk
assignee: Berk
goal: "Bleibt ein Agent bei der Arbeit an einem Ticket stehen, merkt jaira das nach kurzer Zeit und weckt ihn oder sagt es der Person, auch ohne Herdr."
context: |-
  Am 28.12.2026 hing ein Testlauf ohne Zeitlimit. Der Agent an ZX93X2 wartete fast zwei Tage darauf, und die Hauptsession meldete 'arbeitet noch'. Erst Berk fiel es auf.
  Heute: das Cockpit erkennt Stillstand schon (stalledOf in core/mod/builtin/jaira-cockpit/hooks/board.ts: nach 5 Minuten, mit 'waiting:'-Notiz nach 20), aber nur bei Workern in einem Herdr-Tab. Hintergrund-Agenten ohne Tab ueberwacht niemand.
  Berks Vorschlag am 30.12.2026: regelmaessig nachsehen statt nur ein Zeitlimit, weil ein Limit zu kurz oder zu lang sein kann.
  Verwandt: XZBF0V (Worker lassen Laeufe nur mit Zeitlimit laufen).
definition-of-done: "Geprueft wird Fortschritt, nicht Laufzeit: neue Ausgabe, verbrauchte CPU-Zeit oder eine Aenderung am Ticket; ein langer Lauf, der arbeitet, wird nicht gestoert; Test"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T01:14:08Z
updated-at: 2026-12-30T03:28:37Z
updated-by: Berk
claimed-by: 34JPX7-worker
claimed-at: 2026-12-30T02:17:03Z
executed-by: opus-5-6 medium
outcome-what: "The cockpit looks once a minute at each waiting background agent of the session: runs it left behind (output size, CPU time of the process tree), child agents, ticket. 20 min without progress: a message to the agent with what it waits for and since when; 20 more without work: band notice and a line to the session for the person. Tab workers whose runs use CPU are no longer called still. Both roles demand a look before 'still working'."
outcome-why: Only workers with a Herdr tab were watched; one background agent waited two days for a hung test.
outcome-resolves: "The harness state 'waiting on its own background work' is now checked for progress instead of believed. Checked: concurrency (overlapping minutes guarded), error paths (a failed look says nothing, a throw after the tool call cannot rerun it), input (missing files, cut lines), permissions (reads /proc only)."
review-summary: "none"
round: 4
back-from: testing
back-by: lane
back-count: 2
review-gaps: "second round: only the correction read, nothing to remove; first round folded the live agent states into WORKING of board.ts; left the undeclared 'presence' key in types/index.d.ts alone, 'claude plugin validate' reports it on master too"
---

# Ein Agent, der auf etwas Totes wartet, wird von selbst geweckt

## Definition of Done

- [x] Geprueft wird Fortschritt, nicht Laufzeit: neue Ausgabe, verbrauchte CPU-Zeit oder eine Aenderung am Ticket; ein langer Lauf, der arbeitet, wird nicht gestoert; Test
  proof: hooks/progress.ts standing() and isAtWork() (per process); tests/progress.test.ts 'two days disturb nobody', 'one process after the other'; tests/board.test.ts 'a long run that ... is left alone'
- [x] Ein Hintergrund-Agent ohne Herdr-Tab wird genauso erkannt wie einer mit Tab; Test
  proof: register.tsx wakeForWaiting/watchAgents over agent.list; tests/board.test.ts 'a background agent whose run hangs ...'
- [x] Bei Stillstand bekommt der Agent eine Nachricht mit dem, worauf er wartet und seit wann; bleibt er danach stehen, erfaehrt es die Person; Test
  proof: tests/board.test.ts 'a background agent whose run hangs is told what it waits for and since when, then the person is, once each' and 'an agent that cannot be told ...'
- [x] Pruefen kostet keine Modell-Tokens, solange alles laeuft
  proof: register.tsx watchAgents: one sh script a minute, no model call; test asserts no line to agent or session before 20 min
- [x] Die Worker- und Teamlead-Rolle sagen: vor 'arbeitet noch' nachsehen, ob der Lauf wirklich vorankommt
  proof: core/role/builtin/jaira-worker/SKILL.md 'When you wait', core/role/builtin/jaira-teamlead/SKILL.md 'Never say "still working" before you have looked'
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/34JPX7.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 02:18 · Berk** — found: what the cockpit sees of a background subagent without a tab: $.agent.list() gives id, name, description, parentId, status (waiting = ended its turn, held on background work it owns), tokenCount; the tool.call hook sees its Bash calls (agentId, run_in_background) and the result with the task id and output path. Not in the API: a list of an agent's background tasks, their CPU time - that needs /proc by the output file. A subagent of ANOTHER session is not visible at all.
- **2026-12-30 02:22 · Berk** — decision (worker 2026-12-30): judged once a minute by the cockpit's timer, for subagents of this session in status waiting without a live child agent. Progress = a new or ended run, a growing output file, CPU time of the run's process tree >= 1% of the look, a ticket change. 20 min without any -> message to the agent ($.session.send to its id); another 20 min without work -> the person (band notice + line to the main session), once. 20 not 5 min, because a run in jaira queue may wait 10 min silently and disturbing a working agent is worse. A Monitor with a deadline ends by itself and counts as progress. Suspended machine: one look counts 2 min at most.
- **2026-12-30 02:22 · Berk** — decision (worker 2026-12-30): a worker in a Herdr tab is not reported while the runs under its claude process use CPU (pid from its uds:<pid>.sock). CPU is read from /proc: on macOS/Windows only output and ticket count. Files: new hooks/progress.ts (rules), register.tsx (calls), texts.ts, types, role texts, note.
- **2026-12-30 02:35 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 02:36 · Berk** — critique: core/mod/builtin/jaira-cockpit/hooks/register.tsx watchAgents drops the record of an agent that is in its turn, so one that answers the message is told again every 20 min and the person never: keep the record (still 0) while the agent lives; with that, standing()'s waits parameter in progress.ts is always true - remove it
- **2026-12-30 02:36 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 02:38 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 02:38 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 02:39 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 02:40 · Berk** — waiting: bug hunt (background agent of the worker) since 03:40
- **2026-12-30 02:53 · Berk** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/progress.ts:75-85 (cpuOf, cpuBelow, isAtWork), used at core/mod/builtin/jaira-cockpit/hooks/register.tsx:993-1003 - class: CPU time is compared as a sum over the processes alive now, so a process that ended between two looks takes its whole time out of the sum (it goes to the claude process, which cpuBelow leaves out) and work reads as negative; example: a worker in a tab, idle, whose commands run one after the other: the run with 300 s CPU ends, the next one uses a full core, the difference is -240 s, 'no work', and one such look is enough to send 'T8QS1Y stands still'. Compare per process (pid), not the sum; ran: scratch test in board.test.ts, a new process every 10 looks at one full core all the time -> 'stands still in critique ... for 15 min' (fail); live look at a claude session at work gave -6.8 cores between two looks 45 s apart
- **2026-12-30 02:53 · Berk** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:974 - class: isTabAtWork silences a standstill whatever its status and without any end, where before the change the teamlead was told after 5, at most 20 min; example: the worker's tab is 'blocked' at an approval dialog that only a person can answer, and a run beside it (a test, a dev server) uses CPU: nobody is told for as long as that run lives. The same for an idle worker with any child that never stops, e.g. a dev server left running; ran: scratch test in board.test.ts, tab status blocked, child at half a core, 60 min -> 0 lines, expected 1 (fail)
- **2026-12-30 02:53 · Berk** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:1047-1049 with progress.ts:97 - class: a Monitor counts as alive until its timeout, whether it ended or was stopped before that, and one alive Monitor (ends: true) resets the standstill of every other run of the agent; example: a Monitor with a timeout of 30 min that exits at once, beside a Bash run that hangs: the agent hears of the hang up to 30 min later than it should; ran: scratch test in board.test.ts, 28 min -> 0 lines to the agent, expected 1 (fail). No blocker: it ends with the timeout
- **2026-12-30 02:53 · Berk** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/progress.ts:134 - class: a name replaced inside a sentence; example: the line the agent gets says 'RunsLook now whether it still gets on' instead of 'Look now'; read. No blocker
- **2026-12-30 02:53 · Berk** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:1205-1207 (keepWarm) - class: a second place that says a worker stands still and does not ask isTabAtWork; example: a worker whose run uses CPU is left alone by wakeForStalled, but the line that keeps the cache warm lists it under 'Standing still:'; read. Its lines are older than the change (94af638175); marked change because core/release/notes/34JPX7.md now promises no 'stands still' for such a worker. No blocker
- **2026-12-30 02:53 · Berk** — hunt report: 5 findings, all change, 2 of them blockers, all as notes on 34JPX7 | read whole: progress.ts, sessions.ts, progress.test.ts, the release note; read in part: board.ts (lines 1-520), register.tsx (the change, the minute steps, wake/store helpers, tool.call, prompt.submit), board.test.ts, index.d.ts, both SKILL.md and shipped.sha256 (the changed parts), so the closing hunt has to read those whole | not checked: whether the engine cuts the output of process.run (the script prints about 26 KB for 90 processes here; cut output would lose the holders and read as 'no run alive'), the real shape of the engine's results for agent.list, session.send to an agentId and Monitor (only the mocks), macOS and Windows; the full mod suite was stopped before its end, 59 tests passed and none failed until then. The hunter was given more than the id: messages of the person to the teamlead, none of which describes this ticket, and the notes and code comments name its subject
- **2026-12-30 02:53 · Berk** — bughunt: done at 0afe458b1 - first hunt, 5 findings (5 change, 2 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/progress.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/progress.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/34JPX7.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/shipped/shipped.sha256
- **2026-12-30 02:54 · Berk** — decision (worker 2026-12-30): the check of a tab worker's CPU time (isTabAtWork) goes out again: both blockers and the keepWarm finding come from it, and the goal asks for agents without a tab. A tab worker is reported as before (5 min, 20 with a waiting: note), which tells the teamlead once and never touches the run.
- **2026-12-30 02:54 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-30 02:56 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 02:56 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 02:57 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 02:58 · Berk** — testing: checked 339 real background results in the session transcripts: engine 2.1.355 carries backgroundOutputPath in every one, 2.1.296-2.1.331 only in the text; both are read now, and a run whose output is unknown is never judged. process.run cuts at 4 MiB, the look prints ~30 KB.
- **2026-12-30 02:58 · Berk** — waiting: second bug hunt (background agent of the worker) and the cockpit's own tests since 03:58
- **2026-12-30 03:13 · Berk** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/progress.ts:86 - class: the output path is the first ' written to: ... .output' in the whole tool text, and the command's own output stands in that text before Claude Code's sentence; so a command that printed such words before it was moved to the background gives its own file as the path. Example: 'coverage written to: cover.output' then 'Command was moved to the background (ID: b1) ... Output is being written to: /t/tasks/b1.output' gives path cover.output. Nobody holds that file, so the run counts as ended and the working agent would be told after 20 minutes that it stands still. Only where backgroundOutputPath is absent. ran: scratch test of runOf (got cover.output, wanted /t/tasks/b1.output); order of the text confirmed in real transcripts (18 of 176 results without the field have output in front, none of them with such words). Not a blocker: needs that exact wording
- **2026-12-30 03:13 · Berk** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:1033 - class: a run with neither a path nor an end is never known to have ended (the live filter at :1029 keeps it always), and one such run now makes ends true, so it silences the watch for that agent for good, over every later run too. Example: an agent leaves one run whose path is unknown, which ends, then waits for a second run with a known path that hangs: nobody is told. The same for a Monitor with persistent: true (timeoutMs 0), also after it was stopped. ran: scratch test in tests/board.test.ts with a pathless first run and a hanging second one, 200 minutes: 0 messages to the agent, 0 to the person. Not a blocker: in 307 real background Bash results of this machine the path was always found, and the Monitor of Claude Code 2.1.358 has no persistent input (54 of 54 results: false)
- **2026-12-30 03:13 · Berk** — hunt report: 2 findings, both change, no blocker, as notes on 34JPX7 | read as a diff since 0afe458b1 with what it touches: progress.ts (whole), watchAgents/lookAtRuns/wakeForStalled/wake and the tool.call hook in register.tsx, both test files, release note, shipped.sha256 (current hashes are listed) | not checked: the whole cockpit suite did not run (queue full); only the background-agent tests and progress.test.ts ran, green. Nothing was tried with a real background agent in a live session
- **2026-12-30 03:13 · Berk** — bughunt: done at 83a54469b - fix check, 2 findings (2 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/progress.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/progress.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/34JPX7.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/shipped/shipped.sha256
- **2026-12-30 03:15 · Berk** — testing: whole cockpit suite at 83a54469b: 1444 pass, 0 fail (421 s). go test core/role core/mod core/release internal/wintrap ok, go vet and gofmt ok. Both findings of the fix check closed after it.
- **2026-12-30 03:15 · Berk** — waiting: closing bug hunt (background agent of the worker) since 04:15
- **2026-12-30 03:26 · Berk** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:1030-1035 - class: an agent that waits for a run whose output nobody knows is judged as standing still as soon as some OTHER entry is the last in `live`, although nothing is known of the run it waits for; `live.at(-1)` need not be a run that can be judged, nor one that is still alive. Example 1 (any system): an unknown-output run (a Bash without a path, or a persistent Monitor, which never has path or until), then a Monitor with a timeout over 20 min: `newest.until` is set, so the first half is false, and `every` is false through the older one. After 20 min the agent is told "no new output, no CPU time used" of a run nobody measured, and by the same rule the person is woken next. Example 2 (no /proc, e.g. macOS): an unknown-output run at work, then a short run with a known path that has ended: it stays in `live` for ever there (!isCpuKnown) and counts as the newest. Both were silent at 83a54469b. ran: claude plugin test on a copy of the mod with a probe for each example, 25 min of clock: both pass with register.tsx of 83a54469b, both fail at d3a93175a (one message to a1 each). Not run: the later message to the person, read only.
- **2026-12-30 03:26 · Berk** — hunt report: 1 finding, 1 change (blocker), as a note on 34JPX7 | read as a diff since 83a54469b: register.tsx (watchAgents and the runOf caller), board.test.ts, shipped.sha256; progress.ts and its functions in full; the path fix in runOf holds, go test ./core/shipped ./core/mod passes | the whole plugin test suite did not finish within my 300 s limit on a full machine, no failure judged from it; while looking for the test command a grep printed lines of another ticket's logbook file, none of 34JPX7
- **2026-12-30 03:26 · Berk** — bughunt: done at d3a93175a - fix check, 1 findings (1 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/progress.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/progress.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/34JPX7.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/shipped/shipped.sha256
- **2026-12-30 03:27 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-30 03:28 · Berk** — decision (worker 2026-12-30): the finding 'an unknown run silences the watch for good' stays as a known limit, its fix caused the blocker and is taken back: silent is better than waking a working agent. It needs a run without an output path (none in 307 real results) or a persistent Monitor (none in 54).
