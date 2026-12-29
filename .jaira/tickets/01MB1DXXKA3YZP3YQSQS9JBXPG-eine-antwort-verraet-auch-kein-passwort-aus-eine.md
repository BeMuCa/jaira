---
id: 01MB1DXXKA3YZP3YQSQS9JBXPG
title: Eine Antwort verraet auch kein Passwort aus einer Verbindungsadresse
status: in-progress
ready: true
creator: Sascha
goal: Eine Antwort des Teamleads enthaelt auch keinen Teil einer geheimen Umgebungsvariable.
context: |-
  Aus dem Review von AHVD53: die Pruefung vor dem Senden findet nur ganze Werte von Umgebungsvariablen.
  Beispiel: DATABASE_URL=postgres://app:<passwort>@db/app ist gesetzt; der Satz 'It is <passwort>' geht durch.
  Stelle: core/inbox/answering.go:414, private() und looksSecret(). Heute verbieten es nur die Regeln der Rolle.
definition-of-done: Passwort und Benutzerteil einer URL aus einer Umgebungsvariable werden einzeln gesucht und die Antwort abgelehnt; Test
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-29T17:35:21Z
updated-at: 2026-12-29T21:13:56Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-2009781
claimed-at: 2026-12-29T21:13:41Z
executed-by: sonnet-5-6 medium
---

# Eine Antwort verraet auch kein Passwort aus einer Verbindungsadresse

## Definition of Done

- [ ] Passwort und Benutzerteil einer URL aus einer Umgebungsvariable werden einzeln gesucht und die Antwort abgelehnt; Test
- [ ] Kurze, gewoehnliche Woerter wie der Name einer Datenbank fuehren zu keiner Ablehnung; Test
- [ ] core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 21:13 · Sascha** — Teamlead 2026-12-29: branched from master. Small: parts of a URL value in core/inbox/answering.go, nothing more. Subagents (hunter, reviewer) on sonnet, mechanical ones on haiku. Correct blockers only, edges become notes without another round. While building only the touched tests, through 'heavy'; CI runs the whole suite.
