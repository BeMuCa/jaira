---
id: 01MAFQT9P10TNH2G8M5SJPXRD7
title: "Ship third-party licence notices and correct the Kanzo rule in the web board spec"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: "Every jaira download carries the licence texts of the libraries inside it, and the repository says truthfully how the web board relates to Kanzo."
context: |-
  jaira ships other people's libraries without their licence texts, which MIT, BSD and Apache-2.0 require in binary downloads.
  Releases: the archives hold only README.md and LICENSE* (files: in .goreleaser.yaml). The Go libraries in the binary (bubbletea, cobra, fsnotify, go-yaml, ulid and their indirect dependencies) are named nowhere. Versions already released have this gap too.
  Web board: core/web/ui/dist bundles svelte, marked (MIT) and dompurify (MPL-2.0 OR Apache-2.0). The Vite build strips even DOMPurify's @license comment.
  Spec: docs/superpowers/specs/2026-12-19-web-board-design.md says not to open Kanzo's src while writing the page. Earlier session logs show that agents did read it, so the board is not a clean-room build and the spec must not suggest it is. The closest parts were rewritten in JMDM7T.
  README: the web board's layout is modelled on Kanzo (https://github.com/emanuele-em/kanzo, AGPL-3.0; jaira is MIT) and nothing says so. The credit is courtesy, not a duty.
  What triggered it: a licence check of feat/web-board against Kanzo on 2026-12-22, asked for by Kinan. It found no shared icons, SVG paths or UI texts, and no code match beyond prescribed file formats and common idioms.
  Where to work: the web board and its spec are on feat/web-board, not on master, so branch from there.
  Not checked yet: the licence of every indirect Go dependency.
definition-of-done: "THIRD_PARTY_NOTICES in the repository root holds the copyright line and licence text of every Go module linked into the binary on any released platform, and of svelte, marked and dompurify"
tags:
  - release
  - web
  - docs
blocked-by: []
related: []
follows: 01MAFNAXWPT0W1Q194SSJMDM7T
commits:
  - a752f308beb88a26fdb5100a02a929138aec8fbc
  - b4a9853650baf1377aee26f190eb5646df854727
  - 6236a944cac3c0be8645bd34a95066bc2d4fa10b
  - 9c4f505a0640276ba74dff50869853b5c48bbbed
created-at: 2026-12-22T20:41:48Z
updated-at: 2026-12-22T21:09:40Z
updated-by: Kinan
claimed-by: DZQ75T-490521
claimed-at: 2026-12-22T20:45:34Z
outcome-what: "Added THIRD_PARTY_NOTICES and its generator scripts/third-party-notices.mjs, packed it into every release archive, checked it in CI; switched off Vite's modulepreload polyfill and rebuilt dist; corrected the Kanzo rule in the web board spec; README has a Licence section, without naming Kanzo"
outcome-why: "Release downloads carried 28 libraries without the licence texts MIT, BSD and Apache-2.0 require, plus Vite's polyfill, which Vite's own list does not report; the spec suggested a clean-room build that did not happen"
outcome-resolves: "The list is read from the real builds, and code injected outside a package folder stops the generator, so nothing ships unlisted; all six snapshot archives carry the file; --check fails with any entry removed; the spec says what the definition of done asks; the README credit was dropped by Kinan's decision"
executed-by: opus
review-summary: "Every release archive now carries THIRD_PARTY_NOTICES with the licence texts of the Go library, 23 Go modules and the 4 npm packages in the web page (svelte, clsx, marked, dompurify). A script, scripts/third-party-notices.mjs, builds the file from what the six release platforms link and what Vite bundles, and stops when a text or a copyright line is missing or a build tool injects code of its own. CI runs it with --check on pull requests. Vite's preload polyfill is switched off, so its code no longer ships, and the page was rebuilt. The web board spec now says Kanzo's source was read and that this is no clean-room build. The README explains the notices and does not name Kanzo, by Kinan's recorded decision."
review-gaps: |-
  note: limit: scripts/install.sh and scripts/install.ps1 install only the binary, so the notices are in the downloaded archive but not beside the installed jaira; a ticket note says this is on purpose
  note: limit: DoD 6 (README credits Kanzo) is not met and is marked dropped, by Kinan's decision of 2026-12-22 noted on the ticket
  note: limit: the check runs on pull requests only, like the check of the built page; a push to master and the release build do not repeat it
