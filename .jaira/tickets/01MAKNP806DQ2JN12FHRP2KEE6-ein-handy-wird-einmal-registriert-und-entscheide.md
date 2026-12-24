---
id: 01MAKNP806DQ2JN12FHRP2KEE6
title: Ein Handy wird einmal registriert und entscheidet in allen Projekten von jaira web
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: Eine Person registriert ihr Handy einmal und entsperrt mit einem Face ID alle Projekte desselben Rechners.
context: |-
  Heute gehoert ein registriertes Handy zu einem Repo: die Ablage liegt unter dem Zustand des Repos (phonesOf in internal/cli/web_phone.go). Zeigt jaira web mehrere Projekte (Ticket davor), muesste man sich je Projekt neu registrieren und entsperren.
  Entschieden von Alex am 2026-12-24: ein Face ID fuer alle Projekte; eigenes Ticket, weil es die Sicherheit betrifft.
  Regeln aus KZ1CGZ bleiben: Einmalcode nur am Terminal, Sitzung 12 Stunden, jede Entscheidung unterschrieben, gilt einmal und nur fuer das Ticket wie angezeigt, das Cockpit prueft noch einmal. Siehe core/phone und docs/PHONE.md.
  Falle: gilt eine Unterschrift in allen Projekten, muss das Projekt mit unterschrieben sein, sonst liesse sich eine Entscheidung in ein anderes Projekt tragen.
  Auf dem Server ist schon ein iPhone fuer ein Projekt registriert: es soll ohne neue Registrierung weiter gehen.
definition-of-done: "Ein Code, eine Registrierung, eine Entsperrung: danach lassen sich Entscheidungen und Bitten in jedem Projekt desselben jaira web unterschreiben; Test mit zwei Projekten"
tags:
  - web
blocked-by: []
related: []
follows: 01MAKNP3FGBRC45JF4BTP0HR0G
commits: []
created-at: 2026-12-24T09:21:36Z
updated-at: 2026-12-24T12:30:10Z
updated-by: Sascha
claimed-by: NVV6MG-2594005
claimed-at: 2026-12-24T12:01:08Z
outcome-what: "Handys und Einmalcode liegen einmal je Rechner (~/.jaira/phone), die Schlange je Projekt unter dessen key; jede Unterschrift nennt das Projekt; alte Registrierungen je Projekt werden uebernommen; die Seite haelt eine Sitzung fuer alle Projekte; ein Handy, das waehrend der Pruefung entfernt wird, entscheidet nicht mehr"
outcome-why: "Ein Handy war nur in dem Projekt bekannt, in dem es registriert wurde; mit mehreren Projekten auf einer Seite haette man sich je Projekt neu registriert und entsperrt"
outcome-resolves: "Ein Code, eine Registrierung, ein Face ID fuer alle Projekte; eine Entscheidung gilt nur im unterschriebenen Projekt; rm, Sperren und Ablauf gelten ueberall. Runde 2: alle vier Funde des Bughunts behoben, der zu Worktrees ohne Board im Haupt-Checkout als Kommentar richtiggestellt"
review-summary: "Phones moved from one list per project to one list for the computer (~/.jaira/phone). One code registers a phone, one Face ID opens a 12-hour session, and the browser keeps that one session for every project, so Lock and the expiry end it everywhere. Each press is now signed together with the project's key, and the page's server and the cockpit both check it, so a press for project A is refused in B even for the same ticket id. Decisions and asks wait in a queue per project under the same directory. Phones an older jaira registered per project are moved into the new list at first use and the old files deleted. 'phone rm' removes every phone of that name; the cockpit reads the list again after checking a ticket, so a phone removed meanwhile decides nothing. The merge of P0HR0G adds: a project that is slow to count stays usable and shows 'not counted' instead of an error or 0. Full review at 69edf6669."
review-gaps: |-
  note: edge: fix-now: core/phone/registry.go:135 (dirsIn) - a symlinked directory under ~/.jaira/repo, ~/.jaira/state or their boards is skipped without an error, because DirEntry.IsDir does not follow links; its phones.json is not taken over, 'phone ls' is empty and 'phone rm' says no such phone (reproduced); fix: decide with os.Stat, which follows links, return its error unless the target is missing, and add a test with a link
  note: limit: internal/cli/web_phone.go:32 (phonesOf) - where the main checkout has no .jaira, each worktree is a project with a queue of its own, as the page lists it and the comment says; if the main checkout gains or loses its board, what waits under the old key stays there
  note: limit: a decision no cockpit had taken before the update is not carried over; the release note says to press Execute again
