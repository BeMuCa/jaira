---
id: 01MAECMWTDN4XNMRDY6CAZ549X
title: "Accept in einer Zwischen-Lane weckt den Worker des Tickets, statt ihn im Leerlauf stehen zu lassen"
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Nimmt eine Person ein Ticket im Cockpit in einer Zwischen-Lane an, arbeitet danach ein Worker in der naechsten Lane weiter, ohne dass jemand ihm von Hand schreibt."
context: |-
  Nach Accept in einer Zwischen-Lane bleibt der Worker des Tickets im Leerlauf, bis ihm jemand von Hand schreibt.
  Beispiel vom 22.12.2026, Board mit eigenen Lanes: Accept schob ein Ticket von script-approval nach voice. Der Worker-Tab war offen, erfuhr aber nichts.
  Ursache: accepting() in core/mod/builtin/jaira-cockpit/hooks/register.tsx schreibt nach dem Move nur eine Zeile in die eigene Session (toSessionAccepted) und eine Notiz aufs Ticket. Den Worker spricht es nicht an.
  Give back kann das schon, in derselben Datei: chooseWorker waehlt alten oder neuen Worker, send-text schreibt in seinen Tab, spawnWorker startet einen neuen. Diesen Weg wiederverwenden, keinen zweiten bauen.
  Nicht betroffen: Accept nach done (acceptEnds). Dort gilt weiter die Regel aus X6JHQX: welches Ticket als naechstes laeuft, entscheidet der Teamlead, nie der Knopf.
  Entscheidung Alex 22.12.2026: lebenden Worker anschreiben, sonst einen neuen starten.
definition-of-done: "Accept in eine Lane, die ein Agent bearbeitet und die nicht terminal ist, schreibt dem lebenden Worker des Tickets, dass angenommen wurde und in welcher Lane es weitergeht; Test (Entscheidung Alex 22.12.2026)"
tags:
  - cockpit
  - acceptance
blocked-by: []
related:
  - 01M7157NFTE0AME0MS7MX6JHQX
commits: []
created-at: 2026-12-22T08:07:23Z
updated-at: 2026-12-22T08:21:29Z
updated-by: Sascha
claimed-by: NX2CFP-1104366
claimed-at: 2026-12-22T08:07:51Z
outcome-what: "Accept im Cockpit in eine Lane, die ein Agent bearbeitet, uebergibt das Ticket ueber handOver() an den alten oder genau einen neuen Worker - derselbe Weg wie Give back, aus givingBack() herausgeloest. Toast, Notiz und Teamlead-Zeile nennen, wer weiterarbeitet; onMoved schliesst das Acceptance-Pane, sobald das Ticket verschoben ist."
outcome-why: "Der Worker blieb nach einem Accept in einer Zwischen-Lane im Leerlauf, weil accepting() nur die eigene Session und das Ticket informierte."
outcome-resolves: "Nach Accept in einer Zwischen-Lane arbeitet ein Worker weiter, ohne dass jemand ihm schreibt. Geprueft: Gleichzeitigkeit, Fehlerwege, lange Fehlertexte, kein Enter in einen Dialog."
review-summary: "hooks/register.tsx accept()/accepting()/acceptWith() still return whether the ticket moved, and since onMoved nobody reads it: two signals for one fact - return void, onMoved is the one signal"
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Accept in einer Zwischen-Lane weckt den Worker des Tickets, statt ihn im Leerlauf stehen zu lassen

## Definition of Done

- [x] Accept in eine Lane, die ein Agent bearbeitet und die nicht terminal ist, schreibt dem lebenden Worker des Tickets, dass angenommen wurde und in welcher Lane es weitergeht; Test (Entscheidung Alex 22.12.2026)
  proof: tests/board.test.ts "Accept in the middle of the board hands the ticket to a worker" > the worker that carried it is told ...; a worker at work gets the line too; hooks/register.tsx accepting()
- [x] Lebt kein Worker mehr oder waehlt chooseWorker einen neuen, startet Accept genau einen neuen ueber denselben Weg wie Give back; Test (Entscheidung Alex 22.12.2026)
  proof: tests/board.test.ts "Accept in the middle of the board hands the ticket to a worker" > no worker tab open / a tab whose worker is too cold: exactly one new worker; hooks/register.tsx handOver(), von givingBack() und accepting() benutzt
