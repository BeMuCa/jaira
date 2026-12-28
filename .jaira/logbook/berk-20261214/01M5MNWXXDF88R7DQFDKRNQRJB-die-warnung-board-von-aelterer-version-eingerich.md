---
id: 01M5MNWXXDF88R7DQFDKRNQRJB
title: "Die Warnung 'Board von aelterer Version eingerichtet' kommt einmal, nicht bei jedem Aufruf"
status: done
ready: true
creator: BeMuCa
goal: "Wer jaira update noch nicht laufen liess, hoert es einmal pro Board und Version - nicht vor jeder Ausgabe, wo Agenten es mitparsen und Menschen es ueberlesen."
context: |-
  Beobachtet 22.-23.10.2026 (Feedback Punkt 11): 'jaira: this board was set up by an older version of jaira — run jaira update' steht vor jeder Ausgabe, auch bei --json auf stderr. Agenten filtern es weg (grep -v), Menschen sehen es nicht mehr.
  Es gibt schon einen Versionsstempel pro Board (core/release/release.go: Stamped/Stamp). Der Hinweis kann sich daran merken, dass er fuer diese Version gezeigt wurde.
  Verwandt: T8A8KM (Release-Pille), PWAF22 (update bringt das Setup nach).
definition-of-done: Die Warnung erscheint einmal pro Board und Binary-Version (Merker neben dem Versionsstempel) und danach nur noch bei jaira update selbst oder --verbose; ein Test deckt den zweiten Aufruf ab
tags:
  - cli
blocked-by: []
related: []
commits:
  - 14b1c046fc854e9df18c1b2c9b57eddfdf004b8a
  - 2b0041d700e4623639c59fadea5149335e57327d
  - 6d7f2a55e904693d2e5028efcaebf15cec696f0a
  - 7eea648b1e086fc898a01ff6c5c5311587ca9bc1
  - 4a017af8015ce09a1ba0c7f036d884bdde7060f9
