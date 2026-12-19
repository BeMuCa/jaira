---
id: 01MA7ACXEVDRRCBPPACJ0HX4Q1
title: Web PWA and background service install
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: "The board installs as an app and can run as a background service so it is always at localhost:4747."
context: |-
  Kanzo ships a PWA (manifest, icon, service worker) and a service installer (~/projects/kanzo/src/service.rs: launchd plist, systemd user unit, Windows scheduled task); read it for behaviour only, it is AGPL. Decisions D11, D12: manifest + icons from icon/ + minimal service worker (offline shell not required); jaira web --install-service and --uninstall-service for systemd user unit, launchd agent and schtasks; jaira self upgrade restarts the service. Only loopback, port 4747 unless --port.

  Part of the web-board epic: one Kanzo-style web board with drag and drop and every TUI feature, replacing the epic-only `jaira web`. Full design, decisions D1-D13 and API list: docs/superpowers/specs/2026-12-19-web-board-design.md (written by ticket HQD6AT; until it is merged read that ticket's context). Kanzo is AGPL-3.0, jaira is MIT: re-create the look from ~/projects/kanzo/docs/img screenshots, copy no Kanzo code or CSS. Add core/release/notes/<this ticket handle>.md for every change a user can notice.
definition-of-done: "The web app serves a manifest, icons and a minimal service worker and passes the browser's install criteria (installable, opens in its own window)"
tags:
  - web
blocked-by:
  - 01MA7A9ACFNYZQ75VJNHHQD6AT
related: []
commits: []
created-at: 2026-12-19T14:13:23Z
updated-at: 2026-12-19T18:38:17Z
updated-by: Kinan
claimed-by: DZQ75T-3267799
claimed-at: 2026-12-19T18:11:37Z
outcome-what: "The board is installable as a PWA (manifest.json, 192/512/180 icons padded from icon/jAIra.png, a worker with no fetch handler, an 'Install app' sidebar item on beforeinstallprompt; dist rebuilt) and 'jaira web --install-service/--uninstall-service' install a systemd user unit, launchd agent or Task Scheduler task (new core/service package, renderers + Manager with a fake runner); 'jaira self upgrade' restarts an installed service, confirms via /api/hello and only warns on failure, JSON gains service_restarted; README section and release note added."
outcome-why: "So the board is a window of its own and always at 127.0.0.1:4747 without a terminal, and an upgrade does not leave the old binary running in the background."
outcome-resolves: "DoD 1-8 (install files, install/uninstall per OS on a fake home and fake runner, hostile-path rendering, refusals, rollback on failure, no fetch handler, self-upgrade restart); items 9-12 'seen by a person' stay open. Checked: concurrency (files written temp+rename; install does not lock, two installs race only on the manager), error paths (every failed step rolls back, restart failures warn), unusual input (spaces, quotes, %, $, &, <, control chars refused, port range), permissions (user-level only, loopback, no admin)."
review-summary: none
round: 3
back-from: optimize
back-by: lane
back-count: 1
review-gaps: "sent back: serviceExecutable re-implements milestone.SameFile (core/milestone/write.go:322); jairaWebAnswers forwards only (inline at web.go:242); firstErr has one caller with closures (plain ifs); service.Supported only called by Validate (fold in). Left: stateDir/configHome fallbacks (used by tests), public/ vs dist/ PNG copies (dist is committed build output), double Validate (critique kept it)"
---

# Web PWA and background service install

## Definition of Done

- [x] The web app serves a manifest, icons and a minimal service worker and passes the browser's install criteria (installable, opens in its own window)
  proof: core/web/ui/public/manifest.json + sw.js + icons, linked in index.html; TestServesInstallFiles (core/web/web_test.go); browser check is item 9
- [x] jaira web --install-service writes and enables a systemd user unit on Linux, a launchd agent on macOS and a scheduled task on Windows, running jaira web --no-open on the chosen port; --uninstall-service removes it; the paths are tested with a fake home
  proof: TestInstallEachOS, TestUninstall (core/service/service_test.go), TestWebInstallAndUninstallService (internal/cli/web_service_test.go)
- [x] jaira self upgrade restarts an installed service; README has a section on both; go test ./... -race green; release note line added
  proof: TestSelfUpgradeRestartsAnInstalledService (internal/cli/web_service_test.go); README.md 'Install as an app and run in the background'; core/release/notes/0HX4Q1.md; go test -race ./... green
- [x] the service file renderers (systemd unit, launchd plist, Task Scheduler XML) quote an executable path and PATH with spaces, quotes, %, & and < correctly; one table test per OS over those inputs
  proof: TestUnitQuotesExecutableAndEnvironment, TestPlistRoundTripsHostileStrings, TestTaskXMLQuotesTheCommandLine (core/service/service_test.go)
- [x] --install-service refuses --port 0 and an OS other than linux, darwin and windows with a clear message; --install-service and --uninstall-service together are refused
  proof: TestWebServiceRefusals (internal/cli/web_service_test.go); Spec.Validate core/service/service.go
- [x] a failed enable/bootstrap/schtasks create leaves no service file behind and exits non-zero; --uninstall-service with nothing installed says so and exits 0
  proof: TestFailedInstallLeavesNoFile, TestUninstall (core/service/service_test.go); TestWebInstallServiceFailureLeavesNothing
- [x] the service worker never intercepts /api/ (no fetch handler, or one that returns without respondWith): live events and writes behave as without it
  proof: core/web/ui/public/sw.js has no fetch handler; TestServesInstallFiles asserts it
- [x] self upgrade restarts the service only when one is installed, confirms it through /api/hello (new pid, new version), and only warns - exit 0 - when the restart fails; tested with a fake runner
  proof: TestSelfUpgradeRestartsAnInstalledService, TestSelfUpgradeWarnsWhenTheServiceDoesNotComeBack, TestSelfUpgradeLeavesNoServiceAlone; restartService in internal/cli/web_service.go
- [ ] seen by a person: Chrome or Edge on 127.0.0.1:4747 offers Install, and the installed app opens in its own window with the jAIra icon
- [ ] seen by a person: Linux - jaira web --install-service, log out and in, board answers at 127.0.0.1:4747; jaira self upgrade restarts it
- [ ] seen by a person: macOS - jaira web --install-service, log out and in, board answers at 127.0.0.1:4747; jaira self upgrade restarts it
- [ ] seen by a person: Windows - jaira web --install-service, sign out and in, board answers at 127.0.0.1:4747 with no console window; jaira self upgrade restarts it

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] generate core/web/ui/public/icon-192.png, icon-512.png and apple-touch-icon.png (180) from icon/jAIra.png, padded to square on transparent, with a throwaway Go program in docker; commit the PNGs only
- [x] add core/web/ui/public/manifest.json (name jAIra, short_name jaira, id and start_url '/', display standalone, theme/background colours from styles.css tokens, the 192 and 512 icons)
- [x] add core/web/ui/public/sw.js: install -> skipWaiting, activate -> clients.claim, no fetch handler; comment why
- [x] index.html: link manifest, icon and apple-touch-icon instead of data:, theme-color meta; register /sw.js from app/main.ts when navigator.serviceWorker exists
- [x] sidebar: 'Install app' item shown on beforeinstallprompt, hidden after appinstalled (spec Sidebar line)
- [x] npm run build, check dist holds manifest.json, sw.js and icons; Go test that the hub serves /manifest.json (application/json), /sw.js (javascript) and an icon through the loopback guard
- [x] new core/service package (or internal/cli/web_service.go if small): pure renderers unit(exe, port, path), plist(label, exe, port, path, log), taskXML(user, exe, port) with UTF-16 BOM; paths per OS from a home dir argument; command runner as a package var
- [x] table tests for the renderers with hostile paths (spaces, quotes, %, &, <), and install/uninstall tests on a fake home for goos linux/darwin/windows with the fake runner recording commands
- [x] install: resolve executable (LookPath jaira if SameFile as os.Executable, else os.Executable), write file via temp+rename, run enable/bootstrap/create then restart; on a failed command remove the file and return the error
- [x] uninstall: stop+disable/bootout/End+Delete ignoring 'not loaded', remove the file, daemon-reload; nothing installed -> message, exit 0
- [x] wire --install-service / --uninstall-service on 'jaira web' (mutually exclusive, refuse --port 0 and unsupported OS); after install poll /api/hello up to 5s and print the URL, log path, and on Linux the loginctl enable-linger hint
- [x] self upgrade: after selfupdate.Replace (both upgrade and downgrade, text and --json), call service.Restart when installed; poll /api/hello for a new pid and version; warn on stderr otherwise; add 'service_restarted' to the JSON payload; test with fake runner
- [x] update 'jaira web' Long help; README section 'Install as an app and run in the background' (PWA install, the three OSes, linger, PATH/SSH agent note, brew/go install re-run install-service)
- [x] core/release/notes/0HX4Q1.md: one line each for the PWA install, --install-service/--uninstall-service, and self upgrade restarting the service
- [x] docker go test ./... -race and go vet; npm test in core/web/ui; tick machine DoD items with proofs, leave the 'seen by a person' items open

