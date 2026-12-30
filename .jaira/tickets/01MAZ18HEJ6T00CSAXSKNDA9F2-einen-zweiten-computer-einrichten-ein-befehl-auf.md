---
id: 01MAZ18HEJ6T00CSAXSKNDA9F2
title: "Einen zweiten Computer einrichten: ein Befehl auf jeder Seite, keine Skripte"
status: testing
ready: true
creator: Sascha
assignee: Sascha
goal: "Wer Worker auf einem zweiten eigenen Computer laufen lassen will, gibt dort einen Befehl ein und beantwortet hoechstens zwei Fragen."
context: |-
  Wunsch von Alex am 2026-12-28: 'надо это легче сделать через jaira без скриптов' (einfacher, ueber jaira, ohne Skripte).
  An dem Tag waren es sieben Befehle und ein Python-Skript, rund 40 Minuten: whoami --set --join, inbox, people trust --own (auf beiden Seiten), worker allow, max-workers von Hand in ~/.jaira/settings.json, worker listen.
  Woran es hing: das Board war mit dem falschen Remote verbunden und der Schluessel kam nicht an; die Zeile 'Sascha' galt nicht als eigene; ein Befehl lief im Fenster des Servers; max-workers fehlte und liess sich nur in der Datei setzen.
  Was bleibt: nur ein Mensch am Terminal darf einem Computer erlauben, hier Agenten zu starten.
definition-of-done: "'jaira worker setup' auf dem neuen Computer fuehrt durch alles: Name, Remote, Schluessel, Erlaubnis, Zahl der Worker; es macht selbst, was es kann, fragt nur das Offene und startet am Ende listen; Test"
tags:
  - cli
blocked-by: []
related:
  - 01MAZ0W76FQQP7KTD9BZY1ZRXJ
commits: []
created-at: 2026-12-28T19:15:29Z
updated-at: 2026-12-30T15:30:46Z
updated-by: Sascha
claimed-by: NX2CFP-59277
claimed-at: 2026-12-30T13:30:10Z
outcome-what: "jaira worker setup [--send|--check|--autostart], jaira worker max, settings row for max-workers"
outcome-why: a second computer took seven commands and a script
outcome-resolves: "one command per side, code compared by the person, at most two questions; --check names what is missing"
executed-by: sonnet-5-6 medium
review-summary: none
review-gaps: none
test-verdict: "pass: internal/cli green, vet ok after the second fix. DoD 10 left for the person. whole suite: not run yet"
hunt-verdict: "fail: third reading, 3 blockers: autostart service (kills workers on restart; lacks JAIRA_USER/branch prefix) and --send stopping on an old computer's Confirm error"
round: 3
back-from: testing
back-by: lane
back-count: "0"
question: ""
---

# Einen zweiten Computer einrichten: ein Befehl auf jeder Seite, keine Skripte

## Definition of Done

- [x] 'jaira worker setup' auf dem neuen Computer fuehrt durch alles: Name, Remote, Schluessel, Erlaubnis, Zahl der Worker; es macht selbst, was es kann, fragt nur das Offene und startet am Ende listen; Test
  proof: TestWorkerSetupPairsTwoComputers, TestWorkerSetupPairsUnderTwoGitNames; internal/cli/workers_pair.go setupRun
- [x] Beide Seiten zeigen denselben kurzen Code; die Person vergleicht ihn und bestaetigt auf jeder Seite einmal; ohne diese Bestaetigung wird nichts erlaubt; Test
  proof: TestWorkerSetupPairsTwoComputers (same code both sides, no y allows nothing)
- [x] Nur am Terminal: ein Agent, eine Pipe oder ein anderer Computer bekommt eine Absage; Test
  proof: TestWorkerSetupIsPersonOnly; internal/cli/workers_pair.go requirePerson; another computer can only send the five ops of core/remote
