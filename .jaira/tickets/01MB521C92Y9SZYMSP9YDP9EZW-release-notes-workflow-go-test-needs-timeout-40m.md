---
id: 01MB521C92Y9SZYMSP9YDP9EZW
title: "release-notes workflow: go test needs -timeout 40m"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "The release button's test step no longer fails on go test's 10 minute per-package limit"
context: |-
  The release-notes workflow failed at step 'Test the cut tree': internal/cli ran longer than go test's default 10m per package.
  .github/workflows/release-notes.yaml runs plain 'go test ./...'; .github/workflows/ci.yaml already passes -timeout 40m for the same reason.
  Until fixed no release can be cut.
definition-of-done: "release-notes.yaml step 'Test the cut tree' runs go test -timeout 40m ./..."
tags:
  - ci
  - release
blocked-by: []
related: []
commits: []
short-path: bugfix
short-path-why: one CI flag
created-at: 2026-12-31T03:24:29Z
updated-at: 2026-12-31T03:25:45Z
updated-by: Sascha
claimed-by: NVV6MG-2861492
claimed-at: 2026-12-31T03:24:40Z
red-test: "TestReleaseWorkflowsRaiseTheTestTimeout: failed with 'release-notes.yaml: go test without -timeout: run: go test ./...'"
---

# release-notes workflow: go test needs -timeout 40m

## Definition of Done

- [x] release-notes.yaml step 'Test the cut tree' runs go test -timeout 40m ./...
  proof: .github/workflows/release-notes.yaml:54
- [x] No other workflow on the release path runs go test without a timeout
  proof: scripts/release_timeout_test.go TestReleaseWorkflowsRaiseTheTestTimeout; release.yaml and release-tag.yaml run no go test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

