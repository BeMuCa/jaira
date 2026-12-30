---
id: 01MAYSJNDJHMS5HAG2HNEKYD10
title: "jaira web: ein Bild in einer Notiz ruft keinen fremden Server auf"
status: in-progress
ready: true
creator: alex
assignee: Sascha
goal: "Wer eine Notiz oeffnet, meldet sich dadurch bei niemandem."
context: |-
  core/web/ui/src/shared/lib/markdown.ts laesst Bilder mit fremder Adresse durch: DOMPurify entfernt Skripte, aber kein <img src=https://...>. Beim Oeffnen einer Notiz fragt der Browser dann diesen Server.
  Gefunden beim Vergleich mit PR 392 (kinan9011, 2026-12-28), auf master im Code nachgelesen, nicht nachgestellt; der PR filtert es dort in derselben Datei.
definition-of-done: Ein Bild mit fremder Adresse erscheint als Link und wird nicht geladen; Test
tags:
  - web
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T17:01:12Z
updated-at: 2026-12-30T01:17:15Z
updated-by: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-2511108
claimed-at: 2026-12-30T00:40:11Z
executed-by: sonnet-5-6 medium
outcome-what: "A note's picture with any address but data:image/ is rendered as a link; an image inside a link stays text"
outcome-why: Opening a note made the browser ask a foreign server
outcome-resolves: "All foreign markdown goes through renderMarkdown, which now loads no remote picture"
review-summary: none
review-gaps: none
test-verdict: "pass: npm build+check+test 209/209, go test core/web core/release green, shipped-history ok; headless browser against jaira web on a scratch board: a note with two foreign pictures made 0 requests, both are links, data: picture stays; the change writes nothing; whole suite runs in the batch PR"
hunt-verdict: "fail: empty link for a picture without description inside a link; character references escaped twice in a picture's link"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# jaira web: ein Bild in einer Notiz ruft keinen fremden Server auf

## Definition of Done

- [x] Ein Bild mit fremder Adresse erscheint als Link und wird nicht geladen; Test
  proof: core/web/ui/src/shared/lib/md.ts:31; md.test.ts 'a picture with a foreign address is a link, not a picture'
- [x] Gilt fuer alles, was die Seite an fremdem Text zeigt; dist neu gebaut; core/release/notes/<ID>.md
  proof: renderMarkdown is the only {@html} path (NoteItem.svelte, EpicList.svelte); dist rebuilt; core/release/notes/EKYD10.md; npm test 209/209, npm run check clean

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 17:32 · Sascha** — Alex 2026-12-28: was sich aus PR 392 direkt uebernehmen laesst, jetzt uebernehmen. Weg: 'git cherry-pick -n -x <sha>' in dieser Reihenfolge (Ref refs/scratch/pr392 liegt lokal), .jaira/, core/web/ui/dist und die Notizen des PRs weglassen, Konflikte auf master aufloesen, dann mit dem urspruenglichen Autor committen (git commit --author), im Betreff die ID dieses Tickets, im Text 'cherry picked from <sha>, PR 392'. Erst lesen, dann uebernehmen: was nicht zu master passt, bleibt weg, mit Grund in einer Notiz. Commits: 23beed8b7 und davor 9f14cf66c 2c8641fde nur fuer markdown.ts; der Rest dieser Commits ist das neue Aussehen und bleibt weg.
- **2026-12-28 17:34 · Sascha** — Teamlead 2026-12-28: doch KEIN Cherry-pick. Die genannten Commits gehoeren zur neuen Oberflaeche des PRs, deren Herkunft mit dem Autor noch geklaert wird. Den Bildfilter hier selbst bauen, den Code des PRs dafuer nicht ansehen.
- **2026-12-30 00:39 · Sascha** — Teamlead 2026-12-30 (Alex away, usage limit short): Subagents on sonnet, mechanical ones on haiku. Correct blockers only, edges become notes. Only touched tests, through 'heavy'; the whole suite runs once in the batch PR. Push your branch to origin, open no PR.
- **2026-12-30 00:40 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 00:41 · Sascha** — decision (worker 2026-12-30): only data:image/ stays an image; every other address (http, //host, \\host, relative) becomes a link. No URL parsing, so no bypass by spelling; jaira web serves no pictures for notes anyway. PR 392 code not looked at.
- **2026-12-30 00:51 · Sascha** — waiting: web build and tests in the queue (bn07rpj5p) since 00:51
- **2026-12-30 00:54 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 00:54 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 00:54 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 00:58 · Sascha** — waiting: bug hunter (subagent) since 00:58
- **2026-12-30 01:06 · Sascha** — bughunt: change: blocker: core/web/ui/src/shared/lib/md.ts:10-16 (imagesAsText) and :29 - class: an image with an empty description renders as nothing visible once it is turned into text or a link inside a link; the outer link becomes an empty <a></a> that cannot be seen or clicked (foreign and data: pictures alike); example: badge "[![](https://img.shields.io/b.svg)](https://ci.example.com)" -> <p><a href="https://ci.example.com"></a></p>; also "[![](data:image/png;base64,AA==)](https://ci.example.com)", where a carried picture vanishes although the release note says data: pictures are shown (imagesAsText turns data: images into text too, so "[![d](data:...)](url)" shows only "d"). The test at md.test.ts "a picture inside a link" covers only non-empty alt. ran: node --experimental-strip-types probe calling md.parse on both inputs
- **2026-12-30 01:06 · Sascha** — bughunt: change: blocker: core/web/ui/src/shared/lib/md.ts:30 (image renderer) - class: marked token href/text still hold markdown character references, and escapeHTML escapes their "&" again, so the link goes to another address and its text shows the reference (ordinary [..](..) links are not affected, the default renderer leaves "&" alone); example: "![c](https://x.com/a?x=1&amp;y=2)" -> href="https://x.com/a?x=1&amp;amp;y=2", a click asks for parameter "amp;y"; "![a &amp; b](https://x.com/a.png)" shows "a &amp; b". Narrow input (needs &amp; or another reference written in the note). ran: node --experimental-strip-types probe calling md.parse
- **2026-12-30 01:06 · Sascha** — hunt report: 2 findings, both change and blockers, as bughunt notes on EKYD10 | read whole: md.ts, markdown.ts, md.test.ts, release note, dist/index.html, plus the marked 18 renderer they sit on; committed bundle checked by rebuild (vite build identical to dist), not read line by line; npm test 209/209 | not checked: rendering in a real browser (DOMPurify pass and click behaviour read from code only); nothing of the ticket was read
- **2026-12-30 01:06 · Sascha** — bughunt: done at f57dbb5af - first hunt, 2 findings (2 change, 2 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/EKYD10.md core/web/ui/dist/assets/index-CFd7gPLR.js core/web/ui/dist/index.html core/web/ui/src/shared/lib/markdown.ts core/web/ui/src/shared/lib/md.test.ts core/web/ui/src/shared/lib/md.ts
- **2026-12-30 01:07 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 01:17 · Sascha** — waiting: web build and tests of the fix in the queue (b7epevt7f) since 01:17