## Progress
- **2026-12-19 18:11 · Kinan** — decision (person, 2026-12-19): branch feat/0hx4q1 starts from feat/4zwkcm, so it builds on that unaccepted ticket's code; if that ticket is sent back, rebase this branch.
- **2026-12-19 18:14 · Kinan** — pre-process findings (why the plan looks like this):
- The app icon is icon/jAIra.png at the repo root (311x286, not square), not core/web/ui/icon. Chrome's install check wants a 192px and a 512px icon, so the plan pads it to square and scales it once into core/web/ui/public/ (Vite copies public/ into dist verbatim, so the CI rebuild-and-diff stays stable). No ImageMagick or PIL on the host: use a throwaway Go program in docker (image/png + image/draw, or x/image/draw if go.mod already has it); do not commit the generator.
- Service worker without a fetch handler: a handler would sit in front of /api/events (SSE) and every write. Offline shell is not required (D11). Current Chrome no longer needs a fetch handler to be installable; if the person's Chrome still refuses, add an empty handler that never calls respondWith.
- manifest.json, not manifest.webmanifest: Go's mime table has no .webmanifest, and .json needs no AddExtensionType.
- self upgrade: internal/cli/self.go calls selfupdate.Replace(target,...) with target = EvalSymlinks(os.Executable()). Unix renames the new file over the old (the running service keeps the old inode until restarted); Windows renames the running exe to .old-<pid> (core/selfupdate/replace_windows.go). So a running service keeps the old version until restarted on every OS. Restart after Replace: linux 'systemctl --user try-restart jaira-web.service'; macOS 'launchctl kickstart -k gui/<uid>/<label>'; Windows 'schtasks /End /TN <task>' then 'schtasks /Run /TN <task>'. Only when the unit file / plist / task exists. Confirm by polling /api/hello until pid changes and version equals the new one; otherwise a warning, exit stays 0 (binary was replaced).
- self upgrade refuses Homebrew and go-install binaries (core/selfupdate/install.go Detect), so those never restart through it. README tells them to re-run 'jaira web --install-service' after brew upgrade / go install; install always restarts.
- Executable path in the unit: os.Executable is resolved on Linux (/proc/self/exe), which for linuxbrew is a versioned Cellar path that brew upgrade deletes. Prefer exec.LookPath("jaira") when it is the same file (os.SameFile), else os.Executable.
- Service has no start repo: it runs in the home dir, so its log is ~/.jaira/web.log (webLogPath with empty stateDir) and it serves project.Load(). A later 'jaira web' in a repo already adds the repo to a running server (reuseOrFail) - nothing new needed.
- Background env: systemd user units and launchd agents get a thin PATH. Write the install-time PATH into the unit/plist so git is found. SSH agent may be missing under systemd --user: a failed fetch/push is already logged and shown in the page's sync state, README says so. Not data loss.
- Kanzo src/service.rs read for behaviour only (systemd Restart=on-failure + WantedBy=default.target, launchd RunAtLoad/KeepAlive bootstrap/bootout, Task Scheduler XML with LogonTrigger + InteractiveToken started through 'conhost.exe --headless' so no console window, UTF-16 XML). Write our own text; copy nothing.
- **2026-12-19 18:19 · Kinan** — icons: icon/jAIra.png is an opaque radial gradient, so padding on transparent would show a grey rectangle; generator (scratchpad, not committed) pads to square by replicating edge pixels, then 4x4 supersampled bilinear. Added '*.png binary' to .gitattributes: 'core/web/ui/** text eol=lf' would otherwise treat PNGs as text (PNG signature has CR LF). Vite rewrites index.html hrefs to ./ (base './'); manifest start_url stays '/'. Plan steps 1-6 done, dist rebuilt.
- **2026-12-19 18:27 · Kinan** — Not done / to look at: (1) task XML passes a % in the exe path through unchanged - Task Scheduler's handling of %VAR% in Arguments is unverified, a Windows person should try a path with one. (2) darwin reinstall: if bootstrap of the new plist fails the old plist file is restored but not re-bootstrapped (the agent stays booted out until the next login). (3) windows: a failed /Run deletes the task only when none existed before; /Create /F has already replaced an old definition. (4) PNG signature has CR LF so .gitattributes now marks core/web/ui/**/*.png binary. (5) tests never reach the real manager: internal/cli TestMain swaps serviceRunner, testhome unsets XDG_CONFIG_HOME.
- **2026-12-19 18:29 · Kinan** — critique round 1: (1) core/service/service.go writeFileAtomic duplicates ticket.WriteAtomic (core/ticket/store.go:1856), which exists so nobody writes a second copy and also fsyncs, follows symlinks and retries rename on Windows - replace with MkdirAll + ticket.WriteAtomic. (2) Manager.stateDir is Home/.jaira, but webLogPath (internal/cli/web.go:221) honours JAIRA_HOME and installService passes JAIRA_HOME to the service - add Manager.StateDir, filled in serviceManager from filepath.Dir(webLogPath("")). (3) Manager.Restart returns (bool, error) and calls Installed() again; restartService already checked Installed() and drops the bool - Restart returns error only. Left alone, per the 18:27 note: darwin re-bootstrap after a failed reinstall, Windows /Create /F replacing an old definition, % in the task path. Port() regex over three formats, the double Validate (CLI for the exit code, Install for safety) and the PWA side (no fetch handler, install.svelte.ts) are fine as they are.
- **2026-12-19 18:31 · Kinan** — Critique round 1 applied: writeFileAtomic now MkdirAll + ticket.WriteAtomic; Manager.StateDir field (serviceManager sets filepath.Dir(webLogPath("")), empty falls back to Home/.jaira); Restart returns error only, caller checks Installed.
- **2026-12-19 18:32 · Kinan** — critique round 2: the three round-1 findings (18:29 note) are resolved in 3dca84d2 - core/service/service.go writeFileAtomic is MkdirAll + ticket.WriteAtomic (still chmods 0644, fsyncs); Manager.StateDir filled from filepath.Dir(webLogPath("")) in internal/cli/web_service.go serviceManager, test TestServiceManagerStateDirFollowsJairaHome; Restart returns error only and restartService checks Installed first. Nothing new; the 18:27 open points stay as let stand in round 1.
- **2026-12-19 18:33 · Kinan** — optimize round: four cleanups, none changes behaviour. (1) Duplication: internal/cli/web_service.go serviceExecutable stats both paths and calls os.SameFile by hand; core/milestone/write.go:322 milestone.SameFile(a, b string) bool does exactly that and internal/cli already imports core/milestone (archive.go, fetch.go) - call it. (2) Fluff: internal/cli/web.go jairaWebAnswers is now a one-line forwarder to webHello with one caller (web.go:242 reuseOrFail) - inline '_, ok := webHello(port)' there and delete it. (3) Fluff: core/service/service.go firstErr has one caller (Install, linux branch) that wraps three m.sh calls in closures - write them as three plain if-err steps and delete firstErr. (4) Fluff: core/service/service.go Supported is exported but only Validate calls it - fold the goos check into Validate. Left alone: Manager.stateDir/configHome fallbacks (tests build Managers without StateDir/ConfigHome), the duplicated PNGs in public/ and dist/ (dist is the committed build output), the double Validate (critique kept it).
- **2026-12-19 18:38 · Kinan** — optimize send-back applied: serviceExecutable uses milestone.SameFile, jairaWebAnswers inlined, firstErr replaced by nested ifs, service.Supported folded into Validate. fmt/vet/test -race green.
