---
id: 01MAEXBAZ21RGKVAKE0Y6ZEWGE
title: "Web: draft.svelte.ts uses the type Draft without importing it"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: A type check of the web code reports no unknown name in draft.svelte.ts.
context: |-
  core/web/ui/src/features/create-ticket/model/draft.svelte.ts uses the type Draft but never imports it.
  tsc says TS2304. Nothing breaks when the page runs: types are stripped before that, and no check of this repository runs tsc.
  Found while working T6WC9A. Older than that branch: the same line is at 3f4b63a9.
  Likely fix: import type { Draft } from the file that defines it.
definition-of-done: tsc reports no TS2304 for core/web/ui/src/features/create-ticket/model/draft.svelte.ts; npm test green
tags:
  - web
blocked-by: []
related: []
follows: 01MAEAH58VPDAJEHSXT6T6WC9A
commits:
  - 5950043659d483b14161f93d329afd18d8616e9d
  - 1b018ff3b8ee606c59f942b1a0a90efff0a2157e
created-at: 2026-12-22T12:59:15Z
updated-at: 2026-12-22T16:35:24Z
updated-by: Kinan
claimed-by: DZQ75T-199544
claimed-at: 2026-12-22T14:42:15Z
outcome-what: draft.svelte.ts imports the type Draft from ./draft.
outcome-why: tsc reported TS2304 for the unknown name.
outcome-resolves: "tsc names draft.svelte.ts no more, npm test 478/478, dist unchanged. No release note: nothing a user can see. The vite.config.ts TS2307 (node:url, no @types/node) stays, as planned."
review-summary: "One import line: draft.svelte.ts now imports the type Draft from the file beside it that defines it. Types are removed when the page is built, so the page itself is unchanged."
review-gaps: "note: elsewhere: core/web/ui/vite.config.ts:1 - tsc still reports TS2307 for node:url because @types/node is not installed; there before this change and not the TS2304 of this ticket"
test-verdict: "pass: gates at adf71c7e green: go test -race -p 2 ./... 42 packages ok RC=0; e2e 136/136 Chromium and 136/136 Firefox; npm test 478/478; go vet, gofmt, windows cross vet+build clean; dist unchanged after npm run build; DoD 1: tsc names draft.svelte.ts no more (only the known vite.config.ts TS2307), type Draft imported; writes nothing at run time"
hunt-verdict: "pass: bughunt done at adf71c7e, 0 findings"
review-verdict: "accept: tsc at adf71c7e names draft.svelte.ts no more; no defect found"
review-round: 1
review-verdict-gaps: "note: elsewhere: core/web/ui/vite.config.ts:1 - tsc still reports TS2307 for node:url because @types/node is not installed; there before this change and not the TS2304 of this ticket"
review-check: "Nothing is needed in the app: the page is the same. To see it yourself, run npx tsc --noEmit -p . in core/web/ui; the only error left names vite.config.ts, not draft.svelte.ts."
---

# Web: draft.svelte.ts uses the type Draft without importing it

## Definition of Done

- [x] tsc reports no TS2304 for core/web/ui/src/features/create-ticket/model/draft.svelte.ts; npm test green
  proof: npx tsc --noEmit -p . names draft.svelte.ts no more (before: TS2304 at 15,17 and 18,19); npm test 478/478; draft.svelte.ts import from './draft'

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/web/ui/src/features/create-ticket/model/draft.svelte.ts, the import from './draft': add type Draft to the list (it is exported there, line 17). Nothing else.
- [x] Check in core/web/ui: 'npx tsc --noEmit -p .' names draft.svelte.ts no more (before: TS2304 at 15,17 and 18,19); npm test green; npm run build leaves dist unchanged (types are stripped). No release note: a user cannot see this. No new check in CI: not asked.

## Progress
- **2026-12-22 14:49 · Kinan** — Planned. Ran 'npx tsc --noEmit -p .' in core/web/ui on bd43c45c: three errors. Two are this ticket. The third is vite.config.ts(1,36) TS2307, node:url, because @types/node is not installed; it is not a TS2304 and stays, a new dependency for it was not asked.
tsc does not look into .svelte files and the tsconfig leaves *.test.ts out, so unknown names there would not show. That is why no test is added.
- **2026-12-22 15:46 · Kinan** — hunt report: no findings | read whole: web/config.go web.go http.ts refusals.svelte.ts shown.ts LaneEditor RoadmapPage SettingsPage draft.svelte.ts draft.ts edit/{checklist,set,tags,file}.go cli/{web_write,web_config,web_late}.go milestone/write.go | not read: test and e2e files, built ui/dist; nothing executed, all findings are by reading
- **2026-12-22 15:46 · Kinan** — bughunt: done at adf71c7e - 0 findings, first hunt; concurrency, error paths, input, permissions checked; files: core/web/ui/src/features/create-ticket/model/draft.svelte.ts
- **2026-12-22 16:04 · Kinan** — review: done at adf71c7e
- **2026-12-22 16:07 · Kinan** — bughunt: done at ece19097 - nothing of this ticket changed since adf71c7e; files: core/web/ui/src/features/create-ticket/model/draft.svelte.ts
- **2026-12-22 16:35 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all signoff tickets once the three branches are merged"); moved to done with --force on that word
