---
id: 01M5H9HS15YA6ZTGREC4T22Z2C
title: "CI und ein lokaler Hook lehnen Commits ab, die Arbeitgeber- oder Kundennamen tragen"
status: critique
ready: true
creator: BeMuCa
goal: "Kein Commit, keine Datei und keine Ticket-Notiz im Repo nennt Berks Arbeitgeber oder Kunden - weder im Inhalt noch in Author-/Committer-E-Mail - und die Pipeline weist einen PR ab, der es doch tut."
context: |-
  Am 2026-10-22 fiel auf: die globale git-E-Mail auf Berks Rechner lag auf einer Firmen-Domain, und 927 Commits auf master tragen sie. Dazu nennt core/role/builtin/jaira-role-pr/SKILL.md:84 einen Firmen-GitLab-Host, und fuenf Logbuch-/Archiv-Tickets haben Firmennamen in Notizen.
  Die E-Mail fuer dieses Repo ist seit dem 2026-10-22 die GitHub-noreply-Adresse (git config --local). Die offenen Branches wurden umgeschrieben; master wird am Sonntag 2026-10-26 umgeschrieben.
  Die Liste der verbotenen Strings darf selbst nicht im Repo liegen - sonst ist sie die Erwaehnung. Entschieden: ein GitHub-Repository-Secret haelt die Regex-Liste; die CI liest sie. Lokal liest ein pre-commit/pre-push-Hook dieselbe Liste aus einer Datei unter ~/.config/.
  Verworfen: DataFog oder ein anderer PII-Scanner - vier bekannte Strings sind ein Regex, kein ML-Problem.
definition-of-done: "Ein CI-Job in .github/workflows/ci.yaml prueft bei jedem PR den Diff gegen master und Author-/Committer-E-Mail jedes Commits gegen die Regex-Liste aus dem Secret MENTION_DENYLIST und schlaegt bei einem Treffer mit Zeile und Commit fehl; fehlt das Secret, schlaegt der Job mit einer klaren Meldung fehl statt still zu bestehen"
tags:
  - ci
blocked-by: []
related: []
commits: []
created-at: 2026-10-22T07:52:29Z
updated-at: 2026-12-14T00:07:21Z
assignee: BeMuCa
updated-by: Berk
claimed-by: fix-T22Z2C
claimed-at: 2026-12-14T00:05:05Z
outcome-what: "mentions check moved from ci.yaml into its own .github/workflows/mentions.yaml on pull_request_target (contents: read; base checkout, PR head fetched by sha as data, base's scripts/check-mentions.sh run against it; the never-run-PR-code rule is a comment at the top); fork wording updated in the script and docs/COMMANDS.md"
outcome-why: "fork PRs get no secrets under pull_request, so the old job saw an empty MENTION_DENYLIST and failed on every fork PR; Berk chose option B on 14.12."
outcome-resolves: "DoD 5: fork PRs are checked; ci.yaml no longer fails red on them"
review-summary: none
round: 3
review-gaps: "Removed: the $diff temp file and its trap entry - the diff now pipes into added_lines (only awk in the pipe, so no shell state is lost; pipefail keeps a failing git diff fatal), and scan_added lost its argument. Folded the two copies of the denylist normalizer (tr -d CR, drop blank lines) into one filter after if/elif/fi. Rewrapped the ci.yaml mentions comment (first line was 102 chars). Left: the base/head/usage/bad/footer idiom shared with scripts/check-ticket-commits.sh - two standalone CI scripts, a sourced helper for six lines would be a new abstraction; the mentions job's own checkout next to ticket-commits - a separate job is its own status check, merging them changes what CI reports; the --staged and range branches repeating the two git diff calls - unifying changes the printed 'file N of' label for --staged or needs a label parameter; the w_up/tr ident loop - unrolling duplicates the sed; four git calls per commit and sed per hit (critique let stand, PRs small, hits rare); the up-front invalid-regex check - matches() ignores grep's exit 2, so it is not redundant; sub(/\\t$/) in added_lines - live, git appends a tab to a +++ path with a space."
test-verdict: "pass: gofmt/vet/build clean, touched-package tests green, DoD 1-3 verified in tree, shell test 27/27, hooks exercised on scratch fixture; DoD4 race-suite half NOT verified (maintainer)"
question: "Fork-PRs (5 der letzten 8, sashasoft90) bekommen unter pull_request keine Secrets: der Job mentions sieht MENTION_DENYLIST leer und schlaegt bei JEDEM Fork-PR fehl (wie entschieden; blockiert nichts, master hat keine Required Checks). A) so lassen - Fork-PRs zeigen immer einen roten mentions-Check, geprueft wird dort nur lokal per Hook; kostet nichts, aber der Check sagt bei Forks nichts. B) eigener Workflow .github/workflows/mentions.yaml auf pull_request_target mit permissions: contents: read - checkt master aus, holt die PR-Commits nur als Daten (git fetch pull/N/head), fuehrt master's Skript aus; das Secret ist dann auch fuer Forks da, und Release-Notiz-PRs (paths-ignore in ci.yaml) werden mitgeprueft. Kostet: weicht von 'Job in ci.yaml' ab, eine Aenderung am Skript wirkt erst nach dem Merge, und 'nie PR-Code ausfuehren' muss in dem Workflow fuer immer gelten, sonst bekommt ein fremder PR Secrets. Empfehlung B. A oder B?"
back-from: human
back-by: person
back-count: 1
---