test-verdict: "pass: core/phone, core/web und die Web- und Handy-Tests von internal/cli gruen bei 69edf6669 (core/phone auch mit -race), Seiten-Tests 86/86, dist passt; DoD 1-6 am Baum geprueft; Browser-Lauf mit virtuellem Authenticator ueber zwei Projekte; Fehlerweg: rm in einem schreibgeschuetzten Ordner endet mit 1 und das Handy bleibt gelistet; vier gleichzeitige Uebernahmen auf einer Kopie der echten Registrierung. Nicht gelaufen: volle Suite und Cockpit-Suite (laut Teamlead einmal fuer den ganzen Stapel), echtes iPhone, macOS, Windows"
hunt-verdict: "pass: bughunt done at 69edf6669, 1 change (edge: alte Ablage hinter einem Symlink wird uebersehen, Notiz fuer die Person), 0 pre-existing; Runde 1 behoben"
round: 3
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: every definition-of-done item is met by code and a passing test, no blocker; one small edge (symlinked state directory) goes back once as fix-now"
review-round: 2
review-verdict-gaps: |-
  note: edge: fix-now: core/phone/registry.go:135 (dirsIn) - a symlinked directory under ~/.jaira/repo, ~/.jaira/state or their boards is skipped without an error, because DirEntry.IsDir does not follow links; its phones.json is not taken over, 'phone ls' is empty and 'phone rm' says no such phone (reproduced); fix: decide with os.Stat, which follows links, return its error unless the target is missing, and add a test with a link
  note: limit: internal/cli/web_phone.go:32 (phonesOf) - where the main checkout has no .jaira, each worktree is a project with a queue of its own, as the page lists it and the comment says; if the main checkout gains or loses its board, what waits under the old key stays there
  note: limit: a decision no cockpit had taken before the update is not carried over; the release note says to press Execute again
review-check: |-
  Before you start: step 2 replaces the jaira you use, and step 4 moves your registered phones into the new list, where an older jaira no longer finds them. You need a phone and two projects, A and B, each with a ticket waiting for you.
  1. In this branch's checkout run: go build -o /tmp/jaira-p2kee6 ./cmd/jaira
  2. Stop a running 'jaira web', then run: install /tmp/jaira-p2kee6 ~/.local/bin/jaira
  3. Open a Claude Code session with the jaira cockpit in A and one in B.
  4. Run: jaira web phone ls. You see the phone you registered before. If the list is empty, run 'jaira web phone add iPhone' in any folder; you see a code.
  5. Run: jaira web --no-open --port 7420 --allow-host <machine>.<tailnet>.ts.net, and in a second terminal: tailscale serve --bg 7420
  6. On the phone open https://<machine>.<tailnet>.ts.net/waiting. With a code from step 4, type it, press Check code, then Register with Face ID.
  7. Press 'Unlock with Face ID to decide'. You see 'Open until ...'.
  8. Switch to B at the top. You see 'Open until ...' again, with no second Face ID.
  9. Press Execute on a ticket in A, then on one in B. Each page says what became of its own ticket, and only that project's cockpit carries it out.
  10. Press Lock in B, then switch to A. A shows the Unlock button too.
  11. Unlock again, then on the computer run: jaira web phone rm <name from step 4>. Within a minute the phone can only read, in A and in B.
  Without a phone: go test ./internal/cli -run 'TestOnePhoneDecidesInEveryProjectAndEachTimeInOne|TestAPhoneRegisteredForOneProjectGoesOn' ends with ok.
