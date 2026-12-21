---
id: 01MA7ACSBQY1NWC65C1FJJMYP0
title: "Web release notes, update pill and browser notifications"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: "The browser shows release notes and a newer-release notice, and can notify when work needs a person."
context: |-
  TUI source: internal/tui/releasenotes.go (one version per page, newest first, popped after an upgrade) and updatecheck.go (version pill in the header). Notifications (decision D13): browser Notification API from the open tab/PWA only, off by default, enabled in Settings; they fire when a ticket enters a lane that needs a person (human, signoff) or gets a question. No push server, no keys.

  Part of the web-board epic: one Kanzo-style web board with drag and drop and every TUI feature, replacing the epic-only `jaira web`. Full design, decisions D1-D13 and API list: docs/superpowers/specs/2026-12-19-web-board-design.md (written by ticket HQD6AT; until it is merged read that ticket's context). Kanzo is AGPL-3.0, jaira is MIT: re-create the look from ~/projects/kanzo/docs/img screenshots, copy no Kanzo code or CSS. Add core/release/notes/<this ticket handle>.md for every change a user can notice.
definition-of-done: "A Release notes view shows one version per page, newest first, with '- !' lines highlighted, and opens by itself once after an upgrade"
tags:
  - web
blocked-by:
  - 01MA7AAWTXH4X07XHQEB4ZWKCM
related: []
commits:
  - 7b5b6f5b9471920efb51f96264feefe1ea97576c
  - c5df67d6770079936b4468a20c9a4044313c38d3
  - d8d632791add8c12f0d98fb2796077ba82bfd6dc
  - 5e8a0adb415f82ac73dc17f959cb47090ecc5e26
created-at: 2026-12-19T14:13:19Z
updated-at: 2026-12-21T17:12:22Z
updated-by: Kinan
claimed-by: DZQ75T-2612333
claimed-at: 2026-12-21T16:50:56Z
question: ""
outcome-what: "Web release notes view, update pill and browser notifications; round 2: watchRelease resets per repo and drops stale answers"
outcome-why: "The board needs release notes and a newer-release notice in the browser, and notifications when work needs a person"
outcome-resolves: "All six definition-of-done items"
review-summary: "Full review of 40e36c0b..5e8a0adb. core/release gains Pending (notes since the last version read, falling back to the board stamp) and MarkNotesSeen now skips dev builds; the TUI's own notesBase/markSeen move there, so TUI and web read and write the same notes-seen file per working tree. core/web adds GET /api/repos/{repo}/release (current, latest from selfupdate.PollCache only when newer and not dev, unread count, all notes newest first with the '- !' marker turned into important=true) and POST .../release/seen. The Svelte page adds a Release notes view (one version per page, arrows/keys to page, unread versions tagged new, important lines highlighted), opens it once per page load when the first answer has unread notes, and marks it read from an effect once the answer is in; watchRelease resets per repo and drops answers of a repo left behind. The header gets a '^ <version>' update pill and a bell toggle (off by default, asks permission once, persisted in localStorage). features/notify diffs each board answer against the last snapshot per repo+board and raises one browser Notification per ticket that entered a human-kind lane or got a new question, click opens the ticket; the first look and the moment notifications are turned on announce nothing. Release note file added, dist rebuilt."
round: 3
back-from: critique
back-by: lane
back-count: 2
review-gaps: |-
  note: limit: the notes open by themselves at most once per page load - switching to a second repo whose working tree also has unread notes does not open them (the sidebar entry does, and marks them read)
  note: limit: notifications fire only while a jaira tab is open; there is no service worker or push
  note: elsewhere: core/selfupdate/cache.go:155 SpawnRefresh calls cmd.Start without Wait; jaira web (internal/cli/web.go:171) is now a long-running caller, so each hourly refresh leaves a zombie child until the server exits - the TUI had the same before this change; new ticket
  note: elsewhere: core/release/release.go:261 writeCurrent uses os.WriteFile, not write-then-rename; a TUI reading notes-seen while the web server writes it can read "" and show the notes once more - harmless, there before
test-verdict: "pass: go build/vet + go test -count=1 ./... -race RC=0; npm test 77/77; DoD 1-6 verified in tree (NotesPage effect, UpdatePill+BellButton in App.svelte, arrivals tests, core/release Pending shared with TUI, dist and JJMYP0.md note present); real binary via jaira web: GET release returns notes+unread, POST seen writes notes-seen and clears unread, unknown repo 404, missing JSON 415, foreign Origin 403, GET seen 404, unwritable state dir answers ok:true with no crash or partial file (best effort by design), 20 parallel seen all land. Not run in a real browser (Notification permission flow, pill, auto-open): left for the person"
hunt-verdict: "pass: bughunt done at 5e8a0adb, 0 change, 0 pre-existing"
review-verdict: "accept: all six DoD items hold in the code; go test ./... green, npm test 77/77, dist rebuilt from source is byte-identical; no defect found in the touched modules"
review-round: 3
review-verdict-gaps: |-
  note: limit: the notes open by themselves at most once per page load - switching to a second repo whose working tree also has unread notes does not open them (the sidebar entry does, and marks them read)
  note: limit: notifications fire only while a jaira tab is open; there is no service worker or push
  note: elsewhere: core/selfupdate/cache.go:155 SpawnRefresh calls cmd.Start without Wait; jaira web (internal/cli/web.go:171) is now a long-running caller, so each hourly refresh leaves a zombie child until the server exits - the TUI had the same before this change; new ticket
  note: elsewhere: core/release/release.go:261 writeCurrent uses os.WriteFile, not write-then-rename; a TUI reading notes-seen while the web server writes it can read "" and show the notes once more - harmless, there before
review-check: "1. From the repo root: go build -ldflags \"-X main.version=0.9.9\" -o /tmp/jaira ./cmd/jaira (a plain dev build never shows notes or the pill)  2. In a scratch repo with a board run /tmp/jaira list once; ls -t ~/.jaira/state/ | head -1 is its state dir; in that dir run: echo 0.4.0 > version && rm -f notes-seen  3. Run /tmp/jaira web in that repo and open the printed URL: the Release notes view opens by itself, heading \"What is new since 0.4.0 · N unread\", newest version first with a \"new\" tag, lines marked ! highlighted  4. Press left/right arrow: one version per page, the n/N counter changes  5. Reload the page: the notes do NOT open again  6. Run /tmp/jaira (TUI) in the same repo: no release notes popup  7. Click the bell in the header: the browser asks permission once; allow, the bell turns highlighted  8. In a terminal: jaira move <id> --to human --question \"test?\" - within seconds one notification \"<HANDLE>: <title>\" with body \"Question: test?\"; click it, that ticket opens  9. Click the bell again (off), repeat step 8 with another ticket: no notification  10. Update pill: rebuild with -X main.version=0.1.0 and run web again: once the update check has run (up to an hour, ~/.jaira cache), the header shows \"^ <latest>\"; clicking it opens the notes"
---

# Web release notes, update pill and browser notifications

## Definition of Done

- [x] A Release notes view shows one version per page, newest first, with '- !' lines highlighted, and opens by itself once after an upgrade
  proof: NotesPage.svelte $effect marks once per repo after fetch
- [x] A header pill shows a newer release when one exists, linking to the notes
  proof: features/release-notes/ui/UpdatePill.svelte in App.svelte header snippet; core/web/release.go Latest via selfupdate.PollCache; TestReleaseNotesUnreadOnceThenSeen
- [x] With notifications enabled in settings and permission granted, a ticket arriving in a human/signoff lane or with a new question raises one notification naming handle and title; clicking opens the ticket; off by default
  proof: features/notify/model/arrivals.ts + arrivals.test.ts; notify.svelte.ts (off by default, permission granted, onclick opens ticket)
- [x] go test ./... -race green; dist committed; release note line added
  proof: go test ./... -race green (docker); npm test 77 pass; dist rebuilt; core/release/notes/JJMYP0.md
- [x] The browser-notifications on/off toggle is a bell in the header next to the update pill, not a Settings page (decision Kinan 2026-12-21)
  proof: features/notify/ui/BellButton.svelte rendered in Header extra snippet beside UpdatePill (App.svelte)
- [x] Release notes open by themselves once after an upgrade, decided by core/release NotesSeen/MarkNotesSeen shared with the TUI: seen in either, not shown again in the other (decision Kinan 2026-12-21)
  proof: core/release Pending/MarkSeen shared by internal/tui/releasenotes.go and core/web/release.go; TestReleaseNotesUnreadOnceThenSeen

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-21 16:17 · Kinan** — parent session: orca term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50
- **2026-12-21 16:17 · Kinan** — open decisions before plan (dispatcher):
Q1 where does the notifications on/off toggle live? Settings view (095710) is still backlog.
  1. (Recommended) a small Settings section/page created now in the shell, holding only this toggle; 095710 later grows it into the full settings view
  2. a bell toggle in the header next to the update pill; 095710 may move it later
  3. wait for 095710 and park JJMYP0 until Settings exists
Q2 which "seen" record decides that release notes open by themselves once after an upgrade?
  1. (Recommended) the same server-side record the TUI uses (core/release NotesSeen/MarkNotesSeen in the board state dir): read once in TUI or web, not shown again in the other
  2. a separate per-browser record (localStorage): web and TUI each pop the notes once
- **2026-12-21 16:17 · Kinan** — base: feat/jjmyp0 reset onto origin/feat/web-board-ui-write-move-api-pwa (40e36c0b), same base as 2T196J/MF8HD1 — teamlead decision; brief had said master
- **2026-12-21 16:18 · Kinan** — decision (Kinan 2026-12-21, via teamlead): Q1 notifications toggle = bell toggle in the header next to the update pill (095710 builds Settings in parallel; no second Settings page). Q2 release notes 'seen' = the server-side record the TUI uses (core/release NotesSeen/MarkNotesSeen): seen once in TUI or web, not shown again in the other.
- **2026-12-21 16:27 · Kinan** — Design: no plan step ran. Seen/unread logic moved from internal/tui into core/release (NotesBase, MarkSeen, Pending) so TUI and web share one decision. Web: per-repo GET /api/repos/{repo}/release + POST .../release/seen (Handle.StateDir = the repo's working-tree state dir, so the TUI run in that tree shares notes-seen). Unread notes mark seen when the Notes view mounts (not on close), so a reload never re-pops; page keeps its own sticky unread count for the visit. Pill uses selfupdate.PollCache via Hub.Latest (never on dev builds). Notifications: pure arrivals() diff in features/notify, baseline kept even while off so enabling does not announce old work; first look at a board/repo never notifies. Dead end: no per-browser seen record (decision Q2). Not checked in a real browser (no Notification permission flow run by hand); ask a person to look.
- **2026-12-21 16:32 · Kinan** — critique: core/web/ui/src/features/release-notes/ui/NotesPage.svelte:12 marks seen in onMount only when release.info is already loaded with unread>0; a reload on #notes mounts before the fetch answers, so the notes never get marked and pop again in web and TUI — replace onMount with an $effect on (repo, release.info?.unread) that calls markSeen once per repo
core/release/release.go:199 MarkNotesSeen now has one caller, MarkSeen — fold the dev-build guard into MarkNotesSeen (keep one exported writer of notes-seen) instead of two exported functions for the same file
internal/tui/releasenotes_test.go:158 TestNotesBase now tests core/release.NotesBase from the tui package — move the table into core/release (release_test.go) and unexport NotesBase, whose only caller is Pending
Left standing: Hub.Latest func field matches Hub.Open; App.svelte/Header changes are additive (route.ts and keys.ts untouched, notes view already existed); GET /release writing notes-seen when nothing is pending mirrors the TUI open path
- **2026-12-21 16:39 · Kinan** — Critique round 1 fixed: NotesPage mark-seen now an $effect (reload on #notes); MarkSeen folded into MarkNotesSeen (dev guard inside); NotesBase unexported, test moved to core/release. Checked: concurrency (marked guard, single writer file), error paths (write failure swallowed, notes show again), unusual input (dev/empty Current), permissions (state dir only). go test ./... -race green, npm test green, dist rebuilt.
- **2026-12-21 16:40 · Kinan** — critique round 2: release.svelte.ts watchRelease must reset release.info/unread/error when it starts for a repo — today the sticky Math.max unread and the stale info of the previous repo carry over, and NotesPage's mark-seen effect can mark repo B read off repo A's unread count. Round 1 findings confirmed fixed.
- **2026-12-21 16:43 · Kinan** — Critique round 2 fixed: watchRelease resets release.info/unread/error and sets a module-level current repo; loadRelease drops answers (and errors) for any other repo, so a slow response of repo A cannot land on B. Checked: concurrency (in-flight stale response), error paths (stale error dropped), unusual input (switch back to the same repo re-resets), permissions (none touched). No UI unit test: release.svelte.ts uses $state, which node --experimental-strip-types cannot run.
- **2026-12-21 16:47 · Kinan** — critique round 3: round 2 finding resolved (d8d63279) — watchRelease resets info/unread/error and sets current repo; loadRelease drops answers and errors of a repo left behind, so NotesPage cannot mark repo B off repo A. Round 1 fixes stand (note 16:39). Repair adds no defect against the DoD. Left standing as in rounds 1-2: Hub.Latest/StateDir fields, PollCache reuse, readSetting/writeSetting, additive App.svelte/Header. review-summary=none.
- **2026-12-21 16:50 · Kinan** — optimize: three small cleanups in the web feature code, no behaviour change; npm test, vite build, go test core/web core/release internal/tui green. tsc --noEmit shows only TS2307 for .svelte imports (no svelte-check installed), pre-existing.
- **2026-12-21 16:57 · Kinan** — hunt report: 0 findings (0 change), nothing written to the board besides this report and the closing line | read whole: core/release/release.go, core/web/release.go, internal/tui/releasenotes.go, the release-notes and notify features (release.svelte.ts, NotesPage, UpdatePill, arrivals.ts, notify.svelte.ts, BellButton), entities/release; read as the diff plus surrounding functions: core/web/hub.go (repo lookup, routes, guard in web.go), internal/cli/web.go, internal/cli/web_board.go, internal/tui/model.go, App.svelte, Header.svelte; checked against the live store (live.ts), route go(), webLane kinds and selfupdate.PollCache; go test ./... -race exit 0 | not checked: the frontend tests (no node run), browser Notification behaviour in a real browser, and core/web/ui/dist bundles (generated output, not read)
- **2026-12-21 16:57 · Kinan** — bughunt: done at 5e8a0adb - 0 findings (0 change, 0 pre-existing) in 10 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/JJMYP0.md core/release/release.go core/release/release_test.go core/web/hub.go core/web/hub_test.go core/web/release.go core/web/ui/dist/assets/index-Baf-JC1u.js core/web/ui/dist/assets/index-Bo8yCzM8.js core/web/ui/dist/assets/index-CVB89NsN.js core/web/ui/dist/assets/index-CWJYo_DP.js core/web/ui/dist/assets/index-D4nLxUgn.css core/web/ui/dist/assets/index-DDJpvVdc.js core/web/ui/dist/assets/index-MmL8oB2k.css core/web/ui/dist/index.html core/web/ui/src/app/App.svelte core/web/ui/src/entities/release/api/release.ts core/web/ui/src/entities/release/index.ts core/web/ui/src/entities/release/model/types.ts core/web/ui/src/features/notify/index.ts core/web/ui/src/features/notify/model/arrivals.test.ts core/web/ui/src/features/notify/model/arrivals.ts core/web/ui/src/features/notify/model/notify.svelte.ts core/web/ui/src/features/notify/ui/BellButton.svelte core/web/ui/src/features/release-notes/index.ts core/web/ui/src/features/release-notes/model/release.svelte.ts core/web/ui/src/features/release-notes/ui/NotesPage.svelte core/web/ui/src/features/release-notes/ui/UpdatePill.svelte core/web/ui/src/shared/ui/Icon.svelte core/web/ui/src/widgets/header/ui/Header.svelte internal/cli/web.go internal/cli/web_board.go internal/tui/model.go internal/tui/releasenotes.go internal/tui/releasenotes_test.go
- **2026-12-21 16:59 · Kinan** — testing: note: edge: POST /release/seen answers ok:true even when the notes-seen write failed (documented best effort, notes show once more); a garbage notes-seen value counts as an older base (unread=all, since=garbage) — same logic the TUI had before, moved unchanged
- **2026-12-21 17:04 · Kinan** — review: done at 5e8a0adb
- **2026-12-21 17:07 · Kinan** — moved to done with --force by the teamlead on Kinan's instruction 2026-12-21 ('accept ... JJMYP0 yourself'); DoD 6/6, review accept, hunt at head 5e8a0adb; 2 limit notes accepted as drawn; not tried in a real browser by a person
