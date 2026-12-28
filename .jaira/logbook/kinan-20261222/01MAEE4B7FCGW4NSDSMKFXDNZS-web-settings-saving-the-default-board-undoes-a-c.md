---
id: 01MAEE4B7FCGW4NSDSMKFXDNZS
title: "Web Settings: saving the default board undoes a change made elsewhere since the page was read"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: Saving the default board on the web Settings page never silently undoes a lane or option that was changed somewhere else in the meantime.
context: |-
  What is wrong: the default board is saved as one whole selection, with no check whether it changed since the page was read.
  Where: core/web/ui/src/features/edit-settings/model/settings.ts selection(), sent from core/web/ui/src/pages/settings/ui/SettingsPage.svelte.
  Seen: page open; another tab or the terminal turns lane backlog off; change only another box and press Save default board. Backlog is on again on disk and nothing is said.
  Older than CF12T1 (blame 8f934035b), found by its bug hunt and reproduced in a browser on the build before that ticket.
  Possible ways: send only the boxes that were changed, or send the version that was read and refuse when it is old.
definition-of-done: "a default-board save changes only what the person changed on this page, or is refused with a message when the board changed elsewhere; test"
tags:
  - web
blocked-by: []
related: []
follows: 01MAD5QC7QA7YAADA2KMCF12T1
commits:
  - 2279aecd6d4a885f383fccbe8249873d5592e449
  - 65265fbc9cd5a733804490df3fd0a66e91729dd8
  - fd20f159e9ed53bc9db4a16435c07f3dd514da66
  - 8d110e524cd6f71372b79c874c2db40b76d49bbe
  - 01e4b02111e801a370a66ed2edcadbec61937817
created-at: 2026-12-22T08:33:18Z
updated-at: 2026-12-22T14:25:33Z
updated-by: Kinan
claimed-by: DZQ75T-513609
claimed-at: 2026-12-22T11:00:56Z
outcome-what: A default-board save now names the version it read (hash of what is on plus warnings) and is refused 409 when the board changed; check and write are under a lock file; the Save button is disabled while its own save is out.
outcome-why: "The whole selection was saved unchecked, so it silently undid a lane or option changed elsewhere since the page was read."
outcome-resolves: "A stale or missing version writes nothing and shows a message; ticks stay, other boxes show the disk, a second press saves both. Checked: concurrency (lock file, two repos/servers; terminal and editor take no lock), error paths (409 writes nothing, lost answer re-reads), unusual input (no version, broken or missing file), permissions (nothing new trusted from the client)."
review-summary: "The settings answer now carries a version of the default board: a hash of the lanes and options that are on, plus the warnings. Save default board sends that version back. If the board was changed meanwhile, in another tab, in the terminal or in the file, the save is answered 409 and nothing of the request is written. The check and the write happen under one lock file, so two web servers or two repositories cannot slip past each other. On the page the person's own ticks stay, the other boxes are read again, and a second press saves both changes. The button is off while its own save is out, so a save never refuses itself. Checked by a run: editing a lane file in the lane editor on the same page does not cause a false refusal."
review-gaps: |-
  note: limit: the terminal and a text editor do not take the lock, so a change they make in the milliseconds between check and write is not seen (planning note).
  note: limit: a save that names a lane whose file has left the catalogue answers 400 and not 409; it writes nothing, and the page reads the boxes again.
  note: elsewhere: internal/tui/defaultboard.go save() - the terminal's default board screen still overwrites a change made elsewhere; filed as 3MK5JX
