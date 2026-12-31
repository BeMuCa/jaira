---
id: 01MB3S6NBWHDVH97S053FXNEPE
title: "worker setup: listen startet nach dem Anmelden von selbst (systemd --user)"
status: optimize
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
updated-at: 2026-12-31T00:34:27Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-31T00:00:37Z"
claimed-by: NVV6MG-798977
claimed-at: 2026-12-31T00:00:52Z
executed-by: sonnet-5-6 medium
outcome-what: "'jaira worker setup --autostart' writes, enables and starts a systemd --user service for 'worker listen'; KillMode=process, OOMPolicy=continue; the shell's PATH/JAIRA_*/GIT_SSH*/Claude variables go into the unit; a ls-remote in the service environment must pass first"
outcome-why: "listen had to run in an open terminal; the removed NDA9F2 version killed all workers on restart and lost name, branch prefix and ssh agent"
outcome-resolves: "DoD 1-3 by tests; DoD 4 is the person's on a real box (also: ssh after a new login, a shared ControlMaster could make the probe pass falsely; checked: concurrency via the listen lock, error paths, line breaks and quoting, unit file 0600)"
review-summary: none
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