---

# Ein Handy wird einmal registriert und entscheidet in allen Projekten von jaira web

## Definition of Done

- [x] Ein Code, eine Registrierung, eine Entsperrung: danach lassen sich Entscheidungen und Bitten in jedem Projekt desselben jaira web unterschreiben; Test mit zwei Projekten
  proof: internal/cli/web_hub_test.go TestOnePhoneDecidesInEveryProjectAndEachTimeInOne; core/phone/registry_test.go TestOneSessionOpensEveryProjectAndEachSignatureOne
- [x] Die Unterschrift nennt das Projekt; eine Entscheidung oder Bitte aus Projekt A wird in Projekt B abgelehnt, auch bei gleicher Ticket-Id; Test
  proof: core/phone/verify.go open (Projekt im unterschriebenen Text); TestOnePhoneDecidesInEveryProjectAndEachTimeInOne (gleiche Ticket-Id in zwei Projekten, 409), TestOneSessionOpensEveryProjectAndEachSignatureOne (auch an der Seite vorbei in die Schlange gelegt)
- [x] Ein vorher je Projekt registriertes Handy geht nach dem Update weiter, ohne neue Registrierung; Test
  proof: core/phone/registry.go adopt; internal/cli/web_hub_test.go TestAPhoneRegisteredForOneProjectGoesOn; core/phone/registry_test.go TestPhonesOfEachProjectAreTakenOver
- [x] 'jaira web phone ls|rm' gelten fuer alle Projekte; ein entferntes Handy entscheidet nirgends mehr, offene Entscheidungen in jedem Projekt werden abgelehnt; Test
  proof: core/phone/registry.go Remove; core/phone/store.go Take (nach der Pruefung noch einmal); core/phone/registry_test.go TestAPhoneAndItsSessionEndInEveryProject, TestAPhoneRemovedDuringTheCheckDecidesNothing; TestOnePhoneDecidesInEveryProjectAndEachTimeInOne
- [x] 'Sperren' und Ablauf nach 12 Stunden gelten fuer alle Projekte zugleich; Test
  proof: core/web/ui/src/pages/waiting/model/passkey.ts store/lock, passkey.test.ts 'Lock ends the session another tab stored'; Ablauf: core/phone/registry_test.go TestAPhoneAndItsSessionEndInEveryProject '12 hours'
- [x] docs/PHONE.md und core/release/notes/<ID>.md sagen, dass ein Handy jetzt alle Projekte dieses Rechners entscheidet
  proof: docs/PHONE.md 'That is once for this computer', core/release/notes/P2KEE6.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/phone: Registry (Handys, Code) je Rechner, Store (Schlange) je Projekt, Projekt mit unterschrieben, Uebernahme alter Ablagen; Tests
- [x] internal/cli: phonesOf auf Rechner und Projekt, phone add|ls|rm ohne Board; Tests mit zwei Projekten
- [x] Seite: eine Sitzung fuer alle Projekte, Projekt in der Unterschrift, Texte; Tests und Build
- [x] docs, Hilfe, Release-Notes

