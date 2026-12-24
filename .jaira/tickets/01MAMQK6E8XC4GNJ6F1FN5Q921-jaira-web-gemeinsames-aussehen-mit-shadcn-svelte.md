---
id: 01MAMQK6E8XC4GNJ6F1FN5Q921
title: "jaira web: gemeinsames Aussehen mit shadcn-svelte, am Rechner und am Handy"
status: testing
ready: true
creator: Sascha
assignee: Sascha
goal: Alle Seiten von jaira web sehen aus einem Guss aus und lassen sich am Rechner und am Handy gleich gut bedienen.
context: |-
  Alex am 2026-12-24: die Web-Seite soll auch am Rechner benutzbar sein, mit www.shadcn-svelte.com, das ist Pflicht. Abschluss von 0.7.0.
  Heute: handgeschriebenes CSS in 23 Svelte-Dateien (core/web/ui), /waiting ist nur fuer das Handy gebaut, am Rechner eine schmale Spalte, Navigation sind ein paar Links.
  Schon da: Svelte 5, Vite 8; shadcn-svelte 1.8 braucht dazu Tailwind 4 und bits-ui, die Bausteine liegen danach als eigener Code im Repo.
  Zu beachten: core/web/ui/dist ist eingecheckt und wird von der CI neu gebaut und verglichen, der Build muss also ueberall gleich ausfallen.
  Erster von drei: danach Abnahme und Overview, danach Execute am Rechner.
definition-of-done: "shadcn-svelte ist eingerichtet (Tailwind 4, components.json); Knopf, Karte, Marke, Reiter, Dialog, Eingabefeld und Auswahl kommen daraus, keine zweite selbstgebaute Fassung daneben (decision Alex 2026-12-24)"
tags:
  - web
blocked-by: []
related: []
follows: 01MAMHS19TA0PY979EXJRQ4TKC
commits: []
created-at: 2026-12-24T19:14:08Z
updated-at: 2026-12-24T20:44:16Z
updated-by: Sascha
claimed-by: NVV6MG-2257484
claimed-at: 2026-12-24T19:46:50Z
outcome-what: "jaira web runs on shadcn-svelte: one frame with a bar on the left (computer) or at the bottom (phone), all colours in styles.css, every page on the shared components"
outcome-why: The page was hand-written CSS made for the phone; at the computer it was a narrow column with a few links
outcome-resolves: "DoD 1-8: components from shared/ui, tokens in one file, Frame with count and project switch, all flows driven in a browser at 390 and 1440 px, dist the same from two folders. Checked: late answers and overlapping loads unchanged, projects that fail or are not counted, long names, no write path changed. Open for a person: 9 and 10"
review-summary: none
round: 3
back-from: testing
back-by: lane
back-count: 1
review-gaps: "none in the fix; from the first pass: removed the label component of shadcn-svelte (nothing used it), its header, description, trigger and close parts, the page's own hashchange listener. left: the unused button and badge variants, which are the library's own file; the hand-made card head in WaitingCard, a whole-card toggle that no component offers"
test-verdict: "pass: go test core/web and core/release, go vet, 125 npm tests green; browser: two pages writing at once both land, server gone is said, a drop without a server says Failed to fetch; items 9 and 10 left for the person"
hunt-verdict: "fail: a tap on the marked Epics entry reloads the page and drops typed text (data loss); two edges ride along: count and its wholeness from two reads, a long confirm dialog cannot scroll"
---

# jaira web: gemeinsames Aussehen mit shadcn-svelte, am Rechner und am Handy

## Definition of Done

- [x] shadcn-svelte ist eingerichtet (Tailwind 4, components.json); Knopf, Karte, Marke, Reiter, Dialog, Eingabefeld und Auswahl kommen daraus, keine zweite selbstgebaute Fassung daneben (decision Alex 2026-12-24)
  proof: core/web/ui/components.json; components in core/web/ui/src/shared/ui; no <select>, <textarea>, <dialog> outside it, native <input> only as checkbox
- [x] Farben und Abstaende stehen an einer Stelle; hell und dunkel folgen dem System; Lane-Farben bleiben
  proof: core/web/ui/src/app/styles.css (:root and prefers-color-scheme); no <style> block left in any .svelte; hues unchanged in entities/lane/model/colour.svelte.ts
- [x] Navigation: am Rechner eine Leiste links, am Handy unten; darin Waiting, Overview, Epics und der Projektwechsel; Zahl der wartenden Tickets sichtbar
  proof: core/web/ui/src/widgets/frame/ui/Frame.svelte; countOf in widgets/frame/model/pages.test.ts