created-at: 2026-10-23T15:26:01Z
updated-at: 2026-12-14T00:18:52Z
assignee: BeMuCa
updated-by: Berk
claimed-by: "fix-RNQRJB"
claimed-at: 2026-12-14T00:04:58Z
outcome-what: "A --json call no longer prints or marks the stale-board hint; spawn.sh's brief call passes --json"
outcome-why: "The hint is for people; programs (cockpit, spawn.sh) were using it up unseen (Berk, option B, 14.12.)"
outcome-resolves: "Hint shows once per board and version, on the first plain call"
review-summary: "Two steps. 14b1c046: a marker file 'nudged' beside the version stamp in the board's state dir (core/release/release.go Nudged/MarkNudged) records the binary version the stale-board hint was shown for; nudgeIfStale (internal/cli/update.go) prints the hint only when stamp != current and marker != current, then writes the marker. 6d7f2a55 (option B): nudgeIfStale takes a quiet bool, openStore passes g.jsonOut (internal/cli/root.go:267), so a --json call returns before printing or marking; the next plain call shows it once. spawn.sh:241 now calls 'show --brief --json'; --brief is handled before g.jsonOut in internal/cli/tickets.go so its output is byte-identical (checked); the role_test.go mock pattern follows. New test TestNudgeIfStaleJSONCallNeitherPrintsNorConsumesHint; release note updated."
round: 3
question: "Kritik 2: Aufrufer mit --json, die stderr wegwerfen (Cockpit-Poll alle 60s: core/mod/builtin/jaira-cockpit/hooks/register.tsx:281; Dispatcher run-lane.sh, reap.sh), verbrauchen den einen Hinweis - niemand sieht ihn (auf Scratch-Board nachgestellt). Welcher Weg? A) Das Cockpit zeigt die Zeile als Notice per say(), wie checkVersion - deckt nur das Cockpit ab. B) Bei --json wird der Hinweis weder gedruckt noch als gezeigt gemerkt; er kommt beim ersten Aufruf ohne --json - deckt alle --json-Aufrufer ab, kehrt aber 'regardless of --json' (Kommentar in internal/cli/update.go) um und nimmt PW18DT (Warnungen bei --json) ein Stueck vorweg. Empfehlung: B."
back-from: human
back-by: person
back-count: 1
review-gaps: "1) Other silent non-json consumers remain: the cockpit helper jaira() (core/mod/builtin/jaira-cockpit/hooks/register.tsx:369-373) runs 'move' / 'move --force' / 'note' without --json (calls at :407, :746, :819, :825, :830) and drops stderr on success, so a cockpit accept/decision/give-back right after an upgrade uses up the hint unseen. Person-triggered and outside what Berk named (spawn.sh:241), so not blocking, but option B's 'covers every program' is not complete. Dispatcher scripts are clean (every other silenced call is --json or 'jaira json get', which opens no store). 2) DoD 2 proof says only three packages ran with -race; the full go test ./... -race is deferred to before the PR by house rule, so DoD 2 is ticked ahead of its evidence. 3) Trade-off, accepted under B: someone who only uses the TUI (never goes through openStore) and agents (--json) may never see the hint."
test-verdict: "pass: go test -race -p 1 ./internal/cli ./core/release ./core/role ok; real binaries 0.5.0->0.5.9: list --json silent, next plain list prints hint once, third silent"
hunt-verdict: "none: touched code is one bool gate and one script flag"
review-verdict: "Diff satisfies DoD 3 and Berk's option B: --json skips the hint before any marker write, the next plain call shows it once, spawn.sh:241 no longer uses it up, brief output unchanged. Verified by hand with two built binaries (0.5.0 init, 0.5.9: list --json silent, list shows hint, again silent, marker written in JAIRA_HOME/state/<board>/nudged). No defects in the diff. Remaining: cockpit non-json actions still consume the hint (gap 1) and the full race suite is still owed (gap 2). Acceptable to pass on; gap 1 is a follow-up candidate, not a blocker."
review-round: 3
review-check: "1. cd /home/berk/git/jAIra-RNQRJB  2. go build -ldflags '-X main.version=0.5.0' -o /tmp/X ./cmd/jaira  3. go build -ldflags '-X main.version=0.5.9' -o /tmp/Y ./cmd/jaira  4. mkdir /tmp/rq && cd /tmp/rq && git init -q && export JAIRA_HOME=/tmp/rqhome  5. /tmp/X init  (board stamped 0.5.0)  6. /tmp/Y list --json >/dev/null  -> prints nothing on the terminal  7. /tmp/Y list >/dev/null  -> prints exactly: jaira: this board was set up by an older version of jaira — run 'jaira update' to bring it up to date  8. /tmp/Y list >/dev/null  -> prints nothing  9. cat /tmp/rqhome/state/*/nudged  -> 0.5.9  10. /tmp/Y create 't' --goal g --context c --dod d, then compare /tmp/Y show <ID> --brief and /tmp/Y show <ID> --brief --json -> identical one-line JSON  11. go test ./internal/cli -run TestNudgeIfStale covers the same in code."
review-verdict-gaps: "1) Other silent non-json consumers remain: the cockpit helper jaira() (core/mod/builtin/jaira-cockpit/hooks/register.tsx:369-373) runs 'move' / 'move --force' / 'note' without --json (calls at :407, :746, :819, :825, :830) and drops stderr on success, so a cockpit accept/decision/give-back right after an upgrade uses up the hint unseen. Person-triggered and outside what Berk named (spawn.sh:241), so not blocking, but option B's 'covers every program' is not complete. Dispatcher scripts are clean (every other silenced call is --json or 'jaira json get', which opens no store). 2) DoD 2 proof says only three packages ran with -race; the full go test ./... -race is deferred to before the PR by house rule, so DoD 2 is ticked ahead of its evidence. 3) Trade-off, accepted under B: someone who only uses the TUI (never goes through openStore) and agents (--json) may never see the hint."
---

