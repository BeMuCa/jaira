---
id: 01M9SK2DVVGCJNXFCFKG8RAKZC
title: "Teamlead verliert Arbeit nach der Abnahme aus den Augen: keine Pflichten nach done, kein Wecker"
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Was nach der Abnahme noch zu tun ist (z. B. Artefakt bauen, hochladen, Tag setzen), steht am Ticket und der Teamlead wird daran erinnert, bis es erledigt oder ausdrücklich abgegeben ist."
context: |-
  Was falsch ist: Ein Teamlead hat zugesagt, über Nacht ein Artefakt fertigzustellen und hochzuladen, und es nicht getan. Morgens fehlte es live.
  Ursachen: (1) Das Ticket war schon in done (Abnahme im Cockpit), die restlichen Schritte standen nirgends am Ticket – nur in einer Chat-Zusage. (2) Der Teamlead hat sie an den Worker delegiert und auf dessen Meldung gewartet; der Worker-Tab wurde nach dem Merge geschlossen (siehe 36VD0Q), die Meldung kam nie. (3) Die Teamlead-Sitzung war idle: kein Monitor, kein Wecker, keine Zeitgrenze. Niemand hat nachgesehen.
  (4) Ein Schritt (Erklärungen vertonen und hochladen) fehlte ganz in der Checkliste, die der Teamlead nach dem Merge abarbeitet.
  Ideen: am Ticket eine Liste 'nach done' (jaira dod --after-done?) die jaira logbook erst zulässt, wenn sie abgehakt ist; Cockpit zeigt offene Nach-done-Pflichten; die Teamlead-Rolle setzt bei jeder Zusage mit Wartezeit einen Wecker (ScheduleWakeup/Monitor) mit Frist und prüft danach selbst das Ergebnis statt auf Meldungen zu warten.
definition-of-done: "Ein Ticket kann Schritte 'nach der Abnahme' tragen; jaira logbook verweigert, solange einer offen ist (Test)"
tags:
  - cockpit
  - lanes
blocked-by: []
related: []
commits: []
created-at: 2026-12-14T06:15:35Z
updated-at: 2026-12-14T08:00:15Z
updated-by: Sascha
claimed-by: NX2CFP-93382
claimed-at: 2026-12-14T07:47:24Z
outcome-what: "Neue Body-Checkliste '## After done' (jaira dod --after-done), die jaira logbook auf jedem Weg (logbook <id>, --all, logbook-on-entry, Lane-Cap) blockiert, solange ein Schritt offen ist; after_done_items in show/list JSON und TUI; Cockpit-Overview zeigt 'Owed after done'; Teamlead-Skill: Wecker mit Frist + Ergebnis selbst prüfen."
outcome-why: "Nach-Abnahme-Zusagen standen nur im Chat; ein Teamlead hat ein Upload über Nacht versprochen, es nicht getan, und niemand hat nachgesehen."
outcome-resolves: "Was nach done noch zu tun ist, steht am Ticket, hält das Logbook auf und ist im Cockpit sichtbar; der Teamlead setzt Wecker und prüft selbst."
---

# Teamlead verliert Arbeit nach der Abnahme aus den Augen: keine Pflichten nach done, kein Wecker

## Definition of Done

- [x] Ein Ticket kann Schritte 'nach der Abnahme' tragen; jaira logbook verweigert, solange einer offen ist (Test)
  proof: core/ticket/store.go Logbook → AfterDoneOpenError; tests TestLogbookWaitsForTheAfterDoneChecklist, TestSweepsLeaveTicketsThatStillOweSomething, internal/cli TestLogbookRefusesUntilAfterDoneStepsAreKept
- [x] Das Cockpit zeigt Tickets mit offenen Nach-Abnahme-Schritten an
  proof: core/mod/builtin/jaira-cockpit/hooks/overview.ts overviewOf owed + overview-pane.tsx section 'Owed after done'; tests/board.test.ts 'an accepted ticket with open after-done steps heads the queue tab'
- [x] jaira-teamlead-Skill: jede Zusage mit Wartezeit bekommt einen Wecker mit Frist; nach Ablauf prüft der Teamlead das Ergebnis selbst (Dateizeit, Upload), nicht nur die Worker-Meldung
  proof: core/role/builtin/jaira-teamlead/SKILL.md section 'A promise with a wait gets an alarm and a check'

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [ ] core/ticket: SectionAfterDone, Parser, AfterDoneItems, Clone; Store.Logbook verweigert bei offenen Items (typisierter Fehler)
- [x] Siblings: FileLane nennt und überspringt, TrimLane überspringt; CLI logbook <id> Exit + Text; dod --after-done; show/list JSON + Textausgabe
- [x] Cockpit Overview: Gruppe after done (overview.ts + pane + test)
- [x] jaira-teamlead SKILL: Wecker mit Frist + selbst prüfen; Nach-done-Schritte als --after-done
- [x] Release-Note core/release/notes/8RAKZC.md; Tests + Gates

## Progress
- **2026-12-14 07:47 · Sascha** — Sascha took this ticket over from as
- **2026-12-14 07:47 · Sascha** — parent session: uds:/run/user/1000/cc-socks/96191.sock
- **2026-12-14 07:47 · Sascha** — pull --steal: assignee 'as' ist Alexander Sacharov (Initialen), derselbe Mensch wie 'Sascha'
- **2026-12-14 07:48 · Sascha** — decision (worker): offene Entscheidungen selbst gesetzt, keine für die Person. (1) Format: eigene Body-Checkliste '## After done' (Aliase 'after acceptance', 'nach der abnahme'), parallel zu Plan/DoD; geschrieben mit 'jaira dod <id> --after-done --add ...', abgehakt mit 'jaira dod <id> <n> --after-done --done'. JSON-Feld after_done_items. Grund: gleiches Muster wie --plan, handeditierbar, kein neues Frontmatter. (2) 'ausdrücklich abgegeben' = [-] superseded mit --proof (wer/wohin), kein neuer Zustand. (3) Sperre sitzt in Store.Logbook, damit logbook <id>, logbook --all, logbook-on-entry und Lane-Cap alle gleich verweigern; --all/Doorway überspringen und nennen das Ticket, Cap überspringt es. Kein --force: superseded ist der Ausweg. (4) move nach done prüft die Liste NICHT – Nach-done-Schritte sind dort per Definition offen. (5) Cockpit: Overview-Pane bekommt Gruppe 'after done' aus jaira list --json.
- **2026-12-14 07:56 · Sascha** — Cockpit: Gruppe 'Owed after done' nur für Tickets in der Terminal-Lane (vorher sind die Schritte nicht fällig) und nur wenn nicht leer – sonst hätte jedes Board eine leere Überschrift und die bestehenden Label-Tests ändern sich. claude plugin test: 590 pass.
- **2026-12-14 08:00 · Sascha** — Nicht von mir: .jaira/lanes/in-progress.md, AGENTS.md, CLAUDE.md sind im Worktree durch ein jaira-Update geändert (Agent-Block 0.6.12) – bewusst NICHT mitcommittet. Vier Kategorien: Nebenläufigkeit – Prüfung in Store.Logbook liest den unter Lock geladenen Stand, keine neue Sperre; Fehlerpfade – FileLane prüft VOR dem Commit-Stempel, logbook <id> ebenso, TrimLane überspringt statt abzubrechen; Eingaben – Überschriften-Kollision geprüft (keine Alias enthält 'steps'/'plan'/'done when'), Test über 4 Schreibweisen; Rechte – nichts Neues von außen.