test-verdict: "pass: 65265fbc, clean clone: go vet ok, go test -race 42 packages ok, npm test 477/477, npm run build leaves dist unchanged, e2e 118/118 Chromium and Firefox. DoD 1-4 verified (TestWebDefaultBoard*, e2e default-board tests). Real servers: stale or missing version 409 and nothing written, logbook_days in the same request included; two servers saving at once, 30 rounds, always one 200 and one 409."
hunt-verdict: "pass: bughunt done at ebb050a7, 0 change open, 1 pre-existing already filed as 3MK5JX"
review-verdict: "accept: all four definition-of-done items hold in the code; the version, lock and refusal tests pass at ebb050a7; no blocker"
review-round: 1
review-verdict-gaps: |-
  note: limit: the terminal and a text editor do not take the lock, so a change they make in the milliseconds between check and write is not seen (planning note).
  note: limit: a save that names a lane whose file has left the catalogue answers 400 and not 409; it writes nothing, and the page reads the boxes again.
  note: elsewhere: internal/tui/defaultboard.go save() - the terminal's default board screen still overwrites a change made elsewhere; filed as 3MK5JX
review-check: |-
  Setup, once for all eight tickets, in a terminal inside a checkout of this branch:
  1. mkdir -p ~/jaira-try && docker run --rm -u $(id -u):$(id -g) -v "$PWD":"$PWD" -v ~/jaira-try:/out -v ~/.cache/jaira-go:/c -e HOME=/tmp -e GOCACHE=/c/build -e GOMODCACHE=/c/mod -e GOFLAGS=-buildvcs=false -w "$PWD" golang:1.27 go build -o /out/jaira ./cmd/jaira
  2. cd ~/jaira-try && export JAIRA_HOME=~/jaira-try/home && for r in one two; do git init -q --bare $r.git; git clone -q $r.git $r; (cd $r && ../jaira init </dev/null); done
  3. ./jaira web --port 4800   -> the browser opens a board with the repositories one and two. Nothing here touches your real boards.
  Then:
  4. Choose Settings in the sidebar (or press S). Scroll to Default board. Open the same page in a second browser tab.
  5. In tab 2 untick the first lane and press Save default board -> "Saved".
  6. In tab 1, without reloading, untick the second lane and press Save default board -> a red line says the default board changed since this page read it. The first lane is now unticked too, your tick on the second lane is still there.
  7. Press Save default board again in tab 1 -> "Saved". Reload tab 2 -> both lanes are unticked.
---

# Web Settings: saving the default board undoes a change made elsewhere since the page was read

## Definition of Done

- [x] a default-board save changes only what the person changed on this page, or is refused with a message when the board changed elsewhere; test
  proof: TestWebDefaultBoardSaveRefusedWhenChangedElsewhere (internal/cli/web_config_test.go); e2e 'a default board changed elsewhere is not undone by a save here'
- [x] npm test, npm run e2e and go test ./... -race green; dist rebuilt; release note line added
  proof: npm test 471/471; e2e 80/80 Chromium and Firefox; go vet and go test -race ./... green except one core/role timing test that passed alone; dist rebuilt; core/release/notes/FXDNZS.md
- [x] the version is required and covers every way the board can change: a save without it, or with an old one, is refused 409 and writes nothing (also no other field of the same request), whether the change came from another tab, another repository's page, the terminal or an edit of the file; Go test
  proof: internal/cli/web_config.go defaultBoardFrom; TestWebDefaultBoardSaveRefusedWhenChangedElsewhere, TestWebDefaultBoardSaveWaitsForTheLock
