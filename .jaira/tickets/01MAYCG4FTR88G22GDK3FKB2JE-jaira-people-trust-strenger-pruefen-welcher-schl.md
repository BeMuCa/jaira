---
id: 01MAYCG4FTR88G22GDK3FKB2JE
title: "jaira people trust: strenger pruefen, welcher Schluessel als eigener Computer bestaetigt wird"
status: critique
ready: true
creator: alex
assignee: alex
goal: "Als eigenen Computer bestaetigt jaira nur, was die Person ausdruecklich so nennt."
context: |-
  'jaira people trust <name> <fingerprint>' (core/inbox/trust.go, Confirm) unterscheidet zwischen dem Schluessel einer anderen Person und dem eines weiteren eigenen Computers. Diese Unterscheidung soll strenger werden.
  Einzelheiten kennt der Teamlead; sie stehen nicht hier.
definition-of-done: Den Schluessel eines eigenen Computers bestaetigt die Person mit einem eigenen Schalter; ohne ihn wird nie einer als eigener aufgenommen oder unterschrieben; Test
tags:
  - core
blocked-by: []
related:
  - 01MAS4JM1N0HVYHB4WJKSA3BER
commits: []
created-at: 2026-12-28T13:12:38Z
updated-at: 2026-12-28T13:53:27Z
claimed-by: NVV6MG-2921815
claimed-at: 2026-12-28T13:13:39Z
updated-by: alex
outcome-what: "jaira people trust hat den Schalter --own fuer einen weiteren eigenen Computer; ohne ihn wird ein Schluessel nur als der einer anderen Person bestaetigt. Passt der Schalter nicht zur Zeile, wird mit Exit 3 abgelehnt und nichts gemerkt. Vor der Unterschrift steht, wen man bestaetigt. Schluessel, die schon als eigene gelten, stehen einmal in der Inbox."
outcome-why: "Als eigenen Computer bestaetigt jaira nur, was die Person ausdruecklich so nennt."
outcome-resolves: "Alle fuenf Punkte. Geprueft: gleichzeitige Schreiber (Verzeichnis unter Sperre), Fehlerwege (Ablehnung vor jedem Schreiben, Eintrag vor dem Verzeichnis), ungewoehnliche Namen, Rechte."
executed-by: opus-5-6 medium
review-summary: none
review-gaps: none
test-verdict: "pass: at ce833c375 core/inbox, remote, identity, people, release, wintrap, shipped-version green (RC=0); core/refsync 196 of 196 in four parts; internal/cli tests for people, messages, inbox, workers, whoami green; go vet clean. DoD 1-5 verified in the tree. Binary on scratch clones: own line without --own exit 3, --own on another line exit 3, nothing recorded; remote gone exit 1 and says so; two confirmations at once both land. Whole suite left to CI."
hunt-verdict: "fail: bughunt at ce833c375, 3 change: a known line without a key, a key taken back, a key listed twice"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# jaira people trust: strenger pruefen, welcher Schluessel als eigener Computer bestaetigt wird

## Definition of Done

- [x] Den Schluessel eines eigenen Computers bestaetigt die Person mit einem eigenen Schalter; ohne ihn wird nie einer als eigener aufgenommen oder unterschrieben; Test
  proof: core/inbox/trust.go Confirm(own); TestAnOwnComputerTakesTheSwitchAndTheOwnLine
- [x] Ob eine Zeile die eigene ist, entscheidet dieser Computer aus dem, was er selbst weiss, nicht aus dem, was andere in die Liste schreiben koennen; Test
  proof: core/inbox/trust.go owned, core/identity/identity.go Held; TestAnOwnComputerTakesTheSwitchAndTheOwnLine, TestHeldIsWhatThisComputerKnowsItself
- [x] Die Ausgabe sagt vor der Unterschrift klar, wen man bestaetigt: eine andere Person oder einen eigenen Computer
  proof: internal/cli/people.go newPeopleTrustCmd (before-Aufruf in Confirm); TestPeopleTrustSaysWhomItConfirms
- [x] Alle Stellen, die fragen, ob eine Zeile die eigene ist, sind durchgesehen; Schluessel, die schon als eigene gelten, werden einmal gezeigt, damit die Person sie pruefen kann
  proof: roster, Confirm, Send, Receive, MyKeys, Chats durchgesehen; core/inbox/trust.go unshown; TestKeysThatCountAsOwnAreShownOnce
