---
id: 01MA7ACSBQY1NWC65C1FJJMYP0
title: "Web release notes, update pill and browser notifications"
status: in-progress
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
commits: []
created-at: 2026-12-19T14:13:19Z
updated-at: 2026-12-21T16:39:06Z
updated-by: Kinan
claimed-by: DZQ75T-629903
claimed-at: 2026-12-21T16:19:06Z
question: ""
outcome-what: "Web release notes view (one version per page, newest first, '- !' highlighted, opens once after an upgrade), header update pill, header bell for browser notifications (off by default; human/signoff arrival or new question; click opens ticket). New GET /api/repos/{repo}/release and POST .../release/seen; seen/unread logic moved from internal/tui into core/release (NotesBase, MarkSeen, Pending) so TUI and web share NotesSeen/MarkNotesSeen."
outcome-why: "The browser board had no way to show release notes, a newer-release notice or an alert when work waits for a person; the TUI had the first two. The person decided: bell in the header, server-side shared seen record."
outcome-resolves: "DoD 1-6 of JJMYP0. Four categories checked: concurrency (notes-seen is a one-line file write, same as TUI; arrivals baseline is a single-tab module variable), error paths (fetch failure shows an error / silent, markSeen best effort, Notification constructor wrapped in try), unusual input (no notes, dev build gives no latest, no StateDir records nothing, denied/unsupported permission disables the bell), permissions (POST goes through the existing loopback/origin/JSON guard). Not tried by hand in a real browser: a person should click the bell, grant permission, and see a ticket move into human."
review-summary: |-
  core/web/ui/src/features/release-notes/ui/NotesPage.svelte:12 marks seen in onMount only when release.info is already loaded with unread>0; a reload on #notes mounts before the fetch answers, so the notes never get marked and pop again in web and TUI — replace onMount with an $effect on (repo, release.info?.unread) that calls markSeen once per repo
  core/release/release.go:199 MarkNotesSeen now has one caller, MarkSeen — fold the dev-build guard into MarkNotesSeen (keep one exported writer of notes-seen) instead of two exported functions for the same file
  internal/tui/releasenotes_test.go:158 TestNotesBase now tests core/release.NotesBase from the tui package — move the table into core/release (release_test.go) and unexport NotesBase, whose only caller is Pending
  Left standing: Hub.Latest func field matches Hub.Open; App.svelte/Header changes are additive (route.ts and keys.ts untouched, notes view already existed); GET /release writing notes-seen when nothing is pending mirrors the TUI open path
round: 2
back-from: critique
back-by: lane
back-count: 1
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
