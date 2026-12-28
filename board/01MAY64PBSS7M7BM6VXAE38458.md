---
id: 01MAY64PBSS7M7BM6VXAE38458
title: "jaira away: dem Teamlead sagen, dass man nicht am Rechner ist"
status: in-progress
ready: true
creator: alex
assignee: alex
goal: "Wer weg ist, bekommt keine Antworten, die niemand liest: der Teamlead arbeitet weiter, sammelt alles und legt bei der Rueckkehr eine kurze Zusammenfassung vor."
context: |-
  Wunsch von Alex am 2026-12-28: 'Нужна возможность тимлида дать понять что я не у компа и много отвечать бессмысленно.' Den Vorschlag unten hat Alex am selben Tag bestaetigt.
  Heute antwortet der Teamlead auf jede Meldung von Workern und Hintergrundlaeufen mit einem Text, auch wenn stundenlang niemand liest. Das kostet Tokens, und die wichtigen Fragen gehen unter.
  Drei Zustaende, einer fuer die Person auf dem ganzen Rechner, ueber alle Projekte:
  - am Rechner: wie heute
  - am Telefon: ein bis zwei Zeilen, keine Tabellen, Fragen nur mit Auswahl
  - weg: keine Berichte; weiterarbeiten und sammeln
  Kein automatisches Umschalten nach Stille: wer 20 Minuten nichts schreibt, liest vielleicht.
  Vorhanden: 'jaira journal' und die Summary im Web (V8EH26, RJFNYS), die Fragenliste ~/.jaira/questions, das Cockpit gibt jeder Session Kontext mit.
definition-of-done: "Ein Zustand je Person und Rechner, gueltig in allen Projekten: 'jaira away [phone] [--until <Zeit>]' und 'jaira back' setzen ihn, 'jaira away --json' liest ihn; nach --until endet er von selbst; Test"
tags:
  - cockpit
  - web
  - roles
blocked-by: []
related:
  - 01MAS2NFNPP34HNDCVZARJFNYS
  - 01MAS2NBY8CNTHKT8JSFV8EH26
  - 01MAY03HHNGAB0YECHYXDTC767
commits: []
created-at: 2026-12-28T11:21:31Z
updated-at: 2026-12-28T14:37:28Z
updated-by: alex
claimed-by: NVV6MG-4037154
claimed-at: 2026-12-28T14:24:25Z
executed-by: opus-5-6 medium
---

# jaira away: dem Teamlead sagen, dass man nicht am Rechner ist

## Definition of Done

- [ ] Der Zustand gilt je Person, Rechner und Projekt: 'jaira away [phone] [--until <Zeit>]' setzt ihn fuer dieses Projekt, mit '--all' fuer alle; 'jaira back' (auch '--all') beendet ihn, 'jaira away --json' liest ihn; nach --until endet er von selbst; Test (decision Alex 2026-12-28)
- [ ] Das Cockpit zeigt den Zustand seines Projekts und schaltet ihn um, auch fuer alle; das Web zeigt alle Projekte mit ihrem Zustand an einer Stelle und schaltet sie dort um, ueber --allow-host nur mit entsperrtem Geraet; Test (decision Alex 2026-12-28)
- [ ] Jede Session bekommt den Zustand vom Cockpit als eine Zeile Kontext; ohne Cockpit liest ihn die Teamlead-Rolle ueber den Befehl
- [ ] Die Teamlead-Rolle sagt je Zustand, wie geantwortet wird; schreibt die Person 'ich bin weg' oder 'am Telefon', setzt der Teamlead den Zustand selbst
- [ ] Schreibt die Person selbst wieder in einem Projekt, endet 'weg' nur dort, auch wenn es mit --all gesetzt war; die anderen Projekte bleiben still; Meldungen von Workern, Cockpit, Zeitplan und Hintergrundlaeufen beenden es nicht; Test (decision Alex 2026-12-28)
- [ ] 'weg' allein heisst nicht einverstanden und gibt kein neues Recht; was ein Ja der Person braucht, wartet in der Fragenliste, die uebrige Arbeit geht weiter. Rechte gibt nur die getrennte Vollmacht (eigenes Ticket, decision Alex 2026-12-28)
- [ ] Eine Mitteilung ans Telefon gibt es nur, wenn ohne die Person alles steht oder etwas kaputt ist
- [ ] Bei der Rueckkehr kommt eine kurze Zusammenfassung: erledigt, ohne die Person entschieden, wartet auf sie
- [ ] Nach langer Stille bietet das Cockpit den Knopf 'weg' nur an und schaltet nie selbst um
- [ ] core/shipped/shipped.sha256 stimmt; docs/COMMANDS.md und core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 12:00 · alex** — Alex 2026-12-28: je Projekt statt einer fuer alle, denn ein Projekt laeuft allein, waehrend man in einem anderen noch arbeitet. Gilt statt 'ueber alle Projekte' im Kontext; '--all' bleibt fuer die Nacht.
- **2026-12-28 14:24 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 14:27 · alex** — design, no open decision left for the person: state in ~/.jaira/away.json (package core/away), key = main checkout, the project's own entry beats --all, --all clears the own ones. 'jaira away --json' alone reads, any other argument sets. 'jaira back --if-away' is what a session runs when the person writes: ends 'away', keeps 'phone' (writing is what one does on the phone). An absence stays pending until 'jaira back' told it, so --until or the web ending it does not lose the summary. A message typed in a tab that carries a ticket does not end it: Herdr types there exactly as a person does. Web: section on Overview, all projects, signed like Messages. Phone notifications are a rule of the role: jaira itself sends none.
- **2026-12-28 14:37 · alex** — CLI, state file, web endpoints and the page's panel are in, their tests green. Next: cockpit (band row, Overview row, /cockpit away|phone|back, context line, back on the person's prompt, offer after 45 min), role, docs, manifest. The Explain and Discuss chats' first line is typed by spawn.sh with a person's origin: hooks/presence.ts knows it by its words, so it does not end 'away'.
