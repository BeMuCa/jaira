---
id: 01MAEAJ3A3DC628ZDQ4MAD3K6D
title: "Web Settings page: a refused choice stays selected although it was not saved"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: After a refused save each select on the web Settings page shows what the file holds.
context: |-
  When the server refuses a choice on the web Settings page, the select keeps showing the refused value.
  Where: core/web/ui/src/pages/settings/ui/SettingsPage.svelte, the selects for Agents per ticket, Chat model and Notes language. They use value={s.dispatch} and the like; a refusal leaves s unchanged, so Svelte does not set the select back.
  Seen 2026-12-22 in Chromium: value 'lanes', picked 'worker', PATCH answered 409: the error shows under the row and the select still says 'worker'.
  The comment above write() promised the row shows what the file holds. Nothing wrong is saved; a reload shows the truth.
  Older than CF12T1, came with 095710. CF12T1 changes write() in the same file, so do this after it.
definition-of-done: "after a refused save the select shows the saved value and the error stays under the row, for all three selects; browser test"
tags:
  - web
blocked-by: []
related: []
follows: 01MAD5QC7QA7YAADA2KMCF12T1
commits:
  - 60f1f1e1a7be37f2de89558ca05241ca7d7cb3dd
  - 65265fbc9cd5a733804490df3fd0a66e91729dd8
  - fd20f159e9ed53bc9db4a16435c07f3dd514da66
  - 8d110e524cd6f71372b79c874c2db40b76d49bbe
  - 01e4b02111e801a370a66ed2edcadbec61937817
created-at: 2026-12-22T07:30:54Z
updated-at: 2026-12-22T14:25:41Z
updated-by: Kinan
claimed-by: DZQ75T-513609
claimed-at: 2026-12-22T11:00:58Z
outcome-what: "The three server selects keep the pick in state while its save is out, so after a refusal Svelte sets the select back to the saved value."
outcome-why: "value={s.x} was the same string before and after a refusal, so the refused value stayed selected."
outcome-resolves: "Refused picks go back with the error under the row; a newer pick survives an older refusal; a lost answer shows what was saved. Checked: concurrency (two picks of one row), error paths (refusal, lost answer), unusual input (repo switch clears picks), permissions (no change)."
review-summary: "The page now keeps the value picked in a select only while its save is out, and drops it when the answer comes. The select then shows what the server holds: the new value after a save, the old one after a refusal, with the message under the row. This covers Agents per ticket, Chat model and Notes language. When two picks of one row overlap, the refusal of the older one does not take the newer pick away. When the answer is lost, the page reads the settings again and shows what was really saved."
review-gaps: "note: elsewhere: when an older pick of a row is refused after a newer pick was sent, its message stays under the row although the select shows the newer, saved value; core/web/ui/src/pages/settings/ui/SettingsPage.svelte write(), older than this ticket; filed as 739NXS"
test-verdict: "pass: 65265fbc, clean clone: go vet ok, go test -race 42 packages ok, npm test 477/477, npm run build leaves dist unchanged, e2e 118/118 Chromium and Firefox. DoD 1-3 verified (e2e refused-row and older-refusal tests). Real refusal (unwritable home) puts the select back and shows the error; two servers saving different settings at once, 30 rounds, no write lost. The change writes nothing itself."
hunt-verdict: "pass: bughunt done at ebb050a7, 0 change open, 0 pre-existing"
review-verdict: "accept: all three definition-of-done items hold for all three selects; no defect found in the page or the shared read and write rule"
review-round: 1
review-verdict-gaps: "note: elsewhere: when an older pick of a row is refused after a newer pick was sent, its message stays under the row although the select shows the newer, saved value; core/web/ui/src/pages/settings/ui/SettingsPage.svelte write(), older than this ticket; filed as 739NXS"
review-check: |-
  Setup, once for all eight tickets, in a terminal inside a checkout of this branch:
  1. mkdir -p ~/jaira-try && docker run --rm -u $(id -u):$(id -g) -v "$PWD":"$PWD" -v ~/jaira-try:/out -v ~/.cache/jaira-go:/c -e HOME=/tmp -e GOCACHE=/c/build -e GOMODCACHE=/c/mod -e GOFLAGS=-buildvcs=false -w "$PWD" golang:1.27 go build -o /out/jaira ./cmd/jaira
  2. cd ~/jaira-try && export JAIRA_HOME=~/jaira-try/home && for r in one two; do git init -q --bare $r.git; git clone -q $r.git $r; (cd $r && ../jaira init </dev/null); done
  3. ./jaira web --port 4800   -> the browser opens a board with the repositories one and two. Nothing here touches your real boards.
  Then:
  4. Open Settings. Agents per ticket shows lanes.
  5. In a second terminal: chmod 500 ~/jaira-try/home   (jaira can no longer save settings)
  6. In the page set Agents per ticket to worker -> the select goes back to lanes and a red "permission denied" stands under the row.
  7. Set Notes language to another value -> the same: it goes back, with the message under its own row.
  8. chmod 700 ~/jaira-try/home   and pick worker again -> it stays on worker and the message is gone. Reload -> still worker.
---

# Web Settings page: a refused choice stays selected although it was not saved

## Definition of Done

- [x] after a refused save the select shows the saved value and the error stays under the row, for all three selects; browser test
  proof: e2e 'a refused agents per ticket / chat model / notes language goes back to the saved value' (fail before the fix)