# CI und ein lokaler Hook lehnen Commits ab, die Arbeitgeber- oder Kundennamen tragen

## Definition of Done

- [x] Ein CI-Job in .github/workflows/ci.yaml prueft bei jedem PR den Diff gegen master und Author-/Committer-E-Mail jedes Commits gegen die Regex-Liste aus dem Secret MENTION_DENYLIST und schlaegt bei einem Treffer mit Zeile und Commit fehl; fehlt das Secret, schlaegt der Job mit einer klaren Meldung fehl statt still zu bestehen
  proof: .github/workflows/ci.yaml:33 job mentions; scripts/check-mentions.sh scan_names + scan_added + commit loop; scratchpad shell test 27/27, hooks exercised in a fixture by the testing lane
- [x] scripts/check-mentions.sh macht dieselbe Pruefung lokal, liest die Liste aus $XDG_CONFIG_HOME/jaira/mention-denylist (Fallback ~/.config/jaira/mention-denylist), und docs/COMMANDS.md sagt, wie man es als pre-commit- und pre-push-Hook einhaengt
  proof: scripts/check-mentions.sh:24-29 (MENTION_DENYLIST, else XDG file, fallback HOME/.config); docs/COMMANDS.md:288 section 'Keeping a name out of the repository' with the pre-commit/pre-push hooks
- [x] core/role/builtin/jaira-role-pr/SKILL.md:84 nennt keinen Firmen-Host mehr, sondern ein generisches Beispiel
  proof: core/role/builtin/jaira-role-pr/SKILL.md:84 now git.example.com
- [ ] go test ./... -race gruen; Release-Notiz unter core/release/notes/
- [x] Fork-PRs werden geprueft: eigener Workflow auf pull_request_target mit permissions contents: read, der PR-Commits nur als Daten liest und keinen PR-Code ausfuehrt; die Regel steht als Kommentar oben im Workflow
  proof: .github/workflows/mentions.yaml:1-39 (pull_request_target, permissions contents: read, rule comment at top; base checkout, git fetch of head sha, base's scripts/check-mentions.sh); mentions job removed from .github/workflows/ci.yaml; dry run in a scratch repo: fork-style head fetched by sha only, PR that replaces the checker with 'exit 0' still caught by the base copy (rc=1), clean list rc=0, empty secret rc=2. Real fork PR not run: pull_request_target reads the workflow from master, so it only runs after merge

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] new .github/workflows/mentions.yaml on pull_request_target, contents: read, checks out the base, fetches the PR head as data, runs the base's scripts/check-mentions.sh
- [x] remove the mentions job from ci.yaml so a fork PR is not red there
- [x] update the fork wording in scripts/check-mentions.sh and docs/COMMANDS.md; release note line
- [x] lint the workflow and dry-run the checker against a sample PR range