- [x] Die Zahl der Worker laesst sich mit einem Befehl und auf der Settings-Seite setzen; Vorschlag nach Kernen und freiem Speicher; Test
  proof: TestSetWorkerLimitKeepsOtherSettings, TestSettingsSetsMaxWorkers, core/queue TestSuggestedWorkers
- [x] Jeder Schritt sagt, auf welchem Computer man ist; auf dem falschen sagt er es, statt Erfolg zu melden; Test
  proof: TestWorkerSetupPairsTwoComputers (wrong computer); internal/cli/workers_pair.go checkSide
- [x] Ein zweiter Lauf macht dort weiter, wo der erste stehen blieb, und aendert Fertiges nicht; Test
  proof: TestWorkerSetupPairsTwoComputers (second run asks nothing)
- [x] 'jaira worker setup --check' sagt je Punkt, was fehlt, mit dem naechsten Befehl; Test
  proof: TestWorkerSetupPairsTwoComputers (--check); internal/cli/workers_pair.go setupCheck
- [x] Auf Wunsch laeuft listen nach dem Anmelden von selbst (systemd --user, sonst sagt es, dass es nicht geht)
  proof: TestListenUnitQuotesPaths, TestAutostartWithoutSystemdSaysSo; internal/cli/workers_autostart.go installListen
- [x] docs/COMMANDS.md und core/release/notes/<ID>.md
  proof: docs/COMMANDS.md rows 'worker setup' and 'worker max'; core/release/notes/NDA9F2.md