- [x] Wartet der Worker an einem Freigabe-Dialog oder ist die Tab-Liste nicht lesbar, wird nichts getippt und kein zweiter Worker gestartet, und die Person sieht warum; Test
  proof: tests/board.test.ts "Accept in the middle of the board hands the ticket to a worker" > a tab at an approval dialog; a pane at a dialog under an idle tab; an unreadable tab list; a dialog that opens before the Enter
- [x] Accept nach done und Accept in eine Lane, in der eine Person antwortet, wecken und starten keinen Worker; Test
  proof: tests/board.test.ts "Accept in the middle of the board hands the ticket to a worker" > accepted into done; accepted into a lane a person answers in; only a lane an agent works wakes one; hooks/board.ts acceptWakes
- [x] Die Zeile an die Teamlead-Session und die Notiz auf dem Ticket nennen, wer weiterarbeitet, damit kein zweiter Worker gestartet wird; Test
  proof: tests/board.test.ts "Accept in the middle of the board hands the ticket to a worker" > the worker that carried it is told ... (note + submitted), a tab whose worker is too cold, an unreadable tab list (Zeile nie gekuerzt)
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/AZ549X.md
- [x] Kein Herdr, kein spawn.sh oder kein eindeutiger Branch: die Annahme gilt, kein Worker startet, Toast, Notiz und Teamlead-Zeile sagen warum; Test
  proof: tests/board.test.ts "Accept in the middle of the board hands the ticket to a worker" > no Herdr; no spawn.sh; a spawn.sh that fails; several branches that could be its own
- [x] Ein zweiter Druck auf ein schon verschobenes Ticket und ein Accept, das unterwegs in einer Freigabe-Lane stehen bleibt, wecken und starten keinen Worker; Test
  proof: tests/board.test.ts "Accept in the middle of the board hands the ticket to a worker" > a ticket somebody else moved first; a chain of approvals that stops partway wakes nobody
- [ ] seen by a person: im Cockpit unter Herdr ein Ticket in einer Zwischen-Lane annehmen (z. B. human -> review, offener Worker-Tab) - der Worker bekommt die Zeile und arbeitet weiter

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] handOver() aus givingBack() herausloesen: Tab-Liste, Dialog, chooseWorker, tippen oder spawnen; Give back verhaelt sich unveraendert (bestehende Tests gruen)
- [x] Waiting.acceptWakes in snapshotOf: Ziel-Lane agentic, nicht terminal, keine Personen-Lane
- [x] accepting() ruft handOver() nach dem Move; Toast, Notiz und Teamlead-Zeile nennen den Worker; share und onMoved durchreichen
- [x] Tests fuer jeden DoD-Punkt in tests/board.test.ts
- [x] Release-Note, README und Teamlead-Skill nachziehen

## Progress
- **2026-12-22 08:07 · Sascha** — parent session: uds:/run/user/1000/cc-socks/1003991.sock
- **2026-12-22 08:09 · Sascha** — Entscheidungen im Plan: (1) Geweckt wird nur bei einer agentic Ziel-Lane. Durchgangs-Lanes ohne Agent (todo, backlog) starten nichts - dort entscheidet der Teamlead, was laeuft. (2) Eine fresh-Lane (human -> review) weckt den Worker ebenfalls: er uebergibt die Lane selbst an einen neuen Agenten. (3) Eine Notiz statt zwei: die accepted-Notiz nennt den Worker gleich mit. (4) toWorker() (PYR4JK) passt nicht: es startet nie einen neuen Worker und fragt chooseWorker nicht.
- **2026-12-22 08:19 · Sascha** — Die Cockpit-Tests brauchen in einem Lauf ~65 s; aufgeteilt nach describe-Bloecken in 5 Kopien ~20 s, gleiche Summe. Falle: endet ein Test, bevor nach dem Druck alles fertig ist, meldet der Lauf 'the file ran to its end' (unbehandelte Rejection) statt des Tests - w.clock.settle() ans Ende. shipped-history.sh --write sortiert das ganze Manifest um; darum nur die eigenen 5 Zeilen angehaengt.
- **2026-12-22 08:19 · Sascha** — critique: hooks/register.tsx accept()/accepting()/acceptWith() still return whether the ticket moved, and since onMoved nobody reads it: two signals for one fact - return void, onMoved is the one signal. Stehen gelassen: toWorker() neben handOver() - es startet absichtlich nie einen Worker (PYR4JK).
