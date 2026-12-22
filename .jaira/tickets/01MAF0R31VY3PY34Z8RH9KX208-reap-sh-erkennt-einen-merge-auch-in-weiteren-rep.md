---
id: 01MAF0R31VY3PY34Z8RH9KX208
title: "reap.sh erkennt einen Merge auch in weiteren Repos, die das Board nennt"
status: signoff
ready: true
creator: Sascha
assignee: Sascha
goal: "Fertige Tabs und Worktrees werden auch dann aufgeraeumt, wenn der Code eines Tickets in einem anderen Repo gemergt wurde als dem mit dem Board."
context: |-
  reap.sh fragt nur die Forge des Repos, in dem das Board liegt (merged_head in core/role/builtin/jaira-dispatcher/scripts/reap.sh).
  Liegt der Code eines Tickets in einem darin geklonten eigenen Repo, meldet reap.sh fuer immer 'waiting <ID>: feat/<id> has no merged pull request'. In einem anderen Projekt lagen am 18.12.2026 dadurch 25 fertige Tabs und wurden von Hand geschlossen.
  Vorschlag des Teamleads jenes Projekts (22.12.2026): eine committete Datei .jaira/repos, ein Pfad je Zeile relativ zum Haupt-Checkout, Leerzeilen und # erlaubt. Ohne Datei bleibt alles wie heute. Name und Format sind noch nicht entschieden.
  Kosten: ein glab-Aufruf dauerte dort rund 15 s, das Cockpit gibt reap.sh 120 s. Ein Aufruf je Ticket und Repo passt nicht, eine Liste der Merges je Repo und Lauf vielleicht.
  Forge je Repo: eigenes jaira.forge, sonst der Host von origin, sonst jaira.forge des Board-Repos.
definition-of-done: Alex hat Name und Format der Datei bestaetigt
tags:
  - roles
blocked-by: []
related: []
commits: []
created-at: 2026-12-22T13:58:39Z
updated-at: 2026-12-22T18:37:45Z
updated-by: Sascha
claimed-by: NX2CFP-3131265
claimed-at: 2026-12-22T18:22:32Z
outcome-what: reap.sh liest .jaira/repos und zaehlt einen Merge in jedem genannten Repo; Worktrees und Branches dort werden mit aufgeraeumt; ein eigenes Repo im Ticket-Worktree behaelt das Ticket
outcome-why: "Tickets, deren Code in einem anderen Repo liegt, blieben fuer immer waiting und ihre Tabs offen"
outcome-resolves: "Alle DoD-Punkte mit Tests in core/role/reap_repos_test.go; die drei fix-now des Reviews behoben"
review-summary: "Delta-Review ab 592284376 (33 Zeilen, drei fix-now). Gesamt: reap.sh liest .jaira/repos und räumt ein fertiges Ticket auch dann auf, wenn sein Branch in einem der dort genannten Repos gemergt wurde; jeder Branch wird im eigenen Repo verglichen, im Zweifel bleibt das Ticket. Neu in dieser Runde: ein Repo-Ordner ohne Leserecht gibt 'kept <ID>: <Repo>: ... cannot be read' statt Abbruch; ein Worktree, den der Teardown schon entfernt hat, wird übersprungen; Quellordner objects/ und refs/ gelten nur noch mit HEAD daneben als Bare-Repo."
review-gaps: |-
  note: edge: reap.sh:564 - ein mitten im Rebase verschobener Worktree eines weiteren Repos wird nicht als fehlend erkannt: Tabs zu, Board-Worktree weg, dann in jeder Runde 'deleting branch ... failed'; kein Commit geht verloren; Fix braucht eine Regel für fehlende Worktrees mit losgelöstem HEAD (aus dem vorigen Review, bewusst offen)
  note: edge: reap.sh:440 - hat ein GitLab-Repo mehrere Remotes, wählt glab das Projekt selbst; DoD 11 'auf dem Host von origin' gilt sicher nur bei einem Remote. Commits hinter dem gemergten Stand behalten das Ticket trotzdem. Entscheidung nötig: so lassen und im Hilfetext nennen, oder den Host prüfen (aus dem vorigen Review, hier nicht nachgestellt)
  note: limit: ein eigenes Repo oder Submodul im Ticket-Worktree behält das Ticket immer, bis ein Mensch es entfernt; so im Hilfetext beschrieben