- [x] core/release/notes/<ID>.md sagt, was zu tun ist
  proof: core/release/notes/FKB2JE.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 13:16 · alex** — Design: der Schalter --own und die eigene Zeile muessen zusammenpassen, sonst wird abgelehnt und nichts gemerkt. Eigene Zeile = ein Name, den dieser Computer selbst haelt (gewaehlter Name, git, Alias-Datei, JAIRA_USER), fuehrt dorthin; die id zaehlt dafuer nicht mehr. Kopien eigener Nachrichten gehen nur noch an Schluessel aus dem eigenen Verzeichnis.
- **2026-12-28 13:34 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 13:34 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 13:35 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 13:35 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 13:39 · alex** — waiting: bug hunt (subagent) since 13:39
- **2026-12-28 13:40 · alex** — bughunt: change: blocker: core/inbox/trust.go:421 (unshown), also core/release/notes/FKB2JE.md:2 and trust.go:265-275, 355-357 - class: the described way to take a key out of the own computers must cover everything jaira keeps about that key, hold afterwards, and name the key the way the file does; ran: package test in core/inbox; details: ~/.cache/jaira-security/FKB2JE-hunt.md (local), H1
- **2026-12-28 13:40 · alex** — bughunt: change: blocker: core/inbox/trust.go:353-357 (owned) - class: the check whether a line is the own one must also use what the record knows about a name without a key (definition of done, item 2); ran: package test in core/inbox; details: ~/.cache/jaira-security/FKB2JE-hunt.md (local), H2
- **2026-12-28 13:40 · alex** — bughunt: change: blocker: core/inbox/trust.go:391-394 (roster.mine), used in control.go:40 - class: keys collected over several own lines are not made unique; example: with a second own line through ~/.jaira/identity and the same other computer on both, MyKeys returns it twice, so 'jaira worker allow' and the overview would list it and its workers twice and '--on <name>' would be refused as two computers; before, only one line was read; narrow case; ran: package test in core/inbox (2 instead of 1), the effects in core/remote: read
- **2026-12-28 13:40 · alex** — hunt report: 3 findings, all change, notes on FKB2JE | read whole: core/inbox trust, box, chat, control, keys; core/identity/identity.go; core/people; internal/cli people and workers_overview; as a diff or in part: core/inbox/inbox.go and envelope.go, core/remote, core/refsync/refsync.go, internal/cli/workers_remote.go, docs, tests, role text | not checked: the command line end to end with two real clones, Windows; the hunter saw the ticket text before reading the skill, so the hunt was not fully blind
- **2026-12-28 13:41 · alex** — bughunt: done at ce833c375 - 3 findings (3 change, 0 pre-existing) in 6 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/identity/held_test.go core/identity/identity.go core/inbox/box.go core/inbox/box_test.go core/inbox/chat.go core/inbox/control.go core/inbox/ownline_test.go core/inbox/trust.go core/inbox/trustmodel_test.go core/refsync/refsync.go core/release/notes/FKB2JE.md core/remote/remote.go core/remote/remote_test.go core/role/builtin/jaira-teamlead/SKILL.md core/shipped/shipped.sha256 docs/COMMANDS.md docs/adr/0080-sync-messages-are-encrypted-and-signed.md docs/adr/0081-sync-workers-on-another-computer-over-signed-commands.md internal/cli/msg_test.go internal/cli/people.go internal/cli/workers_overview.go internal/cli/workers_remote.go
- **2026-12-28 13:46 · alex** — Runde nach der Jagd: owned liest auch Namen, die ohne Schluessel gemerkt sind; r.mine ohne Doppelte; neu 'jaira people distrust <fingerprint>' statt Handarbeit an der Datei, weil ein Schluessel an vier Stellen steht (mine, names, Liste, worker allow). Es gilt je Klon und Rechner.
- **2026-12-28 13:46 · alex** — waiting: affected tests in the queue since 13:46
- **2026-12-28 13:53 · alex** — decision (teamlead 2026-12-28): eine Jagd, ein frisches Review, keine Politur ausser bei einem Blocker; die ganze Suite laeuft in der CI.
- **2026-12-28 13:53 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
