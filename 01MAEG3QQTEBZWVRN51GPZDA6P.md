---
id: 01MAEG3QQTEBZWVRN51GPZDA6P
title: "laya prueft als zweite Stimme, wie schwer ein Review-Befund ist"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Jeder offene Befund aus Review oder Bughunt traegt zwei unabhaengige Einschaetzungen, und die Person sieht sofort, wo sie sich widersprechen."
context: |-
  Wie schwer ein Befund ist, entscheidet heute allein der Agent, der ihn gefunden hat: blocker, edge, limit oder elsewhere. Niemand prueft diese Einstufung.
  Folge: ein echter Blocker kann als edge durchgehen, und ein Randfall als Blocker kostet eine weitere Runde.
  Idee von Alex 22.12.2026: laya (https://github.com/nandhakishorm/laya) stuft denselben Befund getrennt ein, ohne die erste Einstufung zu sehen. Zwei Pruefungen zusammen.
  laya passt dafuer: es waehlt unter festen Klassen, laeuft lokal und kann sich enthalten. Es begruendet nichts und sieht nur den Text des Befunds, nicht den Code. Darum ist es zweite Stimme, nicht Richter.
  Beispiele gibt es schon: alte review-gaps und Bughunt-Notizen mit Klasse, dazu die Entscheidung der Person aus dem Cockpit ('beheben:' oder 'angenommen:' in den Rueckgabe-Notizen).
  Startet erst, wenn HN9YXE zeigt, dass laya an unseren Texten taugt.
definition-of-done: "Messung an alten Befunden: wie oft laya der Klasse des Reviews und der spaeteren Entscheidung der Person zustimmt, und wie viele Blocker es uebersieht; Ergebnis am Ticket"
tags:
  - gates
blocked-by: []
related: []
follows: 01MAEEB7HA1E7XJGTN3MHN9YXE
commits: []
created-at: 2026-12-22T09:07:55Z
updated-at: 2026-12-22T14:19:44Z
updated-by: Sascha
claimed-by: NX2CFP-2329707
claimed-at: 2026-12-22T14:02:35Z
---

# laya prueft als zweite Stimme, wie schwer ein Review-Befund ist

## Definition of Done

- [ ] Messung an alten Befunden: wie oft laya der Klasse des Reviews und der spaeteren Entscheidung der Person zustimmt, und wie viele Blocker es uebersieht; Ergebnis am Ticket
- [ ] Alex hat das Ergebnis gesehen und dem Einbau zugestimmt
- [ ] Bei Widerspruch oder Enthaltung zeigt das Cockpit beide Einschaetzungen am Befund; stimmen beide ueberein, aendert sich nichts an der Anzeige; Test
- [ ] laya stuft nie von selbst herab: ein Blocker des Reviews bleibt ein Blocker, bis Review oder Person es aendern; Test
- [ ] Ohne laya laeuft alles wie sonst; Test
- [ ] Release-Note in core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-22 13:53 · Sascha** — Teamlead 22.12.2026: gestartet auf Wunsch von Alex. Zuerst nur die Messung (DoD 1), kein Eingriff ins Cockpit; dessen Dateien aendern gerade 2AYQY0 und DWWQMQ. Mit den Zahlen als Frage an Alex (DoD 2). HN9YXE/MB7WNH: fuer Worker-Nachrichten lohnt laya nicht; hier ist es eine andere Aufgabe. Umgebung liegt in ~/.local/share/jaira-measure. Hoechstens 4 Modellaufrufe gleichzeitig. Keine Projektnamen oder Texte aus anderen Projekten in Ticket und Commit. Der Commit mit .jaira/lanes/in-progress.md ist vom Teamlead und Absicht: jaira schreibt diese Datei sonst in jedem Worktree neu, und die Aenderung sperrt den Wechsel nach signoff.
- **2026-12-22 14:02 · Sascha** — parent session: uds:/run/user/1000/cc-socks/1003991.sock
- **2026-12-22 14:05 · Sascha** — Messung laeuft in ~/.local/share/jaira-measure/pzda6p (collect.py, prep.py, laya_run.py; laya.log). 1053 eingestufte Befunde aus 137 Tickets aus der git-Historie. Funde beim Sammeln: der Bughunter schreibt sein Urteil in den Satz ('not a blocker: ...', 185 Kanten) - ohne Ausschneiden misst man nur das Abschreiben. Blocker des Reviews schicken das Ticket zurueck, bevor ein Mensch sie sieht: es gibt keine Entscheidung der Person zu einem Blocker, nur zu edge/limit/elsewhere.
- **2026-12-22 14:19 · Sascha** — waiting: laya-Lauf (eigener Hintergrundjob, Maschine ueberlastet, Load 100) since 15:19. Haiku als Vergleich an 158 Befunden fertig (haiku.json, zehn je Aufruf); danach python3 score.py in ~/.local/share/jaira-measure/pzda6p