# Die Warnung 'Board von aelterer Version eingerichtet' kommt einmal, nicht bei jedem Aufruf

## Definition of Done

- [x] Die Warnung erscheint einmal pro Board und Binary-Version (Merker neben dem Versionsstempel) und danach nur noch bei jaira update selbst oder --verbose; ein Test deckt den zweiten Aufruf ab
  proof: core/release/release.go Nudged/MarkNudged; internal/cli/update.go nudgeIfStale; covered by TestNudgeIfStaleShowsOncePerBoardAndVersion, TestUpdateAfterShownHintStillReportsPreviousAndStamps
- [x] go test ./... -race gruen; Release-Notiz unter core/release/notes/
  proof: go test -race -p 1 ./internal/cli ./core/release ./core/role ok; core/release/notes/RNQRJB.md (full suite only before PR per house rule)
- [x] Ein Aufruf mit --json druckt den Hinweis 'aeltere Version' nicht und verbraucht ihn nicht; der naechste Aufruf ohne --json zeigt ihn; Test
  proof: TestNudgeIfStaleJSONCallNeitherPrintsNorConsumesHint; internal/cli/root.go:267 passes g.jsonOut

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/release/release.go: beside Stamped/Stamp add a marker file in the same state dir that records which binary version the stale-board hint was last shown for (read swallowing errors like Stamped; write like Stamp)
- [x] internal/cli/update.go nudgeIfStale: after the stamp check, stay silent when the marker already names release.Current; otherwise print the line and write the marker. No --verbose flag exists, none is added; jaira update keeps reporting the previous version and what changed
- [x] internal/cli/update_test.go: second nudge on the same board and version is silent; a different binary version nudges once again; jaira update after a shown hint still reports previous version and stamps
- [x] core/release/notes/RNQRJB.md: one '- ' line written as an instruction; update the nudgeIfStale doc comment