## Progress
- **2026-10-22 07:59 · BeMuCa** — Driver decisions before in-progress: (1) pre-process skipped, the Options checklist does not tick planning; the method is in this note. (2) SKILL.md:83 example host becomes git.example.com, not gitlab.example.com: rule 4 there is for a host that says neither github nor gitlab, so an example containing 'gitlab' would fall under rule 3. (3) The check prints only where a hit is (file:line, or short sha plus field), never the matched text or the pattern: on a public repo the CI log would otherwise repeat the mention. (4) Diff is base...head (merge base), so lines master changed after the branch point are not blamed on the PR; --no-renames so a renamed file's new path and content count as added. (5) pre-commit has no commit range yet, so the script takes --staged: index diff plus the author/committer ident git would use. (6) Found: 5 of the last 8 merged PRs come from a fork (sashasoft90); GitHub passes no secrets to pull_request runs from forks, so as decided the job fails on each of those PRs - question for Berk once it works.
- **2026-10-22 08:00 · BeMuCa** — Verified in GitHub docs (using-secrets-in-github-actions): 'With the exception of GITHUB_TOKEN, secrets are not passed to the runner' when the workflow is triggered from a forked repository. So under the pull_request trigger the mentions job sees an empty MENTION_DENYLIST on every fork PR and fails by design.
- **2026-10-22 08:03 · BeMuCa** — Built scripts/check-mentions.sh: diff is parsed with awk into two parallel temp files (path:content for matching, path:line for reporting) so grep -n line numbers map back to the new-file line, and the matched text is never printed. Each file also gets one path-only entry so a new file whose NAME matches is caught even when empty. Dead end: piping the diff into a shell function loses 'bad=1' (pipe subshell), so the diff goes to a temp file first. Invalid regex is checked once up front against empty input (grep exit 2), not per match. SKILL.md host was on line 84, not 83 as the brief said. shellcheck is not installed here. Shell test lives in the scratchpad (T22Z2C-check-mentions-test.sh), not in the repo: the repo has no harness for scripts.
- **2026-10-22 08:12 · BeMuCa** — critique: scripts/check-mentions.sh added_lines: file names come only from '+++' headers, and git writes none for an empty new file or a binary file - probe: empty acme-corp-empty.txt and binary acme-corp.bin both exit 0 (the 08:03 note says an empty one is caught). Take names from `git -c core.quotePath=false diff --name-only --no-renames --diff-filter=d <range>` (with --cached for --staged) and grep that list; drop the awk path-only entry. quotePath=false also fixes non-ASCII names: pattern 'acmé' misses the file acmé-corp.txt today because the header path is octal-quoted.
scripts/check-mentions.sh added_lines: `print p ":" substr($0, 2) > adds` matches the path again on every added line, so one matching file name prints one hit per line (probe: 3-line acme-corp.txt prints 4 hits), and a '^' anchor never reaches the content. Write only substr($0, 2) to $adds; the name list from the finding above checks each name once.
scripts/check-mentions.sh added_lines: /^\+\+\+ / also fires on an added line whose content starts with '++ ' - probe: real.txt with '++ b/fake' on line 2 and a hit on line 4 reports 'fake:3'. Treat '+++' as a header only between 'diff --git' and the first '@@' (h=1 on /^diff --git /, h=0 on /^@@ /, content rule !h && /^\+/). Also pass --no-prefix to both git diff calls and drop sub(/^b\//): with a user's diff.mnemonicPrefix=true, --staged reports 'i/staged.txt:1' today.
scripts/check-mentions.sh scan_added: for a file-name hit the printed location is the mention itself (probe prints 'acme-corp.txt: ...' and 'acme-corp.txt:1: ...'), against decision (3) of the 07:59 note. When the path itself matches, print its number in the name list instead ('file 3 of git diff --name-only <base>...<head>: its name matches') and use that number in place of the path for its content hits.
scripts/check-mentions.sh commit loop: `git log -1 --format=%B "$c" | matches` under pipefail - grep -q exits on the first match, git log dies of SIGPIPE (141), the pipeline returns 141, '&& hit' is skipped and '|| true' swallows it, so a hit passes silently. Probe: hit on line 1 of a ~150 KB message, rc=0 in 5 of 5 runs (flaky at 100 KB, caught up to 70 KB). Use a here-string, no pipe: `matches <<<"$(git log -1 --format=%B "$c")" && hit ...`; same for %ae, %ce and the git var line.
docs/COMMANDS.md: the new section sits between '## Agent plumbing' and '## Keys', inside the binary's reference, while its first line says it is not part of the binary. Move it to the end of the file, after '## Keys'.
.github/workflows/ci.yaml mentions comment: names what a pull request adds and who authored and committed it; the script also checks commit messages - add 'and its commit messages'.
Let stand: per-commit git calls (same loop shape as scripts/check-ticket-commits.sh, PRs are small); the two parallel temp files for path:line (grep stays the matcher); the rc check in scan_added (a grep I/O error must not pass); base...head and --no-renames (07:59 note item 4); --staged (item 5); hit prints only the location for emails and messages (item 3); fork PRs failing (item 6 and the 08:00 note: the driver's question for the maintainer). Probes ran against a scratch repo with MENTION_DENYLIST=acme-corp, not against this board.
- **2026-10-22 08:15 · BeMuCa** — round 2: names now come from git diff --name-only (catches empty/binary/non-ASCII files), matching names print as 'file N' since the name is the mention; commit fields via here-strings because pipefail + grep -q SIGPIPE hid hits on large messages. Self-check with pattern equal to the docs example (the sample word) hits docs/COMMANDS.md itself - inherent, use a non-matching pattern to check exit 0.
- **2026-10-22 08:24 · BeMuCa** — optimize: dropped the $diff temp file - the 08:03 dead end (pipe loses bad=1) only bites when hit() runs in the pipe; now only awk (added_lines, writes files) sits in the pipe and scan_added runs after it in the main shell, and pipefail still exits on a failing git diff (probe: bad base rc=128). The two denylist sources share one tr/grep normalizer (if/elif/fi | filter). Checked live, not dead: sub(/\\t$/) in added_lines - git appends a tab to a +++ path that contains a space (probed). Behaviour unchanged: 27/27 shell tests.
- **2026-10-22 08:28 · BeMuCa** — Pause at human (driver): code is 3 commits (bbdd6ee6, d7ace33a, 2825557b); critique round 2 none, optimize done, testing pass. Open: DoD 4 race half (maintainer's full suite before the PR) and the fork question. If B is chosen: the in-progress lane moves the mentions job out of ci.yaml into its own pull_request_target workflow; script stays as is. Not done here: the older logbook/archive tickets under .jaira/ that still carry real mentions (5 files, context of this ticket) - out of this DoD; master's rewrite on 2026-10-26 is where they go.
- **2026-12-14 00:01 · Berk** — Berk 14.12.2026 im Chat (accept all): Option B. Eigener Workflow mentions.yaml auf pull_request_target, permissions: contents: read, PR-Commits nur als Daten holen, nie PR-Code ausfuehren; diese Regel als Kommentar oben in den Workflow.
- **2026-12-14 00:06 · Berk** — in-progress (option B): mentions job moved out of ci.yaml into .github/workflows/mentions.yaml on pull_request_target. Why fetch the head by sha and not refs/pull/N/head: the sha is exactly what the event names, a moved ref would check something else; GitHub serves PR shas of the repo network by id (actions/checkout does the same). Why not persist-credentials: false: the token is contents: read only and no PR code runs, and an anonymous fetch would break if the repo ever goes private. SHAs go through env, not inline ${{ }} in run. Dead end: actionlint could not be installed here (go install refused by the session's permission classifier); YAML parsed with python yaml.safe_load instead. Unverifiable before merge: pull_request_target takes the workflow file from the base branch, so this branch's own PR does not run it - the first PR after the merge is the real test. No release note line added: workflow, script and docs section are jaira's source repo only, not the binary.
- **2026-12-14 00:07 · Berk** — critique round 3 (first pass over the option-B change, commit fed619a8c): let stand - env vars instead of inline ${{ }} in run (ci.yaml ticket-commits inlines shas; shas are safe either way, env is the pattern GitHub recommends for pull_request_target, not worth aligning ci.yaml in this ticket); no paths-ignore on mentions.yaml (the release PR's note files can carry a mention too, and the check is seconds); persist-credentials default (in-progress note: token is read-only, no PR code runs). Simpler shape considered: keep the job in ci.yaml with if: head.repo == repo - rejected, that leaves fork PRs unchecked, against Berk's option B.
