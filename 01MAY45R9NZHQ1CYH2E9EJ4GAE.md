---
id: 01MAY45R9NZHQ1CYH2E9EJ4GAE
title: "Bench: dieselbe Aufgabe mit reinem Claude und mit jaira, Opus und Sonnet, jederzeit wiederholbar"
status: backlog
ready: true
creator: alex
assignee: alex
goal: "Mit Zahlen sagen koennen, was jaira gegenueber reinem Claude kostet und bringt, und ob Sonnet mit jaira so guten Code liefert wie Opus ohne jaira; spaeter mit einem Befehl zu wiederholen."
context: |-
  Anlass: ein Vergleich von Berk (2026-12-28, je eine Aufgabe) zeigt mit jaira etwa 6- bis 8-mal so viele Tokens. Alex am selben Tag: der Vergleich ueberzeugt nicht, weil man ohne jaira die Aufgabe anders stellt und im Chat nachsteuert.
  Was Alex will (2026-12-28):
  - wirklich reines Claude, ohne Anweisungen wie 'schreib Tests'; bewertet wird der Code, der herauskommt;
  - zusaetzlich Sonnet mit jaira gegen Opus ohne jaira;
  - wiederholbar: Startprompt, Antworten auf Rueckfragen und jedes Weiterschieben sind festgehalten;
  - Lauf im Auto-Modus.
  Arme: A Opus rein, kurzer Prompt wie im Chat; B Opus rein, voller Tickettext; C Opus mit jaira-worker; D Sonnet mit jaira-worker.
  Aufgaben (Vorschlag des Teamleads, beide nach dem Wissensstand der Modelle angenommen): 7YTZJZ (PR 372, 'jaira people unalias', rund 135 Zeilen) und PRM5B9 (PR 370, leere Lanes falten, rund 180 Zeilen). Basis ist je der Commit vor dem Merge.
  Probelauf: 2 Aufgaben x 4 Arme x 2 Laeufe = 16 Laeufe, nachts, hoechstens 2 zugleich. Er ist eine grobe Schaetzung, kein Beweis.
  Vorhanden: scripts/lane-eval/ und docs/LANE-EVAL.md (Klone, blinder Richter, Zaehlen der Tokens); dort fehlt reines Claude.
  Fallen: der Klon enthaelt CLAUDE.md, AGENTS.md, .claude/ und .jaira/, damit waere Claude nicht rein; auch die Skills, Mods und CLAUDE.md der Person wirken mit. Tests des angenommenen PR rufen interne Funktionen auf, die eine andere Loesung nicht hat.
  TGZQRJ, SESS6P und VB4JGA sind Berks Tickets zu einem Lane-Benchmark: nicht uebernehmen, nur nennen, was hier davon mit abfaellt.
definition-of-done: "Arm A und B laufen ohne jede Anweisung von aussen: kein CLAUDE.md/AGENTS.md-Block, kein .claude/, kein .jaira/, keine Skills, Mods oder Nutzer-Anweisungen; im Protokoll nachgewiesen"
tags:
  - lanes
blocked-by: []
related:
  - 01M9816FXTEQRH5NQT0DTGZQRJ
  - 01M9RPDZSKFPSC9ZCMJASESS6P
  - 01M803BW9Q21K6F982HTHT600Q
  - 01M9DDKYDRX4GEBNNARDVB4JGA
commits: []
created-at: 2026-12-28T10:47:09Z
updated-at: 2026-12-28T10:48:29Z
claimed-by: NVV6MG-708462
claimed-at: 2026-12-28T10:48:16Z
updated-by: alex
---

# Bench: dieselbe Aufgabe mit reinem Claude und mit jaira, Opus und Sonnet, jederzeit wiederholbar

## Definition of Done

- [ ] Arm A und B laufen ohne jede Anweisung von aussen: kein CLAUDE.md/AGENTS.md-Block, kein .claude/, kein .jaira/, keine Skills, Mods oder Nutzer-Anweisungen; im Protokoll nachgewiesen
- [ ] Eine Datei je Aufgabe haelt fest: Basis-Commit, kurzer Prompt, Tickettext, Antworten auf erwartbare Fragen, feste Antwort auf jede andere Frage, fester Satz zum Weiterschieben und wie oft hoechstens
- [ ] Ein Befehl faehrt Aufgaben, Arme und Zahl der Laeufe; jeder Lauf hebt Prompt, jede Frage und Antwort, Modell-ID, Versionen, Verlauf und Diff auf
- [ ] Bewertet wird nur das Ergebnis: Pruefungen am gebauten Programm, die kein Arm sieht und die an der angenommenen Loesung gruen und an der Basis rot sind; dazu ein blinder Richter fuer den Code, zweimal mit vertauschter Reihenfolge
- [ ] Die Tabelle nennt je Arm: bestanden, Fehler schwer/mittel/leicht, Code-Note, Tokens getrennt nach neu, Cache geschrieben, Cache gelesen und Ausgabe, Kosten nach Preisliste mit Datum, Arbeitszeit ohne Wartezeit, Zahl der Rueckfragen und Anstoesse; Agenten eines Laufs zaehlen mit
- [ ] Ein Lauf kann nichts nach aussen schreiben: keine Remotes, eigenes JAIRA_HOME, kein Push, keine Nachrichten an laufende Sessions; Test
- [ ] Der Probelauf mit 16 Laeufen ist gefahren, Ergebnis und Grenzen stehen als Seite fuer Alex und als Notiz hier
- [ ] docs/LANE-EVAL.md sagt, wie man ihn wiederholt

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 10:48 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
