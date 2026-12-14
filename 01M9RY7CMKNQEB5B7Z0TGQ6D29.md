---
id: 01M9RY7CMKNQEB5B7Z0TGQ6D29
title: "Mention check also covers author names, PR title and branch name"
status: backlog
ready: false
creator: Berk
goal: "scripts/check-mentions.sh and .github/workflows/mentions.yaml refuse a pull request whose commit author/committer NAME, PR title, PR body or head branch name matches MENTION_DENYLIST"
context: |-
  What is wrong: the mention check (ticket T22Z2C) only checks added lines, file names, author/committer EMAIL and commit messages.
  Not checked: author/committer name (%an/%cn), the PR title and body, the head branch name.
  Why it matters: GitHub writes the head branch name into the merge commit message ('Merge pull request #N from user/branch') and the PR title into a squash commit, so a mention there lands on master although the PR passed.
  Found by the bug hunt in T22Z2C's testing lane on 14.12.2026; left out there to keep that ticket's scope.
  Hint: pass title/body/head ref into the workflow step through env vars (never inline into run:, the workflow runs on pull_request_target), and check them with the script's matches() without printing the text.
definition-of-done: check-mentions.sh flags a matching author or committer name in the range
tags:
  - ci
blocked-by: []
related: []
follows: 01M5H9HS15YA6ZTGREC4T22Z2C
commits: []
created-at: 2026-12-14T00:11:17Z
updated-at: 2026-12-14T00:11:17Z
---

# Mention check also covers author names, PR title and branch name

## Definition of Done

- [ ] check-mentions.sh flags a matching author or committer name in the range
- [ ] mentions.yaml flags a matching PR title, body or head branch name, printing only which field
- [ ] a scratch-repo probe shows each case caught and a clean PR passing

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

