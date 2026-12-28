---
id: 01MAX5XMWZ890AGTVK1VJJFVPQ
title: "jaira release laesst ein Ticket ohne Halter zurueck, wenn der Push scheitert, und nennt den Halter nicht"
status: backlog
ready: false
creator: alex
goal: "Scheitert 'jaira release' an einem Ticket, das nur als Datei da ist, bleibt der Halter stehen; gehoert es jemand anderem, nennt die Meldung ihn."
context: "Zwei Fehler in releaseFromFile (internal/cli/release.go). Das ist der Weg fuer ein Ticket, das nur als Datei da ist und noch keinen Ref hat.\n1. Halter weg: der Halter wird geleert, bevor das Ticket auf seinem Ref liegt. Lehnt der Remote den Push ab, endet der Befehl mit exit 1 und die Datei bleibt mit assignee \"\" liegen. Die Hilfe verspricht: 'a failure leaves the ticket still yours rather than unowned'.\n   Nachstellen: Ticket ohne Ref, assignee ada, bare Remote mit pre-receive-Hook 'exit 1', dann 'jaira release <id>'.\n2. Name fehlt: haelt bob das Ticket und ada gibt es frei, steht da 'is not yours to release: somebody else has it' (exit 3). Die Hilfe verspricht: 'refused, naming who has it'. releaseFromFile gibt den Halter nicht in NotYours zurueck.\nBeide Fehler sind aelter als J1ZPNG (d296b37b64, 19419ee230). Gefunden im dritten Bughunt von J1ZPNG."
definition-of-done: "Lehnt der Remote den Push ab, steht der bisherige Halter danach noch in der Datei; Test mit ablehnendem Remote"
tags:
  - cli
blocked-by: []
related: []
follows: 01MASY0ABFWQ2FWCFGXXJ1ZPNG
commits: []
created-at: 2026-12-28T01:58:26Z
updated-at: 2026-12-28T01:58:26Z
---

# jaira release laesst ein Ticket ohne Halter zurueck, wenn der Push scheitert, und nennt den Halter nicht

## Definition of Done

- [ ] Lehnt der Remote den Push ab, steht der bisherige Halter danach noch in der Datei; Test mit ablehnendem Remote
- [ ] Gehoert das Ticket ohne Ref jemand anderem, nennt die Meldung den Halter mit Namen; Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