test-verdict: "pass: round 1 at a752f308: Go suite in three shards green except TestWebScanSeesTheClock, which is pre-existing, fails the same on feat/web-board inside a Claude session and passes with env -i; race detector not repeated, because no .go file differs from 19d0f048, where it was green today. Round 2 at b4a98536: npm test 496 pass, e2e 153 pass in Chromium and in Firefox, go test ./core/web ok, --check rc 0 and rc 1 with the polyfill on. Round 3 at 6236a944 changes only README prose: README tests ok. Failure paths: no go rc 1, no mode rc 2, missing licence rc 1 with the old file untouched; two parallel --write runs give the committed file. The CI step has not run on GitHub yet"
hunt-verdict: "pass: stop-after-fix, no hunt in round 3 (README prose only); bughunt done at b4a98536 with 0 findings, its one finding from round 1 is fixed"
round: 3
back-from: testing
back-by: lane
back-count: 2
stop-after-fix: "true"
review-verdict: "accept: the notices match what all six platforms link and what the page bundles, the check fails on a removed entry, no blocker found"
review-round: 3
review-check: |-
  1. cd /home/rukawa/orca/workspaces/jaira/jpxrd7 (needs go on the PATH, and npm ci run once in core/web/ui)
  2. node scripts/third-party-notices.mjs --check; echo $? - the last line is 0
  3. Open THIRD_PARTY_NOTICES, delete the line "marked 18.0.14", save, and run step 2 again - it prints "missing or outdated: marked 18.0.14" and the last line is 1
  4. git checkout THIRD_PARTY_NOTICES - the file is whole again
  5. goreleaser release --snapshot --clean, then tar tzf dist/*linux_amd64.tar.gz - the list shows THIRD_PARTY_NOTICES beside LICENSE; the Windows zip shows it too (unzip -l)
  6. Open docs/superpowers/specs/2026-12-19-web-board-design.md at "Kanzo licence rule" - the last paragraph says it is not a clean-room build and that the closest parts were rewritten in JMDM7T
  7. Open README.md at the end - "Licence" links LICENSE and THIRD_PARTY_NOTICES and does not name Kanzo
review-verdict-gaps: |-
  note: limit: scripts/install.sh and scripts/install.ps1 install only the binary, so the notices are in the downloaded archive but not beside the installed jaira; a ticket note says this is on purpose
  note: limit: DoD 6 (README credits Kanzo) is not met and is marked dropped, by Kinan's decision of 2026-12-22 noted on the ticket
  note: limit: the check runs on pull requests only, like the check of the built page; a push to master and the release build do not repeat it
---

# Ship third-party licence notices, correct the Kanzo rule in the web board spec, credit Kanzo in the README

## Definition of Done

- [x] THIRD_PARTY_NOTICES in the repository root holds the copyright line and licence text of every Go module linked into the binary on any released platform, and of svelte, marked and dompurify
  proof: THIRD_PARTY_NOTICES: 28 entries, 23 Go modules over six platforms plus the Go library, and clsx, dompurify, marked, svelte; written by scripts/third-party-notices.mjs
- [x] Every release archive contains THIRD_PARTY_NOTICES: it is listed under files: in .goreleaser.yaml and a snapshot build shows it in the tar.gz and the zip
  proof: .goreleaser.yaml archives.files; goreleaser v2.13.1 snapshot on 2026-12-22: all four tar.gz and both zips list THIRD_PARTY_NOTICES
- [x] CI fails when a shipped Go module or a library bundled into core/web/ui/dist is missing from THIRD_PARTY_NOTICES, shown by a run with one entry removed
  proof: .github/workflows/ci.yaml job web-dist runs --check; run locally without cobra, without mousetrap (Windows only) and without dompurify: each exits 1 and names the entry
- [x] The licence of every shipped dependency is checked, and any that does not fit an MIT release is reported on this ticket
  proof: all 28 entries classified by licence text: MIT, BSD-3-Clause or Apache-2.0 (dompurify: MPL-2.0 OR Apache-2.0); none conflicts with an MIT release
- [x] The web board design spec says that Kanzo's source was read for behaviour, that this is not a clean-room build, and that the closest parts were rewritten in JMDM7T
  proof: docs/superpowers/specs/2026-12-19-web-board-design.md, end of 'Kanzo licence rule'
- [-] README.md credits Kanzo, with a link, as the inspiration for the web board's layout
  proof: README.md, 'Licence and credits'
- [x] The notices cover the Go standard library and runtime too, and every licence file between a used package and its module root; a dependency without a licence text or a copyright line stops the generator instead of being skipped
  proof: scripts/third-party-notices.mjs entry() throws without a licence text or copyright line; goEntries() adds GOROOT and walks from package to module root

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-22 20:52 · Kinan** — The page's library list comes from Vite's build.license, not from package.json: that is how clsx, which svelte pulls in, was found. Apache-2.0 texts name no holder, so the script takes the copyright line from the source headers (cobra, ulid, dompurify).
- **2026-12-22 20:53 · Kinan** — Pre-existing, not from this ticket: TestWebScanSeesTheClock (internal/cli/web_card_test.go:247) fails when go test runs inside a Claude Code session and passes with a clean environment (env -i); it fails the same on feat/web-board. README.md 'What this deliberately is not' still lists a web UI as not built, although jaira web exists.
- **2026-12-22 20:53 · Kinan** — scripts/install.sh unpacks only the binary from the archive, so the notices are in the download but not installed beside jaira. Embedding them in the binary was left out: the licences ask for the text with the distributed copy, and the archive is that.
- **2026-12-22 20:55 · Kinan** — bughunt: change: blocker: scripts/third-party-notices.mjs:67-68 - class: library code the bundler injects as a virtual module is in the page but not in the list, because Vite's build.license reports only modules that come from a package folder; example: Vite's own modulepreload polyfill ("\0vite/modulepreload-polyfill.js", 1205 bytes rendered, MIT) is in core/web/ui/dist/assets/index-Dxl5R_ls.js, yet THIRD_PARTY_NOTICES has no Vite entry and --check exits 0, so every release archive ships Vite code without its licence text. It is the only such module today. Either add an entry for vite from its LICENSE.md, or set build.modulePreload.polyfill to false and rebuild dist; a check that fails on any other rendered virtual module covers the class. ran: a vite build of the page listing every rendered module of the chunk (svelte, marked, dompurify, clsx and this one); grep -ci vite THIRD_PARTY_NOTICES (0); node scripts/third-party-notices.mjs --check (exit 0)
- **2026-12-22 20:55 · Kinan** — hunt report: 1 finding, 1 of them change (blocker), as a note on JPXRD7 | read whole: scripts/third-party-notices.mjs, .github/workflows/ci.yaml, .goreleaser.yaml, core/release/notes/JPXRD7.md; THIRD_PARTY_NOTICES by its entry list and selected entries, its text compared by --check; README.md and the web board spec only as this change's diff | not checked: the script under Node 22 and Go 1.26 as CI has them (ran with Node 26.13.1 and Go 1.27.5), a real goreleaser archive, and the spec's statements about what was read in Kanzo and how the trees compare
- **2026-12-22 20:55 · Kinan** — bughunt: done at a752f308 - 1 finding (1 change, 0 pre-existing) in 7 modules, first hunt; concurrency, error paths, input, permissions checked; files: .github/workflows/ci.yaml .goreleaser.yaml README.md THIRD_PARTY_NOTICES core/release/notes/JPXRD7.md docs/superpowers/specs/2026-12-19-web-board-design.md scripts/third-party-notices.mjs
- **2026-12-22 20:59 · Kinan** — Round 2: Vite's build.license skips code a build tool injects, because it has a virtual id and no package folder. The modulepreload polyfill was the only such code. It is switched off instead of listed: the page is one chunk with nothing to preload, and Vite's LICENSE.md is mostly texts of tools that do not ship. The generator now stops on any rendered virtual module; with the polyfill on again it exits 1.
- **2026-12-22 21:01 · Kinan** — hunt report: 0 findings | read as a diff since a752f308: scripts/third-party-notices.mjs; no change since then: ci.yaml, .goreleaser.yaml, README.md, THIRD_PARTY_NOTICES, the release note, the design spec; new and read whole: core/web/ui/vite.config.ts, core/web/ui/dist/index.html; the bundle core/web/ui/dist/assets/index-Cvw6YtCX.js was checked by rebuilding it (byte-identical), not read line by line. Ran in a copy: --check exits 0; the guard refused the Vite polyfill, the Rolldown runtime (CommonJS and namespace imports) and the oxc helpers (older targets), and passed the real page | not checked: the CI job itself, which runs Node 22 (hunted with Node 26.13.1 and Go 1.27.5), and the page in a browser
- **2026-12-22 21:01 · Kinan** — bughunt: done at b4a98536 - 0 findings (0 change, 0 pre-existing) in 4 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: .github/workflows/ci.yaml .goreleaser.yaml README.md THIRD_PARTY_NOTICES core/release/notes/JPXRD7.md core/web/ui/dist/assets/index-Cvw6YtCX.js core/web/ui/dist/index.html core/web/ui/vite.config.ts docs/superpowers/specs/2026-12-19-web-board-design.md scripts/third-party-notices.mjs
- **2026-12-22 21:04 · Kinan** — decision (Kinan, 2026-12-22): the README does not name Kanzo; the credit was courtesy, not a duty. DoD 6 is superseded. The licence texts and the web board spec stay as they are. stop-after-fix is set because this round changes only README prose.
- **2026-12-22 21:08 · Kinan** — review: done at 6236a944
- **2026-12-22 21:09 · Kinan** — accepted by Kinan on 2026-12-22 in the session ('merge all to the umbrella and clean all leftovers', the answer to whether the ticket is accepted and should be merged and pushed); the agent carried out the move with --force on that instruction