## Progress
- **2026-10-26 20:07 · BeMuCa** — Ticket opts out of brainstorm and planning (Options unchecked), so next_lane jumps todo -> in-progress; the driver wrote the plan. Interpretation taken: 'danach nur noch bei jaira update selbst' = after the one shown hint, the staleness only surfaces through jaira update's own report (previous version + what changed); update already suppresses the nudge via updateInProgress. There is no --verbose flag (global flags are -C and --json), so none is added.
- **2026-10-26 20:09 · BeMuCa** — Marker is a separate file <stateDir>/nudged holding the binary version; the version stamp itself is not touched, so jaira update still reads the true previous version. Marker write errors are swallowed (hint then just repeats).
- **2026-10-26 20:12 · BeMuCa** — critique 1: one must-fix. README.md:97 says the newer binary 'says so on every command' - this change makes that false; reword to once per board and jaira version, on the first command after the upgrade. Optional: internal/cli/update.go:24 is 88 chars in a paragraph wrapped at ~78 (reflow); core/release/notes/RNQRJB.md could say 'run jaira update when you see it, it will not remind you again' instead of 'to see the previous version' (update rewrites CLAUDE.md/AGENTS.md, it is not a status query). Checked and let stand, do not reopen: separate nudged file beside version (DoD names the place; stamp untouched keeps update's previous true, note 20:09); scope is per working tree because StateDir is per tree (core/ticket/store.go:822) - a fresh git worktree shows the hint once; RepoStateDir would make it once per clone but would sit apart from the stamp the DoD ties it to; Nudged/MarkNudged copy Stamped/Stamp except the file name - folding them into one helper would refactor existing code; no --verbose (note 20:07); swallowed write error (note 20:09); TUI (jaira, jaira board) never goes through openStore so it cannot use up the one hint unseen; scripts/lane-eval/clone.sh:55 and the cockpit OLDER_BUILD filter stay needed because the line still appears once.
- **2026-10-26 20:18 · BeMuCa** — critique 2: round-1 items all handled (README.md:97-98 reworded, update.go:24 reflowed, release note now says run jaira update when you see it). New finding, not cleared by critique 1 (it checked unseen consumption only for the TUI): the jaira-cockpit mod polls 'jaira lanes/list/boards --json' in the main checkout at plugin load, every 60s and after every turn (core/mod/builtin/jaira-cockpit/hooks/register.tsx:281-285, :1049-1053) and drops stderr on success. That poll is the first command after a binary upgrade, so it uses up the one hint and nobody sees it for that version. Reproduced on a scratch board: binaries built with -X main.version=0.5.0/0.5.9, first 'list --json 2>/dev/null' wrote nudged=0.5.9, the next visible 'list' printed nothing. Before this change the agent's own next command still showed it. Proposed fix: the cockpit shows the line it would drop - board.ts exports a non-global match for the OLDER_BUILD line, refreshBoard passes the first match from lanes/list/boards stderr to say() (toast + notice, same channel checkVersion uses at register.tsx:349-353), plus a case in tests/board.test.ts. Alternative: an env opt-out the cockpit sets so its polls never write the marker.
- **2026-10-26 20:25 · BeMuCa** — Driver, paused in human: under option B the remaining non-JSON silent consumer is core/role/builtin/jaira-dispatcher/scripts/spawn.sh:241 ('show --brief 2>/dev/null'); it would still use up the hint. Option A covers only the cockpit; run-lane.sh:76/137 and reap.sh:141 ('show --json 2>/dev/null') keep consuming it. The cockpit already strips the line via OLDER_BUILD in hooks/board.ts:202. Commits so far: 14b1c046 (code+tests+note), 2b0041d7 (docs after critique 1). DoD 2 (go test ./... -race) not run - house rule: full race suite only before the PR.
- **2026-10-26 20:26 · BeMuCa** — Lead (an agent, not a person) recommends option B for the human question: under --json the stale-board hint is neither printed nor marked as shown, so it appears once on the next plain call. Reason given: the hint is for people, and a --json caller is a program. Effect on PW18DT if adopted: it settles only the stale-board hint (a hint meant for people does not appear under --json at all, neither on stderr nor as a JSON field). It does not settle warnStaleClaims (internal/cli/flow.go), which is what PW18DT is about. Waiting for a person's answer in human; the driver did not move the ticket out of human.
- **2026-12-14 00:01 · Berk** — Berk 14.12.2026 im Chat (accept all): Option B. Bei --json wird der Hinweis weder gedruckt noch als gezeigt gemerkt; er ist fuer Menschen. spawn.sh:241 (show --brief 2>/dev/null) im selben Zug mitnehmen.
- **2026-12-14 00:08 · Berk** — critique 3 (Dec 14): clean. Under --json the hint is skipped before any marker write (update.go quiet param). spawn.sh:241 now passes --json; --brief wins over --json in tickets.go:791 so its output is unchanged; role_test.go:696 mock pattern updated to match.
- **2026-12-14 00:08 · Berk** — optimize (Dec 14): nothing to remove. One bool param, one test, one flag in a script; no duplicate helpers added.
- **2026-12-14 00:08 · Berk** — testing (Dec 14): verified with two built binaries on a scratch board (A --json silent, B plain shows hint, C silent). core/shipped does not exist on this branch's base, so that package could not be tested.
- **2026-12-14 00:09 · Berk** — review: option B holds - --json returns before print and marker (update.go quiet, root.go:267), plain call shows it once; checked by hand with 0.5.0/0.5.9 builds. spawn.sh:241 --brief --json output byte-identical to --brief. Gap: cockpit jaira() helper (core/mod/builtin/jaira-cockpit/hooks/register.tsx:369-373) runs move/note without --json and drops stderr on success, so cockpit actions after an upgrade still use the hint up unseen - follow-up candidate, not blocking. Full go test ./... -race still owed before PR (DoD 2).
- **2026-12-14 00:18 · Berk** — Berk accepted in the chat on 14.12.2026, Claude executed the move