## Progress
- **2026-12-24 10:40 · Sascha** — teamlead 2026-12-24, rules on this server: this branch is stacked on feat/p0hr0g, which is in its second round (four hunt findings, among them Lock and the place of the phones): read P0HR0G's notes first and merge feat/p0hr0g in again when it gets commits. Push to origin (the fork) after every commit, never to upstream; no pull request. Only tests of what the change touches (nice -n 10 go test -p 2, TMPDIR=$HOME/.cache/go-tmp); heavy runs only through 'heavy <command>', no full suite: it runs once for the whole stack. The live page is the user service jaira-web on port 7420 behind tailscale 443 with a registered iPhone in ~/.jaira/repo/competence-leader-*/phone: never write there, test the move of old registrations on a copy with a JAIRA_HOME of your own. Never install into ~/.local/bin.
- **2026-12-24 10:41 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 10:43 · Sascha** — Entscheidungen des Workers (offen fuer Widerspruch), nichts davon braucht eine Person: 1) Handys und Einmalcode liegen einmal je Rechner in ~/.jaira/phone; die Schlange (Entscheidungen, Bitten) bleibt je Projekt, neu unter ~/.jaira/phone/projects/<key>, derselbe key wie in der Adresse. So sind Ablage und unterschriebenes Projekt immer dasselbe. 2) Das Projekt steht im unterschriebenen Text vor dem Inhalt (jaira-decision-v2, ask, look), nicht als Feld je Art: eine Pruefstelle fuer alle drei. 3) Alte phones.json aller Projekte werden beim ersten Zugriff zusammengelegt und danach geloescht; eine unlesbare haelt das Entscheiden mit ihrem Pfad an, statt uebersprungen zu werden: sonst koennte ein entferntes Handy spaeter wiederkommen. 4) Derselbe Name aus zwei Projekten bleibt zweimal stehen, 'phone rm <name>' entfernt alle dieses Namens: ein verlorenes Handy darf nicht mit dem zweiten Schluessel weiter entscheiden. 5) Vor dem Update gesendete, noch nicht abgeholte Entscheidungen nennen kein Projekt und gelten nicht mehr; einmal neu druecken. 6) 'phone add|ls|rm' brauchen kein Board mehr als Startordner.
- **2026-12-24 11:17 · Sascha** — testing: TestHubOutlivesAProjectThatHangs (core/web/hub_test.go, aus P0HR0G) faellt auf diesem Server bei Last ueber 40 immer wieder: 50 ms Grenze fuer ein Projekt, das nicht haengt. Nicht von dieser Aenderung (hub.go hier nur ein Kommentar); gehoert in P0HR0G. TestWebServesTwoProjectsApart fiel einmal an der 10-s-Grenze derselben Liste und lief beim zweiten Mal durch.
- **2026-12-24 11:17 · Sascha** — waiting: bug hunt (subagent) and a browser run with a virtual authenticator since 11:17
- **2026-12-24 11:27 · Sascha** — bughunt: change: internal/cli/web_phone.go:37 (project.Board -> core/project/worktree.go:20) - class: the queue's name depends on whether the main checkout holds a .jaira at this moment, while the comment promises one queue for every worktree; example 1: a bare repository, or a main checkout on a branch without .jaira: worktrees w1 and w2 get w1-93aa7e and w2-f95b19, so what the page of w1 files is never taken by a cockpit open in w2, before this change both shared RepoStateDir()/phone; example 2: the main checkout switches to a branch without .jaira: the key of its worktrees changes and what waits under the old key is stranded until it switches back. Edge, not a blocker: nothing is carried out wrongly and the page says no cockpit is running; ran: scratch go test -overlay, two worktrees, main board moved away (keys differ, RepoStateDir equal)
- **2026-12-24 11:28 · Sascha** — bughunt: change: core/phone/registry.go:93 (perProject) - class: an older phones.json in a directory that cannot be listed is passed over silently, because fs.Glob drops I/O errors, though adopt's comment says one that cannot be read is an error; example: ~/.jaira/repo/x/phone without read permission (made by sudo, 0700 root): 'phone ls' and 'phone rm' do not know the phone and report no problem, and once the directory is readable again the phone is adopted and decides in every project. Edge, not a blocker; ran: scratch go test -overlay, chmod 000 on the phone directory (Phones() = [], nil error)
- **2026-12-24 11:28 · Sascha** — bughunt: pre-existing: core/phone/store.go:171 (Take) - class: the list of phones is read before the decision is taken and before check, which runs git and may take seconds, and is not read again; TakeAsk in core/phone/ask.go:107 reads it before waiting for the lock too; example: 'jaira web phone rm iPhone' succeeds while check runs, and the decision of the removed phone is still handed to the cockpit; blame: 061a8fb4a (KZ1CGZ, before the ticket), this change only added the project argument; ran: scratch go test -overlay, Remove inside check (Take returns the decision)
- **2026-12-24 11:28 · Sascha** — bughunt: pre-existing: core/phone/store.go:71 (onFile) - class: filepath.Glob over a path holding the user's home reads [ * ? \ in it as a pattern; hits decisions and asks alike; example: JAIRA_HOME=/x/[home]: a decision is accepted, never listed, never taken, and a second one about the same ticket is accepted too; perProject in registry.go avoids exactly this; blame: 061a8fb4a and 388d25f58 (before the ticket), the old path held the same home; ran: scratch go test -overlay with home '[home]' (Submit ok, Take nil)
- **2026-12-24 11:28 · Sascha** — hunt report: 4 findings, 2 of them change (both edges, no blocker), all as notes on P2KEE6 | read whole: core/phone, core/web hub.go phone.go key.go, internal/cli web.go web_phone.go web_source.go, waiting page model, PhoneBar and WaitingPage; core/web/web.go up to the guard; README, docs/COMMANDS.md and the older test files as a diff only; dist not read | not checked: the page in a real browser with a passkey, whether dist is what the sources build, Windows and macOS (path case in the project key). Not fully blind: 'jaira show' was run by mistake together with loading the role, so goal, context, outcome and notes were seen before the code
- **2026-12-24 11:28 · Sascha** — bughunt: done at 1d46e18aa - 4 findings (2 change, 2 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/phone/ask.go core/phone/phone_test.go core/phone/phonetest/phonetest.go core/phone/registry.go core/phone/registry_test.go core/phone/store.go core/phone/verify.go core/release/notes/P0HR0G.md core/release/notes/P2KEE6.md core/web/hub.go core/web/hub_test.go core/web/ui/dist/assets/index-DiVMc7Ih.js core/web/ui/dist/index.html core/web/ui/src/pages/waiting/model/ask.test.ts core/web/ui/src/pages/waiting/model/passkey.test.ts core/web/ui/src/pages/waiting/model/passkey.ts core/web/ui/src/pages/waiting/ui/PhoneBar.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte core/web/web_test.go docs/COMMANDS.md docs/PHONE.md internal/cli/web.go internal/cli/web_hub_test.go internal/cli/web_phone.go internal/cli/web_phone_test.go
- **2026-12-24 11:30 · Sascha** — testing: class: das Entfernen eines Handys gilt nicht fuer das, was gerade geprueft oder uebergeben wird; example: Fund des Bughunts zu store.go Take und ask.go TakeAsk (vorbestehend, aber DoD 4 dieses Tickets); fix: Handys nach der Pruefung noch einmal lesen, bzw. unter der Sperre. In derselben Runde: onFile ohne filepath.Glob, perProject meldet einen nicht lesbaren Ordner, und der Kommentar an phonesOf verspricht nur noch, was stimmt (Worktrees ohne Board im Haupt-Checkout sind auf der Seite eigene Projekte).
- **2026-12-24 11:38 · Sascha** — Browser-Lauf (Headless-Chromium mit virtuellem Authenticator, HTTPS-Proxy, zwei Wegwerf-Projekte, eigenes JAIRA_HOME): einmal registriert und entsperrt in tool, shop ohne zweites Face ID offen, in beiden Execute, jedes Cockpit bekommt nur seine Entscheidung, Lock in tool sperrt shop. Kopie der echten iPhone-Registrierung: nach dem Update ohne neue Registrierung gelistet, vier gleichzeitige Aufrufe, Original unberuehrt.
- **2026-12-24 11:38 · Sascha** — waiting: affected Go tests after the fix, server load above 100 since 11:38
- **2026-12-24 11:49 · Sascha** — waiting: bug hunt round 2 (subagent) and affected Go tests since 11:49
- **2026-12-24 11:52 · Sascha** — bughunt: change: core/phone/registry.go:135 (dirsIn) - class: a directory of ~/.jaira/repo, ~/.jaira/state or their boards that is a symlink is passed over silently, because DirEntry.IsDir does not follow links, though perProject's comment says a place that may hold phones is never missed; example: ~/.jaira/repo/x moved to another disk and linked back: its older phones.json is not adopted, 'phone ls' is empty with no error, 'phone rm iPhone' says no such phone, and once the link is a real directory again the phone is adopted and decides in every project. At 1d46e18aa both were still found (fs.Glob follows links). Edge, not a blocker: jaira makes no such link itself; ran: scratch go test -overlay, repo/x and state/x/boards/b linked (0 phones, nil error; 1 phone each with the old registry.go)
- **2026-12-24 11:52 · Sascha** — hunt report: 1 finding, change, an edge and no blocker, as a note on P2KEE6 | nothing read as a first hunt; read as a diff since 1d46e18aa, with the files around it: core/phone ask.go registry.go store.go and tests, core/web hub.go and test, internal/cli web_phone.go and web_hub_test.go, the project switcher (elsewhere.ts, ProjectSwitch.svelte); core/phone and the Hub tests of core/web pass with -race, dist is byte for byte what the sources build | not checked: the page in a real browser, Windows and macOS. Not fully blind: 'jaira show' was run by mistake together with loading the role, so goal, context, outcome and notes were seen before the code
- **2026-12-24 11:52 · Sascha** — bughunt: done at 69edf6669 - 1 finding (1 change, 0 pre-existing) in 4 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/phone/ask.go core/phone/phone_test.go core/phone/phonetest/phonetest.go core/phone/registry.go core/phone/registry_test.go core/phone/store.go core/phone/verify.go core/release/notes/P0HR0G.md core/release/notes/P2KEE6.md core/web/hub.go core/web/hub_test.go core/web/ui/dist/assets/index-DiVMc7Ih.js core/web/ui/dist/index.html core/web/ui/src/pages/waiting/model/ask.test.ts core/web/ui/src/pages/waiting/model/passkey.test.ts core/web/ui/src/pages/waiting/model/passkey.ts core/web/ui/src/pages/waiting/ui/PhoneBar.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte core/web/web_test.go docs/COMMANDS.md docs/PHONE.md internal/cli/web.go internal/cli/web_hub_test.go internal/cli/web_phone.go internal/cli/web_phone_test.go
- **2026-12-24 12:00 · Sascha** — waiting: review (fresh agent in its own tab) since 12:00
- **2026-12-24 12:23 · Sascha** — teamlead 2026-12-24, new rule for the queue: 'heavy' only for whole suites, landings and -race runs of whole packages. A run with at most 2 processes (go test -p 2 with -run, core/web, core/phone, page tests) goes directly with 'nice -n 10' while the load is below 10 (uptime); above that wait or use heavy. Take small runs that wait in heavy now out and start them directly.
- **2026-12-24 12:29 · Sascha** — review: checked at 69edf6669: go test core/phone, core/web, core/project and the web and phone tests of internal/cli pass, go vet is clean, 86 page tests pass; not run: a real phone, the rest of internal/cli
- **2026-12-24 12:29 · Sascha** — review: done at 69edf6669
- **2026-12-24 12:30 · Sascha** — review: fix-now: core/phone/registry.go:135 (dirsIn) - class: a symlinked state directory is skipped silently; example: ~/.jaira/repo/x linked to another disk, its older phones.json is not taken over; fix: os.Stat instead of DirEntry.IsDir, its error returned unless the target is missing, and a test with a link