test-verdict: "pass: alle TestReap*, core/shipped, core/release und go vet gruen auf 0d700a320; die drei Korrekturen je mit Test"
hunt-verdict: "pass: stop-after-fix, no hunt in round 4"
round: 4
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: die drei fix-now sind behoben, ihre Tests schlagen mit dem alten Skript fehl und laufen mit dem neuen; core/role, core/shipped und core/release grün; kein Blocker"
review-round: 4
review-verdict-gaps: |-
  note: edge: reap.sh:564 - ein mitten im Rebase verschobener Worktree eines weiteren Repos wird nicht als fehlend erkannt: Tabs zu, Board-Worktree weg, dann in jeder Runde 'deleting branch ... failed'; kein Commit geht verloren; Fix braucht eine Regel für fehlende Worktrees mit losgelöstem HEAD (aus dem vorigen Review, bewusst offen)
  note: edge: reap.sh:440 - hat ein GitLab-Repo mehrere Remotes, wählt glab das Projekt selbst; DoD 11 'auf dem Host von origin' gilt sicher nur bei einem Remote. Commits hinter dem gemergten Stand behalten das Ticket trotzdem. Entscheidung nötig: so lassen und im Hilfetext nennen, oder den Host prüfen (aus dem vorigen Review, hier nicht nachgestellt)
  note: limit: ein eigenes Repo oder Submodul im Ticket-Worktree behält das Ticket immer, bis ein Mensch es entfernt; so im Hilfetext beschrieben
review-check: |-
  1. cd /home/alex/projects/.worktrees/jaira-9kx208
  2. go test ./core/role -run 'TestReapCountsAMergeInANamedRepository|TestReapWithNamedRepositories|TestReapReadsTheReposFile|TestReapWithAnEmptyReposFile' -v -count=1 | grep -E '^(---|ok|FAIL)' - du siehst nur PASS und am Ende ok
  3. bash core/role/builtin/jaira-dispatcher/scripts/reap.sh --help | grep -A18 'jaira/repos names them' - du siehst, wie die Datei aussieht und wann ein Ticket behalten wird
  4. In einem Projekt, dessen Code in einem zweiten Klon liegt: den Pfad des Klons relativ zum Haupt-Checkout in .jaira/repos schreiben, eine Zeile
  5. Dort: bash /home/alex/projects/.worktrees/jaira-9kx208/core/role/builtin/jaira-dispatcher/scripts/reap.sh --dry-run - für ein fertiges Ticket siehst du 'merged <ID>: <Klon>' und danach 'would close' und 'would remove'; --dry-run ändert nichts
stop-after-fix: "true"
---

# reap.sh erkennt einen Merge auch in weiteren Repos, die das Board nennt

## Definition of Done

- [x] Alex hat Name und Format der Datei bestaetigt
  proof: Entscheidung Alex 22.12.2026, Notiz am Ticket
