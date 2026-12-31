---
id: 01MB521C92Y9SZYMSP9YDP9EZW
title: "release-notes workflow: go test needs -timeout 40m"
status: done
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
commits:
  - dad2909a33d7cd544f557cd85a041d299f1f48ce
short-path: bugfix
short-path-why: one CI flag
created-at: 2026-12-31T03:24:29Z
updated-at: 2026-12-31T03:28:02Z
updated-by: Sascha
claimed-by: NVV6MG-2861492
claimed-at: 2026-12-31T03:24:40Z
red-test: "TestReleaseWorkflowsRaiseTheTestTimeout: failed with 'release-notes.yaml: go test without -timeout: run: go test ./...'"
outcome-what: "release-notes.yaml 'Test the cut tree' runs go test -timeout 40m ./...; test over the release workflows"
outcome-why: "internal/cli exceeds go test's 10m default, so no release could be cut"
outcome-resolves: "DoD 1: line 54; DoD 2: only release-notes.yaml runs go test on the release path, pinned by the test. Concurrency, input, permissions: nothing to check, one flag"
test-verdict: "pass: go vet ./scripts, go test ./scripts ./internal/wintrap and the shipped-file test green; red test fails without the flag in a detached copy (rc=1); release-notes.yaml parses, is the only release workflow running go test. Change writes nothing; whole suite runs in CI"
review-summary: "The release-notes button's step 'Test the cut tree' now runs go test -timeout 40m ./... (same limit ci.yaml uses) instead of the 10 minute per-package default. New scripts/release_timeout_test.go fails if a release workflow gets a go test line without -timeout. No release-tag, release or goreleaser step runs tests. Critique, optimize and bug hunt did not run (short path)."
review-gaps: "note: limit: the guard test reads only the three release workflow files line by line; go test reached through a script or a new workflow file is not seen"
review-verdict: "accept: both criteria hold in the diff; scripts, internal/wintrap and the shipped-version test are green; the workflow itself has not run in Actions"
review-round: 1
review-verdict-gaps: "note: limit: the guard test reads only the three release workflow files line by line; go test reached through a script or a new workflow file is not seen"
review-check: "1. cd \"$HOME/projects/.worktrees/jaira-dp9ezw\" && go test ./scripts -run TestReleaseWorkflowsRaiseTheTestTimeout -v - it prints PASS  2. grep -n 'go test' .github/workflows/release*.yaml - one run line, in release-notes.yaml, with -timeout 40m  3. The timeout itself only shows at the next release: run release-notes from the Actions tab - the step 'Test the cut tree' does not fail after 10 minutes"
given-back: 0 before round 1
accepted-while-away: "2026-12-31T03:27:58Z"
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
- **2026-12-31 03:27 · Sascha** — review: done at dad2909a3
- **2026-12-31 03:27 · Sascha** — accepted by the teamlead, the person was away
