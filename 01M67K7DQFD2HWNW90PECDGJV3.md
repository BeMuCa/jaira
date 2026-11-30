---
id: 01M67K7DQFD2HWNW90PECDGJV3
title: "Boards laufen nacheinander: eine Idee wird erst auf einem Board durchdacht, danach startet der Teamlead die Umsetzung als Mini-MVP auf den passenden Boards"
status: ideas
ready: true
creator: berkc
assignee: Berk
goal: "Ein Ergebnis eines Boards (z.B. go auf dem Projektidee-Board) startet ohne Handarbeit die Arbeit auf dem naechsten Board, und der Teamlead orchestriert diese Kette."
context: |-
  Frage von berkc am 31.10.2026 (Punkt 28): 'Gehe die Idee X durch und starte danach mit der Umsetzung eines mini MVPs. Kann ich das jetzt schon machen? Wuerde der Teamlead sich das merken und orchestrieren? auf Ideen-Ticket warten -> danach mit der smallest buildable version mini Tickets starten in den noetigen Boards?'
  Heute: nein. Es gibt keine Uebergabe zwischen Boards; der Teamlead legt Tickets mit 'jaira create --board' von Hand an und merkt sich nichts ueber Sessions hinweg, ausser was auf Tickets steht.
  Verwandt: YA7KW7 (eine Bitte ueber zwei Boards = zwei verlinkte Tickets), CEYMK1 (Projektidee-Board liefert 'zuschnitt' mit 3-7 Schritten), P5ABVR (Hackathon-Pipeline).
definition-of-done: "Brainstorm: Ausloeser (terminale Lane/Feld), wer die Folgetickets anlegt, wie der Teamlead die Kette sieht"
tags:
  - concurrency
blocked-by:
  - 01M67C1CS0YSRBA5PY8KCEYMK1
  - 01M8N517284M0V6Z1YY8DEGZ5T
related:
  - 01M4X5KN18G4VMHQAT10YA7KW7
  - 01M67C1CS0YSRBA5PY8KCEYMK1
  - 01M5GFB5KWABVZVWWDVNP5ABVR
commits: []
created-at: 2026-10-30T23:44:53Z
updated-at: 2026-11-30T04:00:15Z
updated-by: Berk
---

# Boards laufen nacheinander: eine Idee wird erst auf einem Board durchdacht, danach startet der Teamlead die Umsetzung als Mini-MVP auf den passenden Boards

## Definition of Done

- [x] Brainstorm: Ausloeser (terminale Lane/Feld), wer die Folgetickets anlegt, wie der Teamlead die Kette sieht
  proof: Brainstorm-Notiz Teamlead 2026-11-30 am Ticket
- [ ] Der Board-Typ project-idea hat nach human eine Uebergabe-Lane; ein Ideen-Ticket mit 'go' erreicht done erst nach der Uebergabe an mindestens ein Ticket eines anderen Boards; Test
- [ ] jaira-teamlead beschreibt in einem Absatz: Ticket in der Uebergabe-Lane -> je Plan-Schritt ein Ticket mit --follows auf dem passenden Board, Uebergabe schreiben, Idee nach done; ein Test pinnt den Text; Release-Note

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-30 02:40 · Berk** — Brainstorm (Teamlead, 2026-11-30). Antwort auf Berks Frage vom 31.10.: heute nein - nichts merkt sich, dass nach dem 'go' einer Idee noch Tickets auf anderen Boards entstehen muessen.
Ausloeser: nicht die terminale Lane. Ein Ticket in done ist fuer jede Liste erledigt, da schaut niemand mehr hin. Stattdessen steht das Ideen-Ticket nach dem 'go' in einer Uebergabe-Lane (Lane-Art aus DEGZ5T, handover-to) und kommt erst nach done, wenn es an Tickets auf den Bau-Boards uebergeben hat. 'Kette offen' = ein Ticket steht in dieser Lane.
Wer legt die Folgetickets an: der Teamlead, in seinem normalen Durchgang. Er liest ohnehin 'jaira next --per-lane --json' je Board; ein Ticket in der Uebergabe-Lane ist dort Arbeit wie jede andere. Er legt je Plan-Schritt aus der Lane cut ein Ticket an ('jaira create --board <bau-board> --follows <idee>'), schreibt die Uebergabe und zieht die Idee nach done. jaira startet nichts selbst.
Wie der Teamlead die Kette sieht: ueber follows (gibt es) und spaeter 'jaira boards map' (8469F5). Kein Gedaechtnis im Teamlead noetig - es steht auf dem Board, auch nach einem Sessionwechsel.
Kosten: eine Lane mehr im Typ project-idea (CEYMK1) und ein Absatz in core/role/builtin/jaira-teamlead/SKILL.md. Kein neues Kommando. Braucht von DEGZ5T, dass handover-to auch 'irgendein anderes Board' sagen kann (dort als Notiz).
Verworfen: A) ein Hook oder Daemon, der beim Erreichen von done Tickets anlegt - bricht 'kein Runner'. B) 'jaira list --no-followers' als Suchbefehl - ein Befehl mehr, und niemand ruft ihn auf, wenn er nicht weiss, dass er soll. C) nur Skill-Text 'merk dir die Kette' - ueberlebt keinen Sessionwechsel.
Haengt an: CEYMK1 (Typ), DEGZ5T (Lane-Art Uebergabe), und damit an Berks Freigabe des Schnitts in YTE87T.
- **2026-11-30 04:00 · Berk** — Teamlead 2026-11-30: CEYMK1 (feat/ceymk1, signoff) hat die Lanes ideas, sharpen, research, value, cut, human, signoff, done - go/no-go wird in signoff angenommen. Die Uebergabe-Lane dieses Tickets kommt also nach signoff, nicht nach human.
