---
id: 01MB3S6NBWHDVH97S053FXNEPE
title: "worker setup: listen startet nach dem Anmelden von selbst (systemd --user)"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Auf einem Linux-Rechner laeuft 'jaira worker listen' nach dem Anmelden von selbst, ohne dass laufende Worker dabei sterben."
context: |-
  Heute muss 'jaira worker listen' in einem offenen Terminal laufen.
  In NDA9F2 gab es 'jaira worker setup --autostart'; am 2026-12-30 wieder herausgenommen (Teamlead), letzter Stand mit Code: Commit 083630c81, internal/cli/workers_autostart.go.
  Gefunden vom Bughunt: KillMode=control-group toetet beim Neustart alle Worker; der Unit fehlen JAIRA_USER und JAIRA_BRANCH_PREFIX; SSH_AUTH_SOCK der Shell fehlt im User-Manager.
  Nie mit echtem systemd und echten Workern probiert: auf einer echten Linux-Box pruefen.
definition-of-done: Ein Befehl richtet den Dienst ein; ohne systemd --user sagt er es; Test
tags:
  - cli
blocked-by: []
related: []
follows: 01MAZ18HEJ6T00CSAXSKNDA9F2
commits:
  - 364ab1d41c81e5ffb5187f418af07bb59d004a01
created-at: 2026-12-30T15:30:51Z
updated-at: 2026-12-31T00:50:01Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-31T00:00:37Z"
claimed-by: NVV6MG-1350004
claimed-at: 2026-12-31T00:40:38Z
executed-by: sonnet-5-6 medium
outcome-what: "'jaira worker setup --autostart' writes, enables and starts a systemd --user service for 'worker listen'; KillMode=process, OOMPolicy=continue; the shell's PATH/JAIRA_*/GIT_SSH*/Claude variables go into the unit; a ls-remote in the service environment must pass first"
outcome-why: "listen had to run in an open terminal; the removed NDA9F2 version killed all workers on restart and lost name, branch prefix and ssh agent"
outcome-resolves: "DoD 1-3 by tests; DoD 4 is the person's on a real box (also: ssh after a new login, a shared ControlMaster could make the probe pass falsely; checked: concurrency via the listen lock, error paths, line breaks and quoting, unit file 0600)"
review-summary: "none"
review-gaps: none in the fix round
test-verdict: "pass: at 96b7337f4 ListenUnit/WorkerSetup tests green with -race, wintrap and the shipped-version test green; DoD 1-3 verified; binary: without a terminal exit 3, --autostart --send exit 2; unit passed systemd-analyze verify and KillMode=process kept children on a real stop; two runs at once: atomic write, not exercised for real; whole suite: not run yet; DoD 4 left for the person"
hunt-verdict: "fail: the probe's --setenv=NAME is refused by systemd-run older than ~250, --autostart always fails there"
review-verdict: "accept: the three checkable criteria hold and are tested; no blocker found, three small edges to close in one round"
review-round: 1
review-check: "1. cd ~/projects/.worktrees/jaira-fxnepe && go build -o ~/jaira-fxnepe ./cmd/jaira (build of this change; keep the file, the service runs it)  2. in a paired board clone on the Linux box run ~/jaira-fxnepe worker setup --autostart: it ends with \"Done. ... runs as jaira-listen-....service\"  3. from your other computer run jaira worker start <ticket> --on <box>: jaira worker ls --on <box> lists it  4. on the box run systemctl --user restart <that service name>: the worker is still listed and running  5. log out and in again, then systemctl --user is-active <that service name>: it says active  6. afterwards systemctl --user disable --now <that service name>"
review-verdict-gaps: |-
  note: edge: fix-now: internal/cli/workers_autostart.go:125 - XDG_CONFIG_HOME set only in the shell: the unit lands where the user manager does not look; setup fails, or an older unit in ~/.config is restarted and reported Done. Fix: take the directory from the manager (systemctl --user show-environment), else ~/.config
  note: edge: fix-now: internal/cli/workers_autostart.go:86 - "$" is doubled in the ExecStart executable path, where systemd does not substitute, and not escaped in the systemd-run probe arguments (line 62), where it does. Fix: leave argv[0] undoubled, double "$" in the probe args
  note: edge: fix-now: internal/cli/workers_autostart.go:30 - environment values go to systemd-run as --setenv=NAME=value, readable in /proc/<pid>/cmdline during the probe. Fix: pass --setenv=NAME and set the values in the command's own environment
  note: limit: proxy and API-key variables are not copied into the unit; a remote that needs them is refused by the probe
  note: limit: the unit points at the clone setup ran in, and after jaira self upgrade the service runs the old binary until restarted