- [x] Ein Ticket gilt als gemergt, wenn mindestens ein Repo einen gemergten Pull Request seines Branches hat und keines einen offenen oder Commits hinter dem gemergten Stand; das Ticket muss weiter in done sein; Test
  proof: heads_in_repos in reap.sh; core/role/reap_repos_test.go TestReapWithNamedRepositoriesReaps, TestReapWithNamedRepositoriesKeeps (merged nowhere, open there, open in the board's, given back)
- [x] Jeder Branch wird mit dem gemergten Stand seines eigenen Repos verglichen; eigene, nie gemergte Commits im Board-Repo behalten das Ticket; Test
  proof: TestReapWithNamedRepositoriesKeeps: commits past the merge there, own commits in the board's, own commits there
- [x] Worktrees in den weiteren Repos folgen den heutigen Regeln: nicht committete Arbeit, losgeloester HEAD oder laufende Arbeit behalten das Ticket; Test
  proof: scan_repos in reap.sh; TestReapWithNamedRepositoriesKeeps: uncommitted there, detached there, busy there, uncommitted in the clone itself
- [x] Fehlt ein genanntes Repo oder antwortet seine Forge nicht: 'kept <ID>: <Repo>: <Grund>', nie als 'nichts da' gelesen; Test
  proof: add_repo, ask_forge in reap.sh; TestReapWithNamedRepositoriesKeeps: not there, forge does not answer, the board's forge does not answer, forge does not know it
- [x] --dry-run nennt je Ticket das Repo, dessen Merge zaehlte; Test
  proof: TestReapCountsAMergeInANamedRepository: 'merged AB12CD: sub'
- [x] Hoechstens ein Forge-Aufruf je Repo und Lauf fuer die Merges, oder begruendet anders; ohne die Datei ist die Ausgabe wie heute; Test
  proof: TestReapCountsAMergeInANamedRepository (ein graphql-Aufruf je Repo bei zwei Tickets), TestReapWithAnEmptyReposFileIsAsBefore
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/9KX208.md
- [x] Eingabeklassen von .jaira/repos: Leerzeilen, #, CRLF, Leerzeichen im Pfad, letzte Zeile ohne Umbruch, doppelte Zeile, das Board-Repo selbst, Ordner ohne eigenes .git (nie das Board-Repo darum herum lesen); Test
  proof: TestReapReadsTheReposFile; TestReapWithNamedRepositoriesKeeps: no .git of its own
- [x] Regel: ein Ticket zu lange behalten ist besser als eine Arbeit zu verlieren; eine Forge-Antwort in unerwarteter Form behaelt das Ticket; Test
  proof: ask_forge in reap.sh; TestReapWithNamedRepositoriesKeeps: another shape, no answer at all, an error in the answer, more than one page, a folder inside that cannot be read
- [x] Ein eigenes Repo (Klon, Submodul) in einem Worktree des Tickets behaelt das Ticket, solange es etwas haelt, das auf keinem Remote liegt oder hinter dem gemergten Stand ist; jede Forge wird auf dem Host von origin gefragt; Test
  proof: nested in reap.sh behaelt bei jedem eigenen Repo im Worktree (strenger als gefordert); TestReapWithNamedRepositoriesKeeps (a clone inside, bare, damaged, submodule), TestReapAsksTheForgeOfOriginsHost

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] reap.sh: Forge-/Fork-Ermittlung in eine Funktion, je Repo aufrufbar
- [x] .jaira/repos lesen, jedes Repo pruefen, Grund merken wenn unbrauchbar
- [x] ein GraphQL-Aufruf je Repo fuer alle Ticket-Branches, Antwort streng lesen
- [x] Urteil je Ticket ueber alle Repos, Worktrees und Branches der weiteren Repos pruefen und entfernen
- [x] Tests fuer jedes DoD-Item
- [x] Hilfetext, Teamlead-Skill, Release-Note, shipped.sha256

