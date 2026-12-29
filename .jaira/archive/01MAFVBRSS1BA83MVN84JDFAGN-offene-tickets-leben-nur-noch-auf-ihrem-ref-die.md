---
id: 01MAFVBRSS1BA83MVN84JDFAGN
title: "Offene Tickets leben nur noch auf ihrem Ref; die Datei im Repo entsteht erst zum PR, nach signoff"
status: ideas
ready: false
creator: Sascha
assignee: ""
context: |-
  Idee (Alex und Berk, 22.12.2026): offene Tickets sollen ganz aus den Dateien im Repo heraus und nur noch auf ihrem Ref leben. Das ist Weg B aus AMJB8G, dort steht die ganze Abwaegung.
  Was heute stoert: ein Ticket liegt zweimal, als Datei im Checkout und auf dem Ref. Die Datei haengt hinterher, Befehle lehnen ab ('pull it first'), und Kopien verdecken den neuen Stand.
  Regel von Alex: die Ticket-Datei im Repo wird immer erst erzeugt, wenn das Ticket signoff erreicht hat, und zwar von dem, der den PR erstellt, und von der CI. So steht das Ticket weiter im PR und auf GitHub.
  Gedanke dazu, noch nicht entschieden: wer den PR erstellt (jaira-role-pr, Cockpit, Mensch), schreibt die Datei aus dem Ref in den Branch; die CI prueft, dass sie da ist und zum Ref passt. Die CI selbst schreiben zu lassen geht bei PRs aus einem Fork nicht ohne weiteres, ihr Token darf dort nicht in den Branch schreiben.
  Erster Schritt, bevor etwas umgebaut wird: ein kleiner Versuch (T3 in AMJB8G). Ist ein Schreibvorgang lokal sofort sichtbar, auch ohne Netz, und machen aeltere jaira-Versionen auf demselben Board nichts kaputt? Scheitert er, faellt die Idee in dieser Form.
  Offene Fragen: Was passiert mit einem Board ohne git oder ohne Remote? Reicht 'jaira edit' als Ersatz fuer das Bearbeiten der Datei von Hand? Was geschieht mit der Datei, wenn ein Ticket nach signoff zurueckgegeben wird? Wie kommen vorhandene Ticket-Dateien verlustfrei auf den Ref? Der Satz 'Storage: Markdown with frontmatter, inside the repo' in CLAUDE.md muss angepasst werden.
  Betroffen: 1K3RA8 faellt dadurch voraussichtlich weg, EZ3V6D zum groessten Teil. FYHJ39 bleibt noetig.
tags:
  - concurrency
  - cli
  - ci
blocked-by: []
related: []
follows: 01M5GFB0CEC5NVDXHQWSAMJB8G
commits: []
created-at: 2026-12-22T21:43:47Z
updated-at: 2026-12-29T09:30:08Z
updated-by: Sascha
rejected-kind: obsolete
rejected-why: "Erledigt mit CFN1YW (Version 0.8.7). Alex am 2026-12-29 im Chat: 'Тикеты можешь реджектен'."
rejected-by: Sascha
rejected-at: "2026-12-29T09:30:08Z"
---

# Offene Tickets leben nur noch auf ihrem Ref; die Datei im Repo entsteht erst zum PR, nach signoff

## Definition of Done

- [ ] <A checkable statement, readable by someone who was not here>

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-22 21:46 · Sascha** — Plan fuer den 23.12.2026 (Alex): zuerst Alex' Einwaende sammeln und den Plan von vorn durchgehen, vorher nichts bauen, auch den Versuch nicht. Dann: 1. Weg B bestaetigen oder aendern; 2. die offenen Fragen aus dem Kontext beantworten; 3. Berks Antwort einholen; 4. erst danach den Versuch starten; 5. nach dem Versuch in Tickets schneiden und ueber 1K3RA8 und EZ3V6D entscheiden.
- **2026-12-26 19:43 · Sascha** — Weg B ist beschlossen (Alex 2026-12-26, AMJB8G). CFN1YW deckt diese Idee ab, mit einer Aenderung: die Datei entsteht bei jedem Commit als Abzug des Refs, nicht erst ab signoff. MHERA9 baut den Versuch aus. Nicht abgelehnt, das entscheidet eine Person.
