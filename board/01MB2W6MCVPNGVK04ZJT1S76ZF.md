---
id: 01MB2W6MCVPNGVK04ZJT1S76ZF
title: "Sammel: Web - Knoepfe und Meldungen"
status: backlog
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
updated-at: 2026-12-30T07:04:59Z
updated-by: Sascha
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