- [x] after the refusal the person's own ticks stay, every other box shows what is on disk now, and pressing Save default board again saves both changes; the page's own earlier save never causes a refusal; browser test
  proof: e2e 'a default board changed elsewhere is not undone by a save here' and 'Save default board waits for its own answer' (both fail on the pre-fix binary)

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/web/config.go: add Version string json:"version" to DefaultBoardData and to DefaultBoardPatch. Comment: hash of what is on plus the warnings; a save names the version it read and is refused 409 when it is no longer current. Extend the PATCH usage text in configRoutes with "version": "<from GET settings>" inside default_board.
- [x] internal/cli/web_config.go: move the default-board half of settingsNow into func defaultBoardNow(set *lane.Set) (*lane.DefaultBoard, web.DefaultBoardData, error): one lane.LoadDefaultBoard, Selected, the rows, Warnings from lane.Validate, and Version = sha(json.Marshal of []any{ids of lanes that are on, names of options that are on, Warnings}) with the existing sha(). settingsNow calls it. Hash only what is on: a new lane that is off must not change the version. Do not hash the raw file.
- [x] internal/cli/web_config.go defaultBoardFrom: call defaultBoardNow(set) in place of lane.LoadDefaultBoard; keep the two name checks first (400), then if p.Version != data.Version return fmt.Errorf("the default board changed since this page read it; check the boxes and save again: %w", web.ErrConflict). No special case for an empty version.
- [x] internal/cli/web_config.go PatchSettings: inside 'if b := p.DefaultBoard; b != nil', before lane.Load, os.MkdirAll(filepath.Dir(lane.DefaultBoardPath()), 0o755), then unlock, err := ticket.LockFile(lane.DefaultBoardPath() + ".lock") and defer unlock(), so check and write are one step for two repositories of one server and for two servers (w.mu is per repository). Keep the write order as it is. Do not touch RemoveLane, core/lane, core/ticket or internal/tui.
- [x] internal/cli/web_config_test.go: TestWebDefaultBoardSettingRoundTrip sends the version from its GET. Add lane.DefaultBoardPath() to the roots of snapshot(). New TestWebDefaultBoardSaveRefusedWhenChangedElsewhere: GET v0; subtests, each 409 with snapshot() unchanged: lane.SaveDefaultBoard with one lane fewer, one option more, a lane id nobody has; a request with no version; a request that also carries logbook_days. Then GET again and save with the new version: 200, prose body of the file kept, and the version in the answer is good for a further save.
- [x] same test file: TestWebDefaultBoardVersionIgnoresOtherWrites (PATCH logbook_days, and b.newLane(deployLane) which is off, leave the version as it was) and TestWebDefaultBoardSaveWaitsForTheLock (test holds ticket.LockFile on the .lock path, PATCH with v0 runs in a goroutine through b.do, wait 50 ms, change the file with lane.SaveDefaultBoard, unlock: the PATCH answers 409).
- [x] core/web/ui/src/features/edit-settings/model/types.ts: version: string in Settings.default_board and in SettingsPatch.default_board. model/settings.ts selection(): return version: db.version too (withTicks already carries it through its spread). model/settings.test.ts: version in the fixtures; 'the default board selection is what is on' expects it; new test 'a selection with ticks over it names the version that was read'.
- [x] core/web/ui/src/pages/settings/ui/SettingsPage.svelte: make saving a $state<Record<string, number>>({}) and set disabled={!!saving.board} on Save default board, so a second press cannot send the version the first press is about to replace. Nothing else: write() already keeps the ticks on a refusal, shows it under the row, and shown.write reads the settings again, which brings the new version.
- [x] core/web/ui/e2e/move.e2e.ts: patchElsewhere first reads GET settings and puts that default_board.version into p.default_board when p has one (all present callers keep working). New test 'a default board changed elsewhere is not undone by a save here': reload; click box 2; patchElsewhere flips lane 1; press Save default board: alert under the row, server still has lane 1 flipped and lane 2 as before; box 1 comes to show the new value, box 2 keeps the tick; press again: Saved, server has both. New test 'Save default board waits for its own answer': hold the PATCH with holdBack, button is disabled, release, change another box, press: Saved, no alert. Restore the board at the end of both.
- [x] docs/superpowers/specs/2026-12-19-web-board-design.md, row GET/PATCH settings: default_board is {lanes, options, version}; a missing or stale version is 409 and nothing is written. Release note core/release/notes/FXDNZS.md, one line: when Save default board says the board changed elsewhere, check the boxes and press it again; the save no longer undoes that change.
- [x] npm test; npm run build (dist); go vet and go test ./... -race; npm run e2e in Chromium and Firefox; commit fix(FXDNZS).