- [ ] seen by a person: on two real computers run 'jaira worker setup', 'setup --send', 'setup' again - same code, listen starts; on a Linux one '--autostart' and a reboot

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 13:29 · Sascha** — Teamlead 2026-12-30: this runs on the person's own computer, which is free for about an hour - commit and push to origin after every step, so another machine can carry on. subagents on sonnet/haiku; blockers only; no PR.
- **2026-12-30 13:31 · Sascha** — decision (worker 2026-12-30), design - no open question, disagree at signoff:
1. Two sides, one command: 'jaira worker setup' on the NEW computer (it will run workers); 'jaira worker setup --send' on the computer used so far. Each prints which computer it is ('this computer: <fingerprint>') and the line for the other one. A --send on a computer set up to run workers, and the reverse, says so and exits non-zero.
2. Resume: no progress file for steps - every run reads the real state (name, remote, keys, confirmed, allowed, max-workers, listener) and does only what is missing. Only the side (run/send) is remembered in the clone's state dir.
3. Code: both sides derive it from both public key words, sorted, slow (iterated SHA-256), shown as XXXX-XXXX-XXXX. A candidate key is an unconfirmed key on one's OWN line of the people list (box.Keys). Several candidates: show the code of each, person picks. 'y' on each side; anything else allows nothing. New side: box.Confirm(own=true) + node.Allow. --send side: box.Confirm(own=true) only, no Allow.
4. Questions on the new computer: the name only where it cannot be told (whoami), and the code. Worker count is NOT asked: set to the suggestion when unset, never overwritten.
5. 'jaira worker max [n]' shows/sets max-workers (settings.Update, >=1); same field on the TUI settings page (the web has no settings page). Suggestion = max(1, min(cores/2, freeGB/2)).
6. Terminal only: atATerminal for setup (not --check) and for 'worker max n'; also refused inside an agent session if jaira already has such a check - reuse, do not invent a second rule.
7. Autostart: 'setup --autostart' writes a systemd --user unit for listen in this clone; no systemd --user: say so, exit non-zero.
8. Without setup --check writing anything: one line per point (name, remote, key, pairing, allowed, max-workers, listener) with the next command; --json too.
- **2026-12-30 13:31 · Sascha** — waiting: in-progress lane agent on haiku (tab) since 14:31
- **2026-12-30 13:42 · Sascha** — Stand 2026-12-30 (Haiku in-progress): committed 45792ce11 'worker max' (settings.Settings.MaxWorkers, internal/cli/workers_setup.go; tests TestSuggestedWorkers, TestSetWorkerLimitKeepsOtherSettings) and 03c3dd62c 'worker setup' + '--send' + '--check' (internal/cli/workers_pair.go; tests TestPairCodeSameOnBothSides, TestWorkerSetupIsPersonOnly). Full internal/cli suite green (349s). OPEN: 8 autostart (systemd --user unit) not written; 4 TUI settings page not done (CLI only); 6 resume is partly by design (every run reads real state) but no test; the reverse refusal (setup on a computer that sends) is not done; 1/2/5/7 not proven end to end on two computers - only pairCode and the terminal refusals are tested; --check also publishes this computer's key to the people list via openStore (existing side effect of opening the board), not stated in the DoD. Next: wire the TUI page or leave as note; write the 2-computer test; then --doing/--done per item with --proof.
- **2026-12-30 14:58 · Sascha** — in-progress: haiku left 2 commits and stopped half way (resume failed with no_other, --check published the key, no name question, no autostart, no TUI row); worker finished it on sonnet. Code is 16 hex of 200k-times SHA-256 over both fingerprints (80 bit each). Not proven: two real computers, real systemd. Whole suite: not run yet.
- **2026-12-30 14:58 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:58 · Sascha** — critique+optimize on sonnet (teamlead: no opus). Kept: one file for the two sides, listener reused, memory read reused from core/queue. Own-work judging; the fresh review is the independent look.
- **2026-12-30 14:59 · Sascha** — waiting: bug hunt (subagent) since 15:59
- **2026-12-30 15:03 · Sascha** — bughunt: change: blocker: internal/cli/workers_pair.go:238 (setupName) with workers_remote.go:66 and workers_pair.go:284 - class: the person's name is asked or changed after the key was already published under the old name and after the Box took its Me once at openStore; so one person under two git names never pairs. example: laptop git name ada, new computer git name grace; server types ada at the question, yet its key stays on the grace line and jaira still calls it grace; both sides end in no_other and the server asks the same question on every run (4 runs on server, 3 on laptop; answering with Enter on the laptop). Also the laptop, which has the right name, is asked whether it is grace. ran: scratch go test with the twoBoards harness, server typed ada, laptop pressed Enter, repeated
- **2026-12-30 15:03 · Sascha** — bughunt: change: blocker: core/settings/settings.go:54 - class: a new typed field makes a value of the wrong type fail the whole settings file, so every other setting is dropped; example: {"remote":"upstream","hook":"/h.sh","max-workers":"3"} now loads with remote and hook empty (refs go to origin, hook silent), settings.Update and therefore 'jaira worker max 3' and every TUI settings save refuse with 'does not parse'; before this change only max-workers was refused. Same for 2.5 or true. Language has a lenient type for exactly this reason. ran: scratch test settings.Load() + setWorkerLimit(3)
- **2026-12-30 15:03 · Sascha** — bughunt: change: blocker: internal/cli/workers_pair.go:440 (setupCheck, also :448 and :463) - class: --check ignores the side file and reports the new-computer points on the computer that sends; example: after a complete pairing, --check on the laptop says 'allowed: no computer may start workers here -> jaira worker setup', plus max-workers and listener missing; following that advice exits wrong_computer. ran: scratch test, setup --send then setup --check then setup on the sender
- **2026-12-30 15:03 · Sascha** — bughunt: change: blocker: internal/cli/workers_pair.go:34 (pairCode, :27-42) - class: a 64-bit short code with no commitment, over keys that are public on the people list beforehand, can be searched offline; example: somebody with push right adds key A2 to the server's view and A1 to the laptop's with code(laptopKey,A1) == code(serverKey,A2); both screens show the same code, the person answers y, the attacker may start workers on the server. Cost is a birthday search of about 2^33 codes x 200000 SHA-256 = about 2^51 hashes, hours to days on GPUs, so the comment 'cannot be searched for' is wrong. Longer code (>=112 bits shown) or a commit-then-reveal step closes it. read; cost computed, not run
- **2026-12-30 15:03 · Sascha** — bughunt: change: internal/cli/workers_pair.go:323 (notAllowed, :159) - class: setup on a computer offers every confirmed, not yet allowed computer for 'may start workers here', asking only about codes; example: with a second worker computer, both workers are asked about each other (signatures by the laptop make them confirmed), the code asked about is one the sending computer never shows, a rerun of setup on the first worker asks again although a second run should ask nothing, and y lets one worker computer run agents on the other; a computer removed with 'jaira worker allow --rm' is offered again, too. The prompt never says that y grants this. ran: scratch test with three clones
- **2026-12-30 15:03 · Sascha** — bughunt: change: internal/cli/workers_pair.go:240 and :406 - class: identity() is never empty (falls back to git name, USER, then 'unknown'), so the 'no name yet' branches are dead: setup never asks 'Your name', --check never says name missing; example: no jaira name and no git user.name -> the key goes under the OS user name, or with no USER either, 'unknown' and a PublishKey error. read: core/identity/identity.go currentIn/raw
- **2026-12-30 15:03 · Sascha** — bughunt: change: internal/cli/workers_autostart.go:36 and :74-83 - class: the service neither gets the environment setup ran in (only PATH: no JAIRA_HOME, SSH_AUTH_SOCK, JAIRA_STARTER) nor is checked to be up before 'Done ... runs' (the holdListen result at :80 is ignored); example: with JAIRA_HOME set, the service reads ~/.jaira, finds no max-workers or key and restarts every 30s while setup said it runs; same message when a listener already runs in a terminal and the service exits at once. read
- **2026-12-30 15:03 · Sascha** — bughunt: change: internal/cli/workers_pair.go:372 and :96 - class: which side a computer is on is guessed from signals that do not say it; example: a laptop that already lets another computer start workers on it is refused 'setup --send' (wrong_computer) and cannot add a server; and as the side is kept only after success, 'jaira worker setup' typed on the laptop before any successful run goes through and lets the server start agents on the laptop. read
- **2026-12-30 15:03 · Sascha** — bughunt: change: internal/cli/workers_pair.go:132 and :384 - class: the send side reports more than happened; example: the signature does not reach the remote and jaira says 'run this again', but the key is confirmed locally by then so a rerun asks nothing and never signs; and 'setup --send' before the new computer ran says 'Done here' with exit 0 when any other confirmed computer exists. read
- **2026-12-30 15:03 · Sascha** — hunt report: 9 findings, all change, 4 blockers, notes on NDA9F2 | read whole: the 13 listed files; read in part: core/inbox trust/keys, core/remote, core/identity, internal/cli name.go and workers_remote.go | not checked: real systemd and a real second computer (tests stub both), the code-search attack was costed, not run; commit subjects of the change were in my session's start context
- **2026-12-30 15:03 · Sascha** — bughunt: done at 6c434a174 - first hunt, 9 findings (9 change, 4 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/queue/suggest.go core/queue/suggest_test.go core/release/notes/NDA9F2.md core/settings/settings.go docs/COMMANDS.md internal/cli/workers.go internal/cli/workers_autostart.go internal/cli/workers_pair.go internal/cli/workers_pair_test.go internal/cli/workers_setup.go internal/cli/workers_setup_test.go internal/tui/settings.go internal/tui/settings_workers_test.go
- **2026-12-30 15:04 · Sascha** — hunt: 4 blockers + 5 smaller, all of this change, all taken
- **2026-12-30 15:14 · Sascha** — hunt round 1 fixed: all 9. Accepted limit: 'setup' typed on the sending computer before any successful run is stopped only by the question, which now names the computer and says y lets the other start agents on it.
- **2026-12-30 15:14 · Sascha** — waiting: bug hunt of the correction (subagent) since 16:14
- **2026-12-30 15:17 · Sascha** — bughunt: change: blocker: internal/cli/workers_pair.go:330 - class: setup reports success although this computer's key never reached the people list; the explicit node.Box.PublishKey() with its error check is gone, remoteNode() publishes through refs.PublishKey() which swallows every error, and Peers() only needs the local key file (also: Confirm signs nothing and returns no error when the own key is not on the line, --send side too); example: new computer may fetch but not push the board (read-only clone or credential, server hook on refs/jaira/people) - 'worker setup' prints 'Done', allows the other, exit 0, and '--send' then says no new computer's key is on the board; ran: probe test in a scratch copy with a rejecting pre-receive hook (server setup err=nil)
- **2026-12-30 15:17 · Sascha** — bughunt: change: internal/cli/workers_pair.go:351 - class: a computer confirmed here but not allowed is never offered once any other one is allowed, and setup still ends 'Done' exit 0; example: A may already start workers here, C counts as confirmed through A's signature, or the run stopped between Confirm and Allow for C - rerun asks nothing about C, only 'jaira worker allow <fp>' helps and no message says so; read
- **2026-12-30 15:17 · Sascha** — bughunt: change: internal/cli/workers_pair.go:289 - class: takeName writes the machine name although JAIRA_USER names who acts ('jaira whoami --set' refuses this, name.go:382); example: JAIRA_USER=ada in a person's shell, on the new computer type another listed name - machine name changes for every board, the key goes on ada's line while candidates are read from the typed name's line; read
- **2026-12-30 15:17 · Sascha** — bughunt: change: internal/cli/workers_autostart.go:101 - class: a rerun of --autostart rewrites the unit but 'enable --now' does not restart an active service, yet prints Done; example: rerun after PATH/JAIRA_HOME changed or jaira moved - the old process keeps the old environment; same list :38: SSH_AUTH_SOCK is frozen into the unit, a per-session socket (agent forwarding) is dead after the next login and overrides the one of the user manager; read
- **2026-12-30 15:17 · Sascha** — bughunt: change: internal/cli/workers_pair.go:407 - class: --send treats every Confirm error as 'confirmed here, not signed' and still ends exit 0; example: all re-confirms fail (key on another of your lines, people list unreadable) - warnings, then 'No new key is waiting. Confirmed before: .' with an empty list; read
- **2026-12-30 15:17 · Sascha** — hunt report: 5 findings, all change, notes on NDA9F2 | read as a diff since 6c434a174: settings.go, COMMANDS.md, workers_autostart/pair/setup(+tests), tui/settings.go, with the callers in remote, inbox trust, refsync; settings_test.go: its new test and the test list | not checked: a real systemd --user service and two real computers; full test suite not run, only my probes
- **2026-12-30 15:17 · Sascha** — bughunt: done at e1778d539 - fix check, 5 findings (5 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/queue/suggest.go core/queue/suggest_test.go core/release/notes/NDA9F2.md core/settings/settings.go core/settings/settings_test.go docs/COMMANDS.md internal/cli/workers.go internal/cli/workers_autostart.go internal/cli/workers_pair.go internal/cli/workers_pair_test.go internal/cli/workers_setup.go internal/cli/workers_setup_test.go internal/tui/settings.go internal/tui/settings_workers_test.go
- **2026-12-30 15:26 · Sascha** — waiting: bug hunt of the second correction (subagent) since 16:26
- **2026-12-30 15:28 · Sascha** — bughunt: change: blocker: internal/cli/workers_autostart.go:102 - class: the listener service has the default KillMode=control-group, so whatever stops or restarts the unit kills every process the listener ever started, and the new 'restart' makes a second 'setup --autostart' do that; example: workers run on the server (claude --bg, detached, still in the unit's cgroup; this includes a claude daemon the listener was first to start), the person runs setup again, they die mid-work. Same with 'systemctl --user stop' and Restart=on-failure (listenUnit, line 45). ran: own transient unit with a 'setsid -f sleep' child, systemctl --user restart killed the child. Not run with real claude workers.
- **2026-12-30 15:28 · Sascha** — bughunt: change: blocker: internal/cli/workers_pair.go:419 - class: 'setup --send' stops on any Confirm error of an already confirmed computer, before it looks at the new ones; example: this computer holds two names (git 'ada' + 'ada-work' in ~/.jaira/identity) and one confirmed computer's key stands on the 'ada-work' line only: node.Peers() counts it, Confirm(st.name='ada') answers 'no key with that fingerprint ... on the line of ada', exit 1, on every run, so no new computer can be confirmed with --send (before this round: a warning and go on). ran: scratch go test in internal/cli (people trust ada-work <fp> --own, then setup --send)
- **2026-12-30 15:28 · Sascha** — bughunt: change: blocker: internal/cli/workers_autostart.go:39 - class: the service lacks environment variables of the setup shell that the listener reads, so it acts differently from the computer that was set up; example: JAIRA_USER=ada exported, 'setup --autostart' says Done, the service runs without it, goes under git's name, counts 0 confirmed and 0 allowed computers and hears nobody. JAIRA_BRANCH_PREFIX (workers_remote.go workerBranch) is missing the same way: starts use feat/. ran: scratch go test - setup under JAIRA_USER, then 'setup --check' and 'worker listen --once' with it unset print 'no computer is allowed to start workers here yet'
- **2026-12-30 15:28 · Sascha** — bughunt: change: internal/cli/workers_autostart.go:39 - class: SSH_AUTH_SOCK is no longer put into the unit on the assumption that the user manager has its own; example: passphrase key in an ssh-agent started by the shell, the user manager has no such variable: setup says Done (is-active only), the listener logs fetch errors and hears nothing. read
- **2026-12-30 15:28 · Sascha** — hunt report: 4 findings, all change (3 blockers), as notes on NDA9F2 | read as a diff since the last round: workers_autostart.go, workers_pair.go, workers_pair_test.go, with their callers and callees | not checked: real claude --bg workers under the systemd unit (only the cgroup kill with a probe process), the ssh-agent case (read only)
- **2026-12-30 15:28 · Sascha** — bughunt: done at 083630c81 - fix check, 4 findings (4 change, 3 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/queue/suggest.go core/queue/suggest_test.go core/release/notes/NDA9F2.md core/settings/settings.go core/settings/settings_test.go docs/COMMANDS.md internal/cli/workers.go internal/cli/workers_autostart.go internal/cli/workers_pair.go internal/cli/workers_pair_test.go internal/cli/workers_setup.go internal/cli/workers_setup_test.go internal/tui/settings.go internal/tui/settings_workers_test.go
- **2026-12-30 15:29 · Sascha** — third round, asking (not fixing). Findings, verbatim in the bughunt notes of 15:28: (1) autostart unit: default KillMode=control-group, a restart kills the workers the listener started; (2) 'setup --send' stops on any Confirm error of an already confirmed computer, so no new one can be confirmed; (3) the unit lacks env the listener reads (JAIRA_USER, JAIRA_BRANCH_PREFIX); plus one smaller: SSH_AUTH_SOCK. Why the loop goes on: the DoD is right, but a systemd service is a second environment and each round finds one more difference; it cannot be tried here with real workers. (2) is my own regression from round 2, a five-line fix.
Options: A (Recommended) take --autostart out of this ticket (DoD 8 moves to a follow-up ticket, to be tried on a real Linux box), fix (2), then the remaining hunt and review. B keep it and fix all four (KillMode=process, pass the env, refuse what cannot be passed), one more round, more findings likely, still unproven on real systemd. Code on origin/feat/nda9f2 is at 083630c81 and green on internal/cli; whole suite not run yet.
- **2026-12-30 15:30 · Sascha** — answer: decision (teamlead 2026-12-30): hunt: A - move autostart (DoD 8) into its own follow-up ticket, mark it superseded here with that proof, fix the --send blocker. Then on to review and signoff; only data loss or a rights hole still blocks.
