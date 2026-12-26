---
id: 01MAS5K1QEDG315CX6XGMXTWXJ
title: "Ein Teamlead startet und steuert Worker auf einem anderen Rechner ueber jaira-Nachrichten, ohne ssh"
status: backlog
ready: true
creator: Sascha
goal: "Alex sagt am Laptop 'starte AB12CD auf dem Server'; der Worker laeuft dort, und Fragen und Ergebnis kommen von selbst zurueck."
context: |-
  Heute geht der Start auf einem zweiten Rechner ueber Herdr und ssh (spawn.sh --on, server.sh). Ohne beides geht es nicht.
  Wunsch: Alex am 26.12.2026. Befehl und Rueckmeldung laufen ueber jaira; auf dem Zielrechner darf Herdr weiter der Starter sein.
  Grundlage: verschluesselte, unterschriebene Nachrichten aus SA3BER, Zustellung ohne Nachfragen aus AHVD53, der Startbefehl aus 0BF3AG.
  Gefahr: Das ist Fernsteuerung. Wer pushen darf, darf damit nichts starten koennen. Der Text eines Tickets ist fuer den Worker eine Anweisung; auf einem oeffentlichen Repo koennte ihn jemand kurz vor dem Start aendern.
  ZQS9X7 beschreibt dieselbe Idee und ihre Risiken; dieses Ticket setzt nur den engen Teil um.
definition-of-done: "Nur Rechner derselben Person, die auf dem Zielrechner von Hand freigegeben sind, koennen Befehle schicken; alles andere wird abgelehnt und gemeldet; Test"
tags:
  - cockpit
  - concurrency
blocked-by:
  - 01MAS5JXDE9600FQYV8J0BF3AG
  - 01MAS4JM1N0HVYHB4WJKSA3BER
related:
  - 01M8MATD6TCN6MSZ6GS4ZQS9X7
  - 01MAS4E8694595N3DHNJAHVD53
commits: []
created-at: 2026-12-26T12:35:41Z
updated-at: 2026-12-26T17:10:11Z
assignee: Sascha
updated-by: Sascha
---

# Ein Teamlead startet und steuert Worker auf einem anderen Rechner ueber jaira-Nachrichten, ohne ssh

## Definition of Done

- [ ] Nur Rechner derselben Person, die auf dem Zielrechner von Hand freigegeben sind, koennen Befehle schicken; alles andere wird abgelehnt und gemeldet; Test
- [ ] Es gibt genau vier Befehle: starten, stoppen, Stand, Antwort weitergeben; freier Text oder Shell-Befehle werden nie ausgefuehrt; Test
- [ ] Der Startbefehl nennt den Stand des Tickets, den die Person sah; ist das Ticket inzwischen anders, startet nichts und es kommt eine Rueckfrage; Test
- [ ] Ein alter oder doppelt geschickter Befehl wirkt nicht noch einmal; Test
- [ ] Der Zielrechner prueft freien Platz und die Hoechstzahl Worker; ist er voll, wartet der Befehl in der Reihe und der Absender erfaehrt es; Test
- [ ] Gestartet, neue Lane, Frage, fertig und abgestuerzt kommen von selbst beim Absender an; Test
- [ ] seen by a person: vom Laptop aus ein Ticket auf dem Server gestartet, eine Frage beantwortet, das Ergebnis erhalten, ohne ssh
- [ ] docs, ADR zum Sicherheitsmodell und core/release/notes/<ID>.md
- [ ] Ein Herdr-Tab, dessen claude noch nicht hochgekommen ist, gilt nach dem Start eine Weile als laufend; ein zweiter 'worker start' oeffnet keinen zweiten Worker im selben Worktree; Test (offene Kante aus 0BF3AG, internal/cli/workers.go:161; decision Teamlead 2026-12-26)

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