## Progress
- **2026-12-22 10:14 · Kinan** — Planned. Design: version check, not a merge of changed boxes.
Why the version hashes what is on plus the warnings, not the file: with no file the board is the built-ins, so a lane file can change it while default-board.md stays the same; and a new lane that is off, made in the editor on this same page, must not cause a false refusal. The warnings carry names in the file that no lane has, which a save would drop.
Who calls PATCH /api/repos/<repo>/settings with default_board: only SettingsPage.svelte, plus internal/cli/web_config_test.go and patchElsewhere in e2e/move.e2e.ts. The terminal calls lane.SaveDefaultBoard directly. So the version can be required, as SaveLaneFile already does. A page left open over an upgrade sends no version and is refused with the same message.
Edges: file missing or broken (same path, no special case); answer lost after the write landed (page reads again, next press has the new version); two servers or two repositories at once (lock file). Known limit: the terminal and an editor take no lock, so a write in the milliseconds between check and save is not seen.
The other settings rows send one value each and undo nothing, so they get no version.
- **2026-12-22 10:30 · Kinan** — Plan followed as written. go test -race full run: core/role TestHerdrHcTabListSaysWhichTerminalDidNotAnswer/ls_hangs failed once under load, passed alone; untouched package.
- **2026-12-22 10:58 · Kinan** — critique at 076ea98a, whole diff read, no finding. Let stand: (1) a save that names a lane whose file left the catalogue answers 400, not 409, because the names are checked first; it still writes nothing, and no change to the default board itself can cause it. (2) The disabled Save button also covers a save still out from the repository left behind; right, because the default board is one file per person. (3) When another row's answer lands out of order, the old version stays until the read that follows; a press in that moment is refused, never written.
- **2026-12-22 13:00 · Kinan** — bughunt: pre-existing: internal/tui/defaultboard.go:125-143 (also 'jaira lanes default', internal/cli/lanes.go:380-415) - class: the other writers of the default board take no lock and check no version; example: the terminal default-board screen is open, the web page saves, then the terminal saves its old selection and the web save is gone without a word. The web-to-web case is covered. read.
- **2026-12-22 13:00 · Kinan** — hunt report: 1 finding (0 change), note on FXDNZS | read whole: web_config.go, core/web/config.go, edit-settings, SettingsPage.svelte, shown.ts | not checked: test files, e2e, spec doc and release notes not read; no browser run, UI timing findings are by reading
- **2026-12-22 13:01 · Kinan** — bughunt: done at 65265fbc - 1 finding (0 change, 1 pre-existing), first hunt; concurrency, error paths, input, permissions checked; files: core/web/config.go internal/cli/web_config.go core/web/ui/src/features/edit-settings/model/settings.ts core/web/ui/src/features/edit-settings/model/types.ts core/web/ui/src/pages/settings/ui/SettingsPage.svelte
- **2026-12-22 13:21 · Kinan** — bughunt: done at 14c52ae4 - 0 findings, follow-up hunt: no change of this ticket's own since 65265fbc, nothing read; files: core/web/config.go internal/cli/web_config.go core/web/ui/src/features/edit-settings/model/settings.ts core/web/ui/src/features/edit-settings/model/types.ts core/web/ui/src/pages/settings/ui/SettingsPage.svelte
- **2026-12-22 13:52 · Kinan** — bughunt: done at ebb050a7 - 0 findings, follow-up hunt: no change of this ticket's own since 14c52ae4, nothing read; files: core/web/config.go internal/cli/web_config.go core/web/ui/src/features/edit-settings/model/settings.ts core/web/ui/src/features/edit-settings/model/types.ts core/web/ui/src/pages/settings/ui/SettingsPage.svelte
- **2026-12-22 13:59 · Kinan** — review: done at ebb050a7
- **2026-12-22 14:18 · Kinan** — report: a default-board save names the version it read and is refused 409 when the board changed; head ebb050a7 on umbrella a61456ca | signoff, context 271k of 1000k, cache warm 60 min after the last answer | nothing for a person; the terminal screen has the same fault, 3MK5JX
- **2026-12-22 14:25 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all tickets that are in signoff"); moved to done with --force on that word
