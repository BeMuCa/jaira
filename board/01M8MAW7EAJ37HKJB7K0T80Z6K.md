---
id: 01M8MAW7EAJ37HKJB7K0T80Z6K
title: "Ein Agent committet und pusht seinen Stand bei jeder Pause und legt seinen Kontext am Ticket ab, damit ein anderer nahtlos weitermacht"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Wer ein Ticket uebernimmt (Kollege oder neuer Agent), findet auf dem Branch den letzten Code-Stand und am Ticket den Arbeitskontext des vorherigen Agenten - und arbeitet so klug weiter wie der erste."
context: |-
  Was falsch ist: Agenten committen heute erst, wenn ein DoD-Punkt fertig ist; dazwischen liegt Arbeit nur im Worktree auf einer Maschine. Am 05.11.2026 lag der Code von 20 Tickets ungepusht auf einem anderen Rechner. Ein Uebernehmer bekommt ausserdem nur Notizen, nicht das, was der Agent gelesen, verworfen und verstanden hat.
  Die Skills (core/role/builtin/jaira-worker/SKILL.md) sagen nichts zu WIP-Commits oder Push bei Pausen (geprueft 29.11.2026: kein Treffer fuer commit often / wip / push at pause).
  Wunsch von berkc am 29.11.2026: konsequent inkrementell committen ist 'key fuer die Uebergabe von Tickets oder wenn andere Tickets klauen wollen'; zusaetzlich den ganzen Kontext eines Agenten als Info-Ticket an das Ticket haengen.
  Verwandt: 0YZT1M (Ticket-Arten, u.a. Info-Ticket), WQNRQN (jaira handover pusht den Branch, jaira take).
  Offen fuer Brainstorm: was 'Kontext' konkret ist (gelesene Dateien mit Zeilen, Entscheidungen, verworfene Wege, offene Fragen), Groesse/Format, und ob CAG (Cache-Augmented Generation: relevantes Wissen vorab in den Kontext laden statt per Retrieval) dafuer passt - noch nicht recherchiert.
definition-of-done: "jaira-worker und jaira-role-lane sagen: bei jeder Pause (Note, Lane-Wechsel, Frage, vor einem langen Test) WIP committen mit Ticket-ID und den Branch pushen"
tags:
  - gates
blocked-by: []
related: []
commits: []
created-at: 2026-11-29T19:00:29Z
updated-at: 2026-11-30T23:12:35Z
updated-by: Berk
rejected-kind: wontfix
rejected-why: "berkc 01.12: Nachteile ueberwiegen - Kontext-Uebergabe doppelt sich mit jaira note, das CLAUDE.md schon bei jeder Pause verlangt; doppelter Kontext laeuft auseinander und kostet Tokens."
rejected-by: Berk
rejected-at: "2026-11-30T23:12:35Z"
---

# Ein Agent committet und pusht seinen Stand bei jeder Pause und legt seinen Kontext am Ticket ab, damit ein anderer nahtlos weitermacht

## Definition of Done

- [ ] jaira-worker und jaira-role-lane sagen: bei jeder Pause (Note, Lane-Wechsel, Frage, vor einem langen Test) WIP committen mit Ticket-ID und den Branch pushen
- [ ] Ein Agent legt beim Pausieren eine Kontext-Zusammenfassung am Ticket ab (Format im Brainstorm entschieden, z.B. Info-Ticket aus 0YZT1M oder ein Kontext-Feld)
- [ ] Ein neuer Agent, der das Ticket fortsetzt, liest diesen Kontext zuerst; der Skill sagt es
- [ ] Brainstorm-Notiz zu CAG: was es ist, ob es hier hilft

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-29 23:46 · Berk** — Praezisierung berkc 30.11: (1) Kontext nur fuer das Ticket und nur der Rest - was seit dem letzten Stand dazukam/offen ist, nicht die Geschichte von vorn. (2) Nur bei Pausen schreiben: human-Lane (Frage), blocker, Handover, Ende der Sitzung - nicht laufend. Ein Agent bricht nicht mitten in einer Lane ab. WIP-Commit entsprechend nur an diesen Punkten.