- [x] Alle vorhandenen Seiten laufen im neuen Rahmen, nichts geht verloren: Epics samt Ziehen und Filtern, Waiting, Overview, Review-Seite, Sperren und Face ID; bestehende Tests gruen
  proof: npm test 125 pass; browser run: drag in and out, closed epic, create, edit, filter, unlock, Explain, Execute, Lock at 390 and 1440 px
- [x] Nichts wird zur Laufzeit aus dem Netz geladen (Schriften, Symbole); npm ci && npm run build ergibt zweimal dasselbe dist; Groesse vorher und nachher als Notiz
  proof: npm ci && npm run build in this worktree and in another folder with a space in its path: diff -r empty; browser run saw no request to another address
- [x] Tastatur und Fokus gehen auf jeder Seite; Screenshots aller Seiten bei 390 px und 1440 px, hell und dunkel, gehen an den Teamlead vor der Review
  proof: browser run: every Tab stop shows a ring and none lies under the bar; dialog holds and returns the focus; ~/.claude/acceptance/jaira/feat-n5q921/*.png
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/N5Q921.md
- [x] edges of the frame: no project, one that cannot be opened, waiting not counted, a very long project name or title, 0 waiting and more than 99: nothing overflows at 390 px and nothing is claimed that is not known
  proof: widgets/frame/model/pages.test.ts 'the count claims nothing that is not known'; browser run over none, many, unknown, zero, broken at 390 and 1440 px
- [ ] seen by a person: on the iPhone the bar at the bottom clears the home indicator, and Unlock with Face ID, Execute and Lock on /waiting work
- [ ] seen by a person: at the computer a ticket is dragged into an epic and back out in the everyday browser

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] set up Tailwind 4 and shadcn-svelte: components.json, pinned versions, Tailwind reads src only (never dist, or a build feeds on its own output)
- [x] tokens of the mock in app/styles.css, the only place with colours; lane colours keep their hues
- [x] take button, card, badge, tabs, dialog, input, textarea, label, native-select, popover from shadcn-svelte into shared/ui
- [x] frame: sidebar from 768 px, bottom bar below, project switch, count of waiting tickets; the page owns the hash no longer, App does
- [x] move Epics (list, forms, filter, ticket dialog, drag) onto the components
- [x] move Waiting, Overview, lock and questions onto the components, layout of the columns unchanged (M95NQG)
- [x] check: npm test, dist twice the same and from another folder, no outside address in dist, size, keyboard walk and screenshots with a headless browser against seeded data
- [ ] release note, merge feat/rq4tkc before the review, screenshots to the teamlead

## Progress
- **2026-12-24 19:46 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 19:47 · Sascha** — teamlead 2026-12-24: started from feat/rq4tkc d93d01c5a before RQ4TKC is accepted; its worker may add small commits (tests, sign of 'Unclear'), merge feat/rq4tkc before the review. The mock of the look is in ~/.claude/acceptance/jaira/mock-m95nqg/ (sent to Alex, not confirmed yet): take frame, navigation and colours from it, leave the two-column Waiting and the tables of the Overview to M95NQG. No whole suites, small runs through 'heavy --small' with -p 2.
- **2026-12-24 19:49 · Sascha** — plan: no open decision for Alex. Settled: (1) no Auto/Light/Dark switch, though the mock has one - the DoD says light and dark follow the system. (2) Selects are shadcn's native-select: the phone's own picker and keyboard come free. (3) Unlock/Lock stay inside the page, not in the sidebar as in the mock: moving them means lifting the passkey state out of WaitingPage, which M95NQG rebuilds anyway. (4) The sidebar does not shrink to icons between 768 and 1023 px. (5) shadcn's sidebar block is not taken: it brings sheet, tooltip and cookie state for three links.
- **2026-12-24 19:50 · Sascha** — question to the parent: ticket sits in backlog, blocked by RQ4TKC, moves refused. 1. (Recommended) drop blocked_by, keep follows. 2. stay blocked, code on the branch, move lanes after RQ4TKC is done. Working on the code meanwhile.
- **2026-12-24 19:50 · Sascha** — decision (teamlead 2026-12-24): blocked-by RQ4TKC dropped, its code stands on feat/rq4tkc; 'follows' stays, feat/rq4tkc is merged before the review.
- **2026-12-24 20:18 · Sascha** — size of dist: before 252,686 B js + 23,835 B css (86 + 5 KB gzip), after 475,772 B js + 51,055 B css (146 + 9 KB gzip). The js is mostly bits-ui under tabs, dialog and popover, and tailwind-merge.
Found out: Tailwind without source() also reads the committed dist, so each build would depend on the last; styles.css limits it to src. The shadcn-svelte command line tool is not a dependency: it only brings five state variants, which stand in styles.css; new components come with 'npx shadcn-svelte@1.8.2 add <name> --no-deps'. Our heights (36 px, 44 px for a finger) are edited into shared/ui, so an 'add --overwrite' would lose them.
confirm() of the browser became the same Dialog. A select that Svelte binds stays blank when its picked option leaves the list: ChipSelect waits a tick.
Browser run is not in the repo: headless chromium against a seeded board, /api/phone and /api/asks answered by the script with a virtual Face ID.
- **2026-12-24 20:18 · Sascha** — critique: core/web/ui/index.html + src/app/styles.css: viewport-fit=cover without side insets puts the text under the notch of a phone held sideways; pad body with env(safe-area-inset-left/right)
core/web/ui/src/widgets/epic-list/ui/EpicList.svelte: the yes button stays pressable while the dialog fades out, a double click writes twice; write only while isAsking
core/web/ui/src/pages/waiting/ui/OverviewView.svelte: the same two class strings stand six times each; name them once
- **2026-12-24 20:31 · Sascha** — waiting: bug hunt (background agent of this session) and go test ./core/web ./core/release in the queue of heavy since 20:31
- **2026-12-24 20:36 · Sascha** — bughunt: change: core/web/ui/src/widgets/frame/model/pages.ts:21 (fed by app/App.svelte oncounted and pages/waiting/ui/WaitingPage.svelte load) - class: the badge mixes two reads: the number is the open page's (counted), but whether it is whole comes from the project list (project.problem); the page's own answer.problems never reaches it. Example 1: the list was too slow to count (waiting null, problem set), the page read everything and says 'Nothing waits for you', the badge says '?' / 'more may wait'; with 4 tickets it would say '4+'. Example 2: the page says 'List incomplete' with 0 cards, the list has no problem, the badge shows nothing, as if 0 were known. Edge, not a blocker: both reads run on the same minute, so example 2 lasts at most until the next one, and the page beside it says the truth. The test in pages.test.ts only has null without a problem, which hub.go never sends. ran: headless chromium on the committed dist with the API mocked, both examples seen
- **2026-12-24 20:36 · Sascha** — bughunt: change: core/web/ui/src/widgets/epic-list/ui/EpicList.svelte:146 (shared/ui/dialog/dialog-content.svelte sets no max height) - class: a confirm dialog taller than the screen cannot be scrolled, so both its buttons are out of reach by touch; the browser's confirm() it replaced had no such limit. The ticket dialog in ReviewPage sets max-h and overflow-y-auto, this one does not. Example: closing an epic with a long title: at 844x390 (phone held sideways) from about 350 characters the yes button starts to leave the screen, at 390x664 from about 650. Edge: only very long titles, Escape or a tap outside still cancels. ran: headless chromium on the committed dist, bounding box of 'Close it' past the viewport, unchanged after a wheel scroll
- **2026-12-24 20:36 · Sascha** — bughunt: change: core/web/ui/src/widgets/frame/model/pages.ts:12 with widgets/frame/ui/Frame.svelte:29 - class: the entry of the page one is already on is a full load where its address has no hash; example: on Epics, with an epic's Edit form (or New epic) open and text typed, a tap on Epics in the bar reloads the page and the text is gone without a question; a set filter goes too. Waiting and Overview only change the hash and keep what was typed. Before this change the Epics page had no link to itself but the current project in the switch. Edge: it takes a tap on the entry already marked. ran: headless chromium at 390x664, Description filled, Epics tapped: form gone
- **2026-12-24 20:39 · Sascha** — hunt report: 3 findings, all change, none a blocker, notes on N5Q921 | read whole: core/web/ui src (app, entities, features, pages, widgets, shared) and the config files, core/web/hub.go, waiting.go and key.go beside it; nothing read as a diff only; rebuilt with vite: the same as the committed dist | not checked: Unlock, Execute, Lock and the chats' questions were read, not run (no passkey in my run); no Safari, no Firefox; npm test not run (heavy queue); package-lock.json and the minified dist not read line by line. The hunter saw the ticket's story (jaira show, ahead of reading the skill), so these eyes were not wholly fresh
- **2026-12-24 20:39 · Sascha** — bughunt: done at f919b0c5d - 3 findings (3 change, 0 pre-existing) in 6 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/N5Q921.md core/web/ui/components.json core/web/ui/dist/assets/index-03qBoi0Q.css core/web/ui/dist/assets/index-4iI6H_-6.css core/web/ui/dist/assets/index-CTl2r_N7.js core/web/ui/dist/assets/index-CftcTgS6.js core/web/ui/dist/assets/index-DC9qurcH.css core/web/ui/dist/assets/index-a_ptwroK.js core/web/ui/dist/index.html core/web/ui/index.html core/web/ui/package-lock.json core/web/ui/package.json core/web/ui/src/app/App.svelte core/web/ui/src/app/styles.css core/web/ui/src/entities/epic/ui/EpicProgress.svelte core/web/ui/src/entities/lane/model/colour.svelte.ts core/web/ui/src/entities/lane/ui/LaneBadge.svelte core/web/ui/src/entities/project/ui/ProjectSwitch.svelte core/web/ui/src/entities/ticket/ui/NoteItem.svelte core/web/ui/src/entities/ticket/ui/TicketCard.svelte core/web/ui/src/features/assign-to-epic/ui/DropTarget.svelte core/web/ui/src/features/create-epic/ui/CreateEpicForm.svelte core/web/ui/src/features/edit-epic/ui/EditEpicForm.svelte core/web/ui/src/features/filter-tickets/ui/ChipSelect.svelte core/web/ui/src/features/filter-tickets/ui/FilterBar.svelte core/web/ui/src/pages/review/ui/ReviewPage.svelte core/web/ui/src/pages/waiting/ui/DecideForm.svelte core/web/ui/src/pages/waiting/ui/MessageCard.svelte core/web/ui/src/pages/waiting/ui/OverviewView.svelte core/web/ui/src/pages/waiting/ui/PhoneBar.svelte core/web/ui/src/pages/waiting/ui/QuestionCard.svelte core/web/ui/src/pages/waiting/ui/WaitingCard.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte core/web/ui/src/shared/lib/utils.ts core/web/ui/src/shared/ui/badge/badge.svelte core/web/ui/src/shared/ui/badge/index.ts core/web/ui/src/shared/ui/button/button.svelte core/web/ui/src/shared/ui/button/index.ts core/web/ui/src/shared/ui/card/card-content.svelte core/web/ui/src/shared/ui/card/card.svelte core/web/ui/src/shared/ui/card/index.ts core/web/ui/src/shared/ui/dialog/dialog-content.svelte core/web/ui/src/shared/ui/dialog/dialog-footer.svelte core/web/ui/src/shared/ui/dialog/dialog-overlay.svelte core/web/ui/src/shared/ui/dialog/dialog-portal.svelte core/web/ui/src/shared/ui/dialog/dialog-title.svelte core/web/ui/src/shared/ui/dialog/dialog.svelte core/web/ui/src/shared/ui/dialog/index.ts core/web/ui/src/shared/ui/input/index.ts core/web/ui/src/shared/ui/input/input.svelte core/web/ui/src/shared/ui/label/index.ts core/web/ui/src/shared/ui/label/label.svelte core/web/ui/src/shared/ui/native-select/index.ts core/web/ui/src/shared/ui/native-select/native-select-option.svelte core/web/ui/src/shared/ui/native-select/native-select.svelte core/web/ui/src/shared/ui/popover/index.ts core/web/ui/src/shared/ui/popover/popover-content.svelte core/web/ui/src/shared/ui/popover/popover-portal.svelte core/web/ui/src/shared/ui/popover/popover-trigger.svelte core/web/ui/src/shared/ui/popover/popover.svelte core/web/ui/src/shared/ui/tabs/index.ts core/web/ui/src/shared/ui/tabs/tabs-content.svelte core/web/ui/src/shared/ui/tabs/tabs-list.svelte core/web/ui/src/shared/ui/tabs/tabs-trigger.svelte core/web/ui/src/shared/ui/tabs/tabs.svelte core/web/ui/src/shared/ui/textarea/index.ts core/web/ui/src/shared/ui/textarea/textarea.svelte core/web/ui/src/widgets/epic-list/ui/EpicList.svelte core/web/ui/src/widgets/frame/index.ts core/web/ui/src/widgets/frame/model/pages.test.ts core/web/ui/src/widgets/frame/model/pages.ts core/web/ui/src/widgets/frame/ui/Frame.svelte core/web/ui/src/widgets/sync-status/ui/SyncStatus.svelte core/web/ui/src/widgets/ticket-details/ui/TicketDetails.svelte core/web/ui/src/widgets/unassigned-list/ui/UnassignedList.svelte core/web/ui/vite.config.ts
- **2026-12-24 20:43 · Sascha** — the 3 bughunt findings are closed at their cause: the marked entry of the bar loads nothing (Ctrl/Cmd/Shift still opens a tab); count and wholeness come from one read; the scroll limit moved from the ticket dialog into dialog-content.svelte, so every dialog has it. feat/rq4tkc merged at 80d6ff172.