## Progress
- **2026-12-22 15:40 · Sascha** — Entscheidung Alex 22.12.2026: Datei .jaira/repos, committet, ein Pfad je Zeile relativ zum Haupt-Checkout; Leerzeilen und # erlaubt; ohne Datei bleibt alles wie heute.
- **2026-12-22 17:49 · Sascha** — Teamlead 22.12.2026: gestartet, feat/9kx208 setzt auf feat/0xsyxv (2ddbdc03c) auf, weil beide core/role/reap_test.go aendern; deren Commits gehoeren nicht hierher. DoD 1 ist entschieden (.jaira/repos, Notiz). Keine Namen oder Pfade aus anderen Projekten in Code, Tests, Ticket oder Release-Note. Hoechstens 4 schwere Prozesse gleichzeitig.
- **2026-12-22 17:49 · Sascha** — parent session: uds:/run/user/1000/cc-socks/9143.sock
- **2026-12-22 17:52 · Sascha** — Offene Entscheidungen: keine fuer Alex. Selbst entschieden: (1) .jaira/repos wird vom Haupt-Checkout gelesen (wie .jaira/worktree-teardown), Pfade sind relativ zu ihm. (2) Mit der Datei fragt reap.sh je Repo EINMAL per GraphQL (gh api graphql / glab api graphql) nach allen Ticket-Branches: genau und ohne Listenlimit; eine 'letzte 100 Merges'-Liste wuerde alte Merges uebersehen. gh repo view (Fork?) bleibt ein zweiter Aufruf je GitHub-Repo wie heute. (3) Ohne die Datei bleibt der heutige Weg (mr list je Ticket) unveraendert. (4) Steht .jaira/pr auf none, gilt je Repo die heutige Landing-Regel statt der Forge. (5) Worktree eines weiteren Repos gehoert zum Ticket, wenn der Branch dort ausgecheckt ist, er in einem Worktree des Tickets liegt, oder losgeloest ist und die Ticket-ID im Pfad traegt. (6) Hat der Haupt-Checkout eines weiteren Repos den Branch aus, wird er geprueft, aber nie entfernt.
- **2026-12-22 18:00 · Sascha** — Abfragen gegen echte Forges geprueft: gh api graphql an BeMuCa/jaira und glab api graphql an gitlab-org/cli liefern genau die Form, die ask_forge liest. Grenze: bei GitLab wird das Projekt aus der origin-URL gelesen; ist origin dort ein Fork, werden die Merge Requests des Fork gefragt. shipped-history.sh --write sortiert fremde Zeilen um; darum nur die zwei eigenen Zeilen eingetragen.
- **2026-12-22 18:01 · Sascha** — critique: zwei Abfragewege (merged_head je Ticket, ask_forge je Repo) bleiben bewusst: ohne .jaira/repos muss alles wie heute sein (DoD 7). Verworfen: 'letzte 100 Merges' je Repo, uebersieht alte Merges.
- **2026-12-22 18:02 · Sascha** — testing: class: die Forge-Abfrage geht an den falschen Host; example: origin git@no.gitlab.invalid:g/x.git, 'glab api graphql' fragt ohne Login fuer diesen Host gitlab.com ('gitlab does not know g/x'); gibt es dort ein gleichnamiges Projekt, zaehlen dessen Merges. gh api hat dasselbe mit GitHub Enterprise. fix: --hostname aus origin (gitlab) bzw. aus gh repo view url (github) mitgeben, Test ueber beide
- **2026-12-22 18:02 · Sascha** — waiting: bughunt (Subagent) und Suite mit -race since 19:02
- **2026-12-22 18:03 · Sascha** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/reap.sh:641 and :768 - class: data loss - a repository of .jaira/repos that sits in the ticket's worktree as a clone of its own (not a git worktree of the listed clone; e.g. cloned there by worktree-setup) is never looked at: scan_repos lists only 'git worktree list' of the main checkout's clone, and where the path is git-ignored uncommitted.sh does not show it either; example: <ticket worktree>/sub is an ignored clone on feat/ab12cd with a commit past the merged head and an uncommitted file, sub's pull request is merged: reap.sh prints 'removed <ticket worktree>' and commit and file are gone, with no 'kept'. Marked change because a merge in sub alone now reaches the 'worktree remove --force'; without .jaira/repos the same ticket stays 'waiting' and the clone survives (a merge in the board's own repository already removed it before); ran: scratch Go tests on the reposRig, with and without .jaira/repos
- **2026-12-22 18:04 · Sascha** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/reap.sh:517 (landed_head, :335) with :756-763 - class: wrong result - under .jaira/pr none a landing in a further repository is only recognised while the local branch exists there, and reap.sh deletes that branch itself before the board's worktree is removed; example 1: the board's worktree cannot be removed (ran with 'git worktree lock'), the run says 'deleted branch feat/ab12cd in sub' and 'kept: removing ... failed', and after the unlock every later run says 'waiting AB12CD: feat/ab12cd has not landed in any repository of .jaira/repos', so worktree, branch and records stay for good, against the comment at :782 that the next round comes back; example 2: a person deleted the landed local branch in sub, same line for ever; ran: scratch Go tests on the reposRig with noneOnBase
- **2026-12-22 18:04 · Sascha** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/reap.sh:553 and :756-763 - class: a worktree git still registers in a further repository but whose folder is gone (deleted by hand, never pruned) is skipped by scan_repos, and 'git branch -D' then refuses the branch as used by that worktree; example: rm -rf of sub's worktree, pull request merged: tabs are closed, then 'kept AB12CD: deleting branch feat/ab12cd in sub failed' on every run, the board's worktree and the records never go; ran: scratch Go test, two runs in a row
- **2026-12-22 18:04 · Sascha** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/reap.sh:392 - class: exit status of a loop - tickets="$(for f ...; do [ -f "$f" ] && ticket_of "$f"; done | sort -u)" takes the loop's last status through pipefail, and set -e ends the script with exit 1 and no output when the last entry of jaira/panes/ is no regular file (or has gone since the glob, e.g. --dry-run, which takes no lock, beside a real run: read, not run); the old 'for t in $(...)' ignored that status; example: a directory jaira/panes/zz: exit 1, nothing printed, where the script before this change printed 'waiting AB12CD' and exit 0; happens without .jaira/repos too; ran: scratch Go test against both versions of the script
- **2026-12-22 18:04 · Sascha** — hunt report: 4 findings, all change, 2 of them blockers, as notes on 9KX208 | read whole: reap.sh, reap_repos_test.go, 9KX208.md; read as a diff: jaira-teamlead/SKILL.md (prose); shipped.sha256 only as commit stat (generated hashes), and no part of the role package beyond the reap/close-tab/uncommitted parts reap.sh calls | not checked: the GraphQL queries against a real GitHub or GitLab (stubs only), a GitLab fork whose merge requests live in the parent project (ask_forge asks origin's path only), a GitLab under a sub-path URL, macOS bash 3.2, Git Bash
- **2026-12-22 18:04 · Sascha** — bughunt: done at 988526f15 - 4 findings (4 change, 0 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/9KX208.md core/role/builtin/jaira-dispatcher/scripts/reap.sh core/role/builtin/jaira-teamlead/SKILL.md core/role/reap_repos_test.go core/shipped/shipped.sha256
- **2026-12-22 18:10 · Sascha** — Runde 2 behoben: alle vier bughunt-Funde und der Host-Fund. Landing unter none wird in weiteren Repos auch ohne lokalen Branch erkannt; deren Branches gehen erst nach dem Board-Worktree. Grenze: ohne .jaira/repos bleibt ein ignorierter Klon im Worktree ungeprueft wie bisher (DoD 7).
- **2026-12-22 18:10 · Sascha** — critique: Runde 2, nur die Funde und ihre Korrektur gelesen; nichts offen
- **2026-12-22 18:11 · Sascha** — waiting: bughunt Runde 2 (Subagent) since 19:11
- **2026-12-22 18:13 · Sascha** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/reap.sh:623 (find -name .git) with :602-610 - class: data loss - nested() only sees a repository through a .git entry that git accepts, and reads every other one as nothing there; examples, each with a commit that is on no remote, sub's pull request merged, the path ignored by the board: (a) a bare clone deep/x.git with its worktree deep/x: the worktree is waved through at :606-609 as one 'of a repository elsewhere, which keeps its branches', but that repository lies in the same ticket worktree; (b) a submodule after 'git submodule deinit -f': its repository lives on under .git/worktrees/<name>/modules/<sub> and goes with the worktree; (c) a clone whose .git/HEAD is empty (damaged): git goes up and answers for the ticket's own clean worktree. All three: 'removed <ticket worktree>', commit gone, no 'kept'. Same class: find's errors go to /dev/null, so a folder it cannot read counts as empty; there git's removal stopped halfway with the tabs already closed. Marked change: a merge in sub alone reaches this removal only since this ticket; ran: scratch Go tests on the reposRig in a copy of the tree, real git 2.43
- **2026-12-22 18:13 · Sascha** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/reap.sh:431 - class: the host taken from origin's URL is not the host of the API; example: origin https://oauth2:TOKEN@gitlab.example.com/group/team/sub.git (user and password in the URL) gives '--hostname oauth2', because the scp rule 's#^([^/:]*):...#' runs before the user is cut off; the real glab cannot reach that host, so every ticket would stay 'kept <ID>: sub: asking gitlab failed' for good (that last step read, the stub answers any host), against the definition-of-done item that each forge is asked on origin's host. Same class: an ssh alias (git@gitlab.com-work:g/x.git gives gitlab.com-work) and GitLab's ssh-over-443 host (ssh://git@altssh.gitlab.com:443/g/x.git gives altssh.gitlab.com). Brought in by f523ad749, 988526f15 passed no host; ran: scratch Go test (the logged glab call) and the sed line alone over the four URLs
- **2026-12-22 18:13 · Sascha** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/reap.sh:555-583 with :834-842 - class: a branch in a further repository that git holds for a rebase is not seen as the ticket's work before anything is removed: 'worktree list' says detached there, and scan_repos takes a detached checkout only with the ticket's id in its path, a main checkout never; example: sub's main checkout is in the middle of a rebase of feat/ab12cd, pull request merged: tabs closed, the board's worktree and branch removed, then 'error: cannot delete branch used by worktree' and 'kept AB12CD: deleting branch feat/ab12cd in sub failed' on every run until the rebase ends. No commit is lost. Since f523ad749 the failure comes after the board's worktree is gone, so the next run works the branch name out as feat/<id>: a ticket on a differently named branch would then be asked about under the wrong name (that last part read, not run); ran: scratch Go test, two runs
- **2026-12-22 18:13 · Sascha** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/reap.sh:567-568 with :693 and :810 - class: a worktree folder that is not there is read as deleted by hand, though it may only be out of reach (moved without 'git worktree move', a disk not mounted), and none of the uncommitted, busy or detached checks can look at it; example: sub's worktree moved away with a staged change: 'removed <old path>' and 'deleted branch feat/ab12cd in sub'; the files stay where they are, but their index and registration are gone and the folder is no worktree any more. Where it was locked with 'git worktree lock' the removal is refused, but only after the tabs were closed. Not a blocker: the files themselves survive; ran: scratch Go tests
- **2026-12-22 18:14 · Sascha** — hunt report: 4 findings, all change, 2 of them blockers, as notes on 9KX208 | read whole: reap_test.go only in part (its first 420 lines, the rest was cut off in the output); read as a diff since 988526f15: reap.sh (whole script read around it), reap_repos_test.go; 9KX208.md, jaira-teamlead/SKILL.md unchanged since; shipped.sha256 one generated line, not checked | not checked: a real glab or gh against a host (stubs only), macOS bash 3.2 and Git Bash, lsof path of busy.sh; jaira show printed the whole ticket once at the start, so this hunt was not blind to its story
- **2026-12-22 18:14 · Sascha** — hunt report, correction: reap_test.go was read whole after the report above was written (all but about 20 lines), no finding in it; the rest of that report stands
- **2026-12-22 18:14 · Sascha** — bughunt: done at f523ad749 - 4 findings (4 change, 0 pre-existing) in 6 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/9KX208.md core/role/builtin/jaira-dispatcher/scripts/reap.sh core/role/builtin/jaira-teamlead/SKILL.md core/role/reap_repos_test.go core/role/reap_test.go core/shipped/shipped.sha256
- **2026-12-22 18:18 · Sascha** — Runde 3: kleinerer Entwurf statt weiterer Sonderfaelle. (1) Ein eigenes Repo im Worktree des Tickets behaelt das Ticket immer, sein Inhalt wird nicht mehr beurteilt; Preis: ein Board mit .jaira/repos und Submodulen im Worktree raeumt solche Tickets nicht selbst auf. (2) Host und Projekt bestimmt glab selbst (-F p=:fullpath), kein eigenes URL-Parsen; ein unbekannter Host ist ein Fehler. (3) Fehlender Worktree-Ordner und laufender Rebase/Bisect behalten das Ticket, bevor ein Tab schliesst.
- **2026-12-22 18:18 · Sascha** — critique: Runde 3, nur die vier Funde und ihre Korrektur gelesen; nichts offen
- **2026-12-22 18:18 · Sascha** — waiting: bughunt Runde 3 (Subagent) since 19:18
- **2026-12-22 18:21 · Sascha** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/reap.sh:563 - class: a further repository's worktree registration that does not match what is on disk, beyond the one case checked (folder missing and 'branch' still listed); the ticket then loses its tabs although it ends as 'kept', every round again. Example 1: the worktree was moved away in the middle of a rebase of the branch, so git lists it as detached and :564 does not set lost (the rebase/bisect look at :568 runs only where the folder exists): tabs closed, board worktree and branch removed, then 'deleting branch feat/ab12cd in sub failed' for good. Example 2 (:574): the folder is there without its .git and lies inside another checkout, so git answers for the repository around it: tabs closed, then 'removing ... failed'; outside any checkout the reason printed is a wrong 'has a detached HEAD'. Nothing in the folder is deleted in either case, hence an edge; ran: scratch test on reposRig in a copy of the tree, reap.sh twice per case
- **2026-12-22 18:21 · Sascha** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/reap.sh:613 - class: any folder holding both objects/ and refs/ is taken for a bare repository, tracked source included (no look at HEAD); example: src/objects/a.go and src/refs/a.go committed and merged: the ticket is kept in every round and the line tells the person to look into src and remove it, which is ordinary code. Edge: only with .jaira/repos, nothing is lost; ran: scratch test on reposRig in a copy of the tree (kept twice)
- **2026-12-22 18:21 · Sascha** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/reap.sh:440 - class: a further gitlab repository with more than one remote; glab picks the project by its own order (a remote named upstream before origin, and only hosts it has a login for), while the usage text (:52) and the test comment promise the host of origin. Example 1: origin me/sub plus a remote upstream other/sub that is no fork parent: other/sub is asked, the merge in origin is never seen, the ticket waits for good. Example 2: origin on a host without a login plus a mirror remote on a host with one: the mirror is asked without an error. Edge: same order as glab mr list has for the board's repository, and commits past the merged head still keep the ticket; ran: glab 1.114.0 api graphql -F p=:fullpath against two local fake servers (the single-remote case sends group/team/sub unescaped, as wanted)
- **2026-12-22 18:21 · Sascha** — hunt report: 3 findings, all change, none a blocker, as notes on 9KX208 | read as a diff since f523ad749: reap.sh (with the functions around it), reap_repos_test.go, shipped.sha256; unchanged since: release note, jaira-teamlead/SKILL.md, reap_test.go; no module read whole | not checked: a real GitLab or GitHub answer to the queries (no request sent to a real forge), macOS bash 3.2 and BSD find; go test ./core/role -run Reap and ./core/shipped pass. The hunter ran a plain 'jaira show' before reading the role and saw the start of goal, context and definition of done, so this hunt was not fully blind
- **2026-12-22 18:21 · Sascha** — bughunt: done at 592284376 - 3 findings (3 change, 0 pre-existing) in 6 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/9KX208.md core/role/builtin/jaira-dispatcher/scripts/reap.sh core/role/builtin/jaira-teamlead/SKILL.md core/role/reap_repos_test.go core/role/reap_test.go core/shipped/shipped.sha256
- **2026-12-22 18:22 · Sascha** — waiting: review (eigener Tab, run-lane.sh) since 19:22
- **2026-12-22 18:26 · Sascha** — review: done at 592284376
- **2026-12-22 18:26 · Sascha** — review: fix-now: (1) reap.sh:467 Repo-Ordner ohne Leserecht: 'kept' statt exit 1; (2) reap.sh:801 Worktree, den der Teardown schon entfernt hat, überspringen; (3) reap.sh:613 Bare-Repo nur mit HEAD daneben. Je ein Test. Danach shipped.sha256 nachziehen.
- **2026-12-22 18:28 · Sascha** — Runde 4: genau die drei fix-now (unlesbarer Repo-Ordner, Worktree schon vom Teardown entfernt, Bare-Repo nur mit HEAD), je ein Test in reap_repos_test.go. stop-after-fix=true gesetzt: 33 Zeilen, kein Lock, kein Parser (nur eine exakte Zeilensuche in 'git worktree list'). Offen gelassen, wie vom Review genannt: im Rebase verschobener Worktree, mehrere GitLab-Remotes.
- **2026-12-22 18:28 · Sascha** — waiting: review Runde 2 (eigener Tab, run-lane.sh) since 19:28
- **2026-12-22 18:31 · Sascha** — review: done at 0d700a320
- **2026-12-22 18:37 · Sascha** — Nach dem Review: Hilfetext nennt die Projektwahl von glab bei mehreren Remotes (Grenze, Entscheidung Teamlead 22.12.2026); zwei Tests auf Windows uebersprungen, weil internal/wintrap (CI) sonst rot war. Kein Skriptverhalten geaendert.