- [x] npm test and npm run e2e green; dist rebuilt from source; release note line in core/release/notes/<ID>.md
  proof: npm test 471/471; e2e 85/85 Chromium and Firefox; core/web/ui/dist rebuilt; core/release/notes/AD3K6D.md
- [x] the select also ends on what the file holds when two picks of one row overlap (an older refusal does not take away the newer pick) and when the save landed but its answer was lost; browser test
  proof: e2e 'an older refusal does not take away a newer pick' (fails when the pick is dropped unconditionally) and 'a pick whose answer is lost shows what was saved'

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Do this after FXDNZS (same file). core/web/ui/src/pages/settings/ui/SettingsPage.svelte: add let picks = $state<Record<string, string>>({}) with the comment 'what a select was set to while its save is out; without it Svelte sees no change after a refusal and leaves the refused value on screen'. Set picks = {} in the repo effect beside ticks = {}.
- [x] core/web/ui/src/pages/settings/ui/SettingsPage.svelte: add async function pick(row: 'dispatch' | 'chat_model' | 'language', e: Event): const v = pickValue(e); picks[row] = v; await write(row, { [row]: v } as SettingsPatch); if (picks[row] === v) delete picks[row]. write() never throws and has set s before it returns, so a landed save does not flicker.
- [x] core/web/ui/src/pages/settings/ui/SettingsPage.svelte: the three selects use value={picks.dispatch ?? s.dispatch}, value={picks.chat_model ?? s.chat_model}, value={picks.language ?? s.language} and onchange={(e) => pick('<row>', e)}. The chat model row's key changes from 'model' to 'chat_model', so errors.model becomes errors.chat_model in both places. Leave the Theme select alone: it saves in the browser and cannot be refused.
- [x] core/web/ui/e2e/move.e2e.ts, beside the other settings tests: for each of #set-dispatch, #set-model, #set-lang a test 'a refused <row> goes back to the saved value': reload, remember inputValue, route PATCH **/settings to 409 {error: 'refused'} and continue the rest, select an option with another value (read the option values, never a fixed index), wait for the alert inside that .row, then until inputValue is the old one, and the alert is still there after 500 ms (the read after the save).
- [x] same file: test 'an older refusal does not take away a newer pick' on #set-lang: use a page.route of its own that holds only the first PATCH (holdBack would hold both), pick a second value whose PATCH goes through, then answer the first with 409; the select shows the second value and so does GET settings. Test 'a pick whose answer is lost shows what was saved': route PATCH with r.fetch() then r.abort(), wait for the alert, then until the select shows the picked value. Put the settings back with patchElsewhere at the end of each test.
- [x] Release note core/release/notes/AD3K6D.md, one line: a choice on the web Settings page that is refused goes back to the saved value; read the message under the row and pick again.
- [x] npm test; npm run build (dist); npm run e2e in Chromium and Firefox; commit fix(AD3K6D).

## Progress
- **2026-12-22 10:14 · Kinan** — Planned. Cause: value={s.dispatch} is the same string before and after a refusal, so Svelte does not write the select again. Fix: keep the pick in state (picks) while its save is out and drop it after, as the page already does for typed days and ticks. Then the value changes twice and Svelte sets it back.
Ruled out: setting el.value by hand after the refusal. It fights with a second pick still being saved.
Compared by value, not counted: every order of answers ends on the server's value.
Checked for the same fault elsewhere: Theme cannot be refused; the ticket panel's select (features/edit-ticket/ui/SavedText.svelte) shows a draft, not the server value directly; the default-board boxes keep an unsaved tick on purpose (CF12T1).
- **2026-12-22 10:44 · Kinan** — The overlap and lost-answer tests pass without the fix, because the browser keeps the picked value by itself; they guard the fix. The overlap test holds both PATCHes (plan held one) so it fails when the pick is dropped unconditionally. An internal/cli run under load 26 failed once; alone it passed.
- **2026-12-22 10:58 · Kinan** — critique at 60f1f1e1, whole diff read, no finding. Let stand: picks are compared by value, so the same value picked twice is dropped at the first answer; the select still ends on the saved value. Older than this ticket: write() does not clear a row's error when a newer save of that row lands after an older refusal, so the refusal stays beside Saved.
- **2026-12-22 13:00 · Kinan** — hunt report: 0 findings | read whole: SettingsPage.svelte, shown.ts | not checked: test files, e2e, spec doc and release notes not read; no browser run, UI timing findings are by reading
- **2026-12-22 13:01 · Kinan** — bughunt: done at 65265fbc - 0 findings, first hunt; concurrency, error paths, input, permissions checked; files: core/web/ui/src/pages/settings/ui/SettingsPage.svelte
- **2026-12-22 13:21 · Kinan** — bughunt: done at 14c52ae4 - 0 findings, follow-up hunt: no change of this ticket's own since 65265fbc, nothing read; files: core/web/ui/src/pages/settings/ui/SettingsPage.svelte
- **2026-12-22 13:52 · Kinan** — bughunt: done at ebb050a7 - 0 findings, follow-up hunt: no change of this ticket's own since 14c52ae4, nothing read; files: core/web/ui/src/pages/settings/ui/SettingsPage.svelte
- **2026-12-22 13:59 · Kinan** — review: done at ebb050a7
- **2026-12-22 14:18 · Kinan** — report: a refused select goes back to the saved value; head ebb050a7 on umbrella a61456ca | signoff, context 271k of 1000k, cache warm 60 min after the last answer | nothing for a person; old refusal beside Saved filed as 739NXS
- **2026-12-22 14:25 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all tickets that are in signoff"); moved to done with --force on that word
