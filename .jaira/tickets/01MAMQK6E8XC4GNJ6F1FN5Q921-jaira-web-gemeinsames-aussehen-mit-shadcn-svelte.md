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
updated-at: 2026-12-24T20:21:04Z
updated-by: Sascha
claimed-by: NVV6MG-2257484
claimed-at: 2026-12-24T19:46:50Z
outcome-what: "jaira web runs on shadcn-svelte: one frame with a bar on the left (computer) or at the bottom (phone), all colours in styles.css, every page on the shared components"
outcome-why: The page was hand-written CSS made for the phone; at the computer it was a narrow column with a few links
outcome-resolves: "DoD 1-8: components from shared/ui, tokens in one file, Frame with count and project switch, all flows driven in a browser at 390 and 1440 px, dist the same from two folders. Checked: late answers and overlapping loads unchanged, projects that fail or are not counted, long names, no write path changed. Open for a person: 9 and 10"
review-summary: none
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: "removed: the label component of shadcn-svelte (nothing used it), its header, description, trigger and close parts, the page's own hashchange listener (App has it). left: the unused button and badge variants, which are the library's own file; the hand-made card head in WaitingCard, a whole-card toggle that no component offers"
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