round: 3
back-from: testing
back-by: lane
back-count: 1
---

# worker setup: listen startet nach dem Anmelden von selbst (systemd --user)

## Definition of Done

- [x] Ein Befehl richtet den Dienst ein; ohne systemd --user sagt er es; Test
  proof: TestWorkerSetupAutostart (no systemd: says so); internal/cli/workers_autostart.go installListen
- [x] Neustart oder Stopp des Dienstes beendet keinen laufenden Worker; Test
  proof: TestListenUnit (KillMode=process, OOMPolicy=continue); probe on this box: children survive 'systemctl --user stop' with KillMode=process
- [x] Der Dienst hoert dieselben Computer wie 'listen' im Terminal des Einrichtens (Name, Branch-Praefix, ssh), sonst verweigert die Einrichtung und sagt warum; Test
  proof: TestListenUnitEnv, TestWorkerSetupAutostart (probe fails -> refused with reason, no unit)
- [ ] seen by a person: auf einer Linux-Box einrichten, Worker laufen lassen, Dienst neu starten, neu anmelden

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-31 00:00 · Sascha** — Teamlead 2026-12-30: subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR.
- **2026-12-31 00:02 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-31 00:02 · Sascha** — decision (worker 2026-12-31), no open question - disagree at signoff: 'jaira worker setup --autostart' as before. KillMode=process + OOMPolicy=continue (a worker or claude's background service lives in the unit's cgroup). JAIRA_* and the git/ssh/claude variables of the shell go into the unit, never SSH_AUTH_SOCK (per login). Before enabling, 'git ls-remote' runs once via systemd-run with the manager's env plus the unit's: fails -> refused with the reason.
- **2026-12-31 00:12 · Sascha** — waiting: touched tests in the queue (task bakh79qmu) since 00:12; code in internal/cli/workers_autostart.go written, uncommitted
- **2026-12-31 00:33 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-31 00:34 · Sascha** — critique: nothing to send back. Let stand: unit points at the clone setup ran in (a worktree removed later breaks it); a stop while spawn.sh runs may cut a start not yet up (running workers are safe); proxy/API-key variables are not copied into the unit (a remote that needs them is refused by the probe); after 'jaira self upgrade' the service runs the old binary until restarted
- **2026-12-31 00:34 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-31 00:35 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-31 00:35 · Sascha** — waiting: bug hunt (background agent) since 00:35; tests of the touched code are green at 96b7337f4
- **2026-12-31 00:37 · Sascha** — bughunt: change: internal/cli/workers_autostart.go:125 - class: the unit is written to the shell's config dir, which the systemd user manager does not read when XDG_CONFIG_HOME is set only in the shell; example: XDG_CONFIG_HOME=/x/cfg in .bashrc, then setup --autostart writes /x/cfg/systemd/user/jaira-listen-*.service, enable/restart say the unit is not found (exit 1), a stray unit stays behind, and after an earlier run without the variable the OLD unit in ~/.config is restarted with stale environment and reported Done; ran: XDG_CONFIG_HOME=<tmp> systemctl --user restart <unit written there> (exit 5, not found)
- **2026-12-31 00:37 · Sascha** — bughunt: change: internal/cli/workers_autostart.go:53 - class: systemd substitution of "$" handled differently from what unitWord and asService assume; examples: (a) unitWord doubles "$" also in the executable path (line 86), where systemd does not substitute, so a jaira installed under a directory with "$" in its name gets a unit that cannot be executed; (b) systemd-run does substitute in the probe arguments (workers_autostart.go:34), so a clone path containing "$$" or "${NAME}" is probed as another directory and setup is refused; ran: systemd-analyze --user verify on ExecStart="<dir>/x$$$$y/jaira" (not executable), systemd-run --user ... /bin/echo "/tmp/a$$b/${HOME}x" (printed /tmp/a$b//home/...x)
- **2026-12-31 00:37 · Sascha** — bughunt: change: internal/cli/workers_autostart.go:30 - class: environment values passed on a command line, readable by every local user in /proc/<pid>/cmdline, although the unit file is made 0600 for that reason; example: GIT_SSH_COMMAND="sshpass -p secret ssh" or a secret in a JAIRA_* variable is visible as --setenv=... while the ls-remote probe runs (up to 60 s); read
- **2026-12-31 00:37 · Sascha** — hunt report: 3 findings, all change, none a blocker, notes on FXNEPE | read whole: the 7 listed files; read in part where calls led: workers_remote.go, core/remote (Peers, Allow, ListenFile), core/bgrun Hold, core/ticket write helpers | not checked: a real install and reboot of the service (no unit was enabled here), logout without linger, OOMPolicy/KillMode behaviour under a real kill; tests not run
- **2026-12-31 00:37 · Sascha** — bughunt: done at 96b7337f4 - first hunt, 3 findings (3 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/FXNEPE.md core/release/notes/NDA9F2.md docs/COMMANDS.md internal/cli/workers_autostart.go internal/cli/workers_autostart_test.go internal/cli/workers_pair.go internal/cli/workers_pair_test.go
- **2026-12-31 00:39 · Sascha** — testing: note: the hunt's three edges stay (XDG_CONFIG_HOME set only in the shell -> unit in a dir the manager does not read; '$' in exe or clone path; env values visible in cmdline during the probe)
- **2026-12-31 00:40 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-31 00:40 · Sascha** — waiting: fresh review agent since 00:40
- **2026-12-31 00:42 · Sascha** — review: given no give-back; judged 23bd34b..96b7337f4 whole
- **2026-12-31 00:42 · Sascha** — review: done at 96b7337f4
- **2026-12-31 00:42 · Sascha** — review: fix-now: (1) unit directory from the user manager, not the shell's XDG_CONFIG_HOME, workers_autostart.go:125; (2) no $$ in the ExecStart executable path, $ escaped in the probe args, :86/:62; (3) --setenv=NAME without the value on the systemd-run command line, :30. Verdict stays accept.
- **2026-12-31 00:42 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-31 00:47 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-31 00:47 · Sascha** — critique+optimize in one pass over the fix (the three fix-now notes only): nothing to remove or send back
- **2026-12-31 00:47 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-31 00:47 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-31 00:47 · Sascha** — waiting: hunt fix check (background agent) since 00:47
- **2026-12-31 00:49 · Sascha** — bughunt: change: blocker: internal/cli/workers_autostart.go:36-39 - class: relies on a systemd-run newer than what LTS distributions ship; example: systemd-run up to at least v249 (Ubuntu 22.04; also v247 Debian 11, v245 Ubuntu 20.04) has case E: strv_extend(arg_environment, optarg), so --setenv=PATH reaches the manager as the bare string PATH and is refused with "Invalid environment block". The probe always passes env, so --autostart always exits with service_no_remote there and blames ssh. v252 has strv_env_replace_strdup_passthrough and works. Introduced by 8d64d8453 (NAME=value worked before). The test fake systemd-run cannot see it. confirmed: read upstream run.c v245/v247/v249/v252; ran: systemd-run --user -p Environment=BARE -- true (exit 1, Invalid environment block, systemd 257 manager)
- **2026-12-31 00:49 · Sascha** — bughunt: change: internal/cli/workers_autostart.go:56-67 - class: the unit directory is taken from the environment block of units, not from the search path of the manager; example: XDG_CONFIG_HOME set only by ~/.config/environment.d or systemctl --user set-environment/import-environment: printenv shows it, the manager looks up units by getenv in its own process (path-lookup.c) and still reads ~/.config, so the unit is written where it is not searched, enable fails and the file stays behind. systemctl --user show -p UnitPath names the searched directories. confirmed: read (not run: it would mean changing the live user manager)
- **2026-12-31 00:49 · Sascha** — hunt report: 2 findings, both change, 1 blocker, notes on FXNEPE | read as a diff: internal/cli/workers_autostart.go (whole file, for callers of the hunks) and workers_autostart_test.go since 96b7337f4; nothing new to read whole | not checked: no systemd older than 257 here, so the old systemd-run path rests on upstream source; v250/v251 not looked at; tests not run
- **2026-12-31 00:49 · Sascha** — bughunt: done at 8d64d8453 - fix check, 2 findings (2 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/FXNEPE.md core/release/notes/NDA9F2.md docs/COMMANDS.md internal/cli/workers_autostart.go internal/cli/workers_autostart_test.go internal/cli/workers_pair.go internal/cli/workers_pair_test.go
- **2026-12-31 00:49 · Sascha** — testing: class: probe relies on a newer systemd-run; example: Invalid environment block on v249; fix: values over stdin to sh, nothing version dependent; unit dir from the manager's UnitPath rides along
- **2026-12-31 00:50 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
