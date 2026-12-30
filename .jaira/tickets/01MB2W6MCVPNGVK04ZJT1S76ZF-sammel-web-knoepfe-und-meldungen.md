---
id: 01MB2W6MCVPNGVK04ZJT1S76ZF
title: "Sammel: Web - Knoepfe und Meldungen"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Die Web-Tafel sagt klar, was passiert, und was nicht geklappt hat."
context: |
  Zusammengelegt am 2026-12-30 auf Wunsch der Person: was zusammen gemacht werden kann, wird zusammen gemacht (ein Worker, ein Review, ein PR).
  Jeder Teil unten war ein eigenes Ticket; die Punkte der Checkliste tragen seine Nummer.

  ## P262QR - Web: dieselben klaren Knoepfe in der Sprache der Person
  Ziel: Im Browser heissen die Knoepfe wie im Cockpit und stehen in derselben Sprache.
  Berk am 2026-12-29, ueber Alex: Knoepfe und Abnahme sind unverstaendlich; Alex will die Hauptknoepfe in der Sprache der Person.
  Zuerst entsteht das im Cockpit, samt der Liste der neuen Texte. Das Web (core/web/ui/src) uebernimmt diese Worte, damit es nicht zwei Namen fuer eine Sache gibt.

  ## WNB8X9 - jaira web shows a fetch that never reached the remote as a fetch that worked
  Ziel: The page says when its last fetch did not reach the remote, instead of 'fetched just now'.
  'jaira web' runs 'jaira fetch --background' as a child and reads its exit code (core/web/web.go:332, internal/cli/web.go fetchInChild).
  Without a network that child ends with exit 0, because Incoming (core/refsync/refsync.go) takes an unreachable remote for no error. The page then sets last_fetch to now and shows no fetch_error.
  Seen on 2026-12-29 by the bug hunt of DF2AND: JAIRA_NO_FETCH=1 jaira fetch --background --wait 1s against http://127.0.0.1:1/none exits 0. The fault is older than DF2AND.
  Not checked: the page itself in a browser.
definition-of-done: "[P262QR] Hauptknoepfe und Abnahme in Deutsch, Russisch und Englisch, aus derselben Einstellung; ein Umschalter im Web; Test"
tags:
  - acceptance
  - web
blocked-by:
  - 01MB0NCRHZQBMYH5JAW2F99985
related: []
commits: []
created-at: 2026-12-30T07:04:01Z
updated-at: 2026-12-30T11:44:38Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T10:24:40Z"
claimed-by: NVV6MG-3869593
claimed-at: 2026-12-30T10:24:56Z
executed-by: sonnet-5-6 medium
---

# Sammel: Web - Knoepfe und Meldungen

## Definition of Done

- [ ] [P262QR] Hauptknoepfe und Abnahme in Deutsch, Russisch und Englisch, aus derselben Einstellung; ein Umschalter im Web; Test
- [ ] [P262QR] Cockpit und Web nutzen dieselben Worte; ein Test haelt beide gleich
- [ ] [P262QR] Auf dem Telefon bricht kein Knopf um oder laeuft ueber; Bild je Sprache
- [ ] [WNB8X9] A background fetch started by 'jaira web' that does not reach the remote is shown on the page as failed, last_fetch stays at the last one that worked; test
- [ ] core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 10:24 · Sascha** — Teamlead 2026-12-30: subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR. Branch starts from feat/f99985 (accepted, not merged yet).
- **2026-12-30 10:26 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 10:26 · Sascha** — decisions (worker 2026-12-30): (1) web imports the cockpit's hooks/words.ts, so one list of words; web-only buttons (Unlock, Lock, I have looked) get their DE/RU in the web. (2) Translated: main buttons and the Acceptance cards, as F99985 did; other prose and phone-words headings stay English. (3) Language = settings.json 'language'; the web switcher is per browser (localStorage) and writes no setting. (4) WNB8X9: hidden fetch flag for the web's child that fails when the remote was not reached; last_fetch only moves on success.
- **2026-12-30 10:55 · Sascha** — waiting: browser run for the phone screenshots in jaira queue (bjnsa6vdt) since 10:56
- **2026-12-30 10:55 · Sascha** — waiting: browser run for the phone screenshots in jaira queue (blisf8p79) since 11:00
- **2026-12-30 11:10 · Sascha** — waiting: web build and browser screenshots in jaira queue since 11:15
- **2026-12-30 11:37 · Sascha** — waiting: cockpit mod tests (claude plugin test) in jaira queue since 11:35; screenshots kept in ~/.jaira/shots/1S76ZF/
- **2026-12-30 11:44 · Sascha** — waiting: second run of claude plugin test (one unnamed failure in the first, 600s) since 11:50
