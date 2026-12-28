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
updated-at: 2026-12-28T13:34:51Z
claimed-by: NVV6MG-2921815
claimed-at: 2026-12-28T13:13:39Z
updated-by: alex
outcome-what: "jaira people trust hat den Schalter --own fuer einen weiteren eigenen Computer; ohne ihn wird ein Schluessel nur als der einer anderen Person bestaetigt. Passt der Schalter nicht zur Zeile, wird mit Exit 3 abgelehnt und nichts gemerkt. Vor der Unterschrift steht, wen man bestaetigt. Schluessel, die schon als eigene gelten, stehen einmal in der Inbox."
outcome-why: "Als eigenen Computer bestaetigt jaira nur, was die Person ausdruecklich so nennt."
outcome-resolves: "Alle fuenf Punkte. Geprueft: gleichzeitige Schreiber (Verzeichnis unter Sperre), Fehlerwege (Ablehnung vor jedem Schreiben, Eintrag vor dem Verzeichnis), ungewoehnliche Namen, Rechte."
executed-by: opus-5-6 medium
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
