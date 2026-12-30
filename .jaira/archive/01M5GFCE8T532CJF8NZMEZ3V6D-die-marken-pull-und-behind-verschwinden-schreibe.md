---
id: 01M5GFCE8T532CJF8NZMEZ3V6D
title: "Die Marken pull und behind verschwinden: Schreiben geht auch ohne Datei, und eine unveraenderte Datei holt jaira von selbst nach"
status: backlog
ready: true
creator: berkc
assignee: ""
goal: "Niemand muss mehr jaira pull tippen, um ein Ticket zu lesen oder zu aendern; die Marken '⇢ pull', '[pull it]', '⇣ pull' und '[behind ref: pull it]' gibt es nicht mehr."
context: |-
  Wunsch von berkc am 22.10.2026: 'the pull it seems useless, throw it out. and regarding the fetching, Shouldnt we just updates the one that we do not work on? because this way we do not see the changes until its done right?'
  Was er loesen will: Board und Datei sollen nie auseinanderlaufen, und Aenderungen anderer sollen sofort sichtbar sein - ohne Handarbeit.
  Warum es die Marken heute gibt (geprueft):
  - '⇢ pull' / '[pull it]' (internal/tui/view.go:767, internal/cli/tickets.go:745): das Ticket liegt nur auf seinem Ref, keine Datei auf der Platte. Schreiben (note, move, dod) wird verweigert: 'on its ref and not on your disk; pull it first'.
  - '⇣ pull' / '[behind ref: pull it]' (K6BGB0, view.go:776): die Datei auf der Platte ist aelter als der Ref. Der 2-s-Takt liest nur Platte und lokale Refs, der 2-min-Fetch aktualisiert nur Refs; die Datei im Arbeitsbaum schreibt jaira nie selbst um, weil sie zum Branch gehoert und ungespeicherte Aenderungen haben kann.
  Loesung, die berkc mit 'nur die aktualisieren, an denen wir nicht arbeiten' meint:
  1. Schreiben auf ein Ticket ohne Datei geht direkt auf den Ref (kein pull noetig). Die Datei braucht man nur, wenn das Ticket mit dem Code committet wird - dann holt jaira sie beim ersten Schreiben in einem Branch, der nach dem Ticket heisst.
  2. Ist die Datei hinter dem Ref UND unveraendert gegenueber HEAD (niemand arbeitet gerade daran), schreibt jaira sie selbst auf den Ref-Stand nach.
  3. Nur wenn die Datei lokale Aenderungen hat UND der Ref weiter ist, bleibt es ein Konflikt - dann eine klare Meldung statt einer Dauermarke.
definition-of-done: jaira note/move/dod/claim auf ein Ticket ohne Datei schreiben auf den Ref; Test in internal/cli
tags:
  - tui
  - concurrency
blocked-by:
  - 01M5MNWJF240306ZVDA41K3RA8
related: []
commits: []
created-at: 2026-10-22T00:15:11Z
updated-at: 2026-12-29T09:30:03Z
updated-by: Sascha
rejected-kind: obsolete
rejected-why: "Schon erledigt mit J1ZPNG. Alex am 2026-12-29 im Chat: 'Тикеты можешь реджектен'."
rejected-by: Sascha
rejected-at: "2026-12-29T09:30:03Z"
---

# Die Marken pull und behind verschwinden: Schreiben geht auch ohne Datei, und eine unveraenderte Datei holt jaira von selbst nach

## Definition of Done

- [ ] jaira note/move/dod/claim auf ein Ticket ohne Datei schreiben auf den Ref; Test in internal/cli
- [ ] Eine Datei, die hinter ihrem Ref liegt und keine lokalen Aenderungen hat, wird beim naechsten Lesen nachgezogen; Test
- [ ] Die Marken '⇢ pull', '[pull it]', '⇣ pull', '[behind ref: pull it]' sind entfernt; nur der echte Konflikt (lokale Aenderung + Ref weiter) meldet sich; Test
- [ ] Release-Note-Zeile in core/release/notes/<ID>.md
- [ ] jaira set und 'jaira dod --add' auf ein Ticket ohne Datei schreiben ebenfalls auf den Ref, ohne eine Datei anzulegen; Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-22 08:13 · Sascha** — Sascha took this ticket over from Berk
- **2026-12-22 08:13 · Sascha** — Entscheidung Alex 22.12.2026: Alex uebernimmt das Ticket von Berk; Start nach 1K3RA8, weil beide den Schreibweg in core/ticket aendern. Neuer Fall vom selben Tag: ein Teamlead legte ein Ticket an und wollte sofort DoD-Punkte und eine Entscheidung nachtragen. 'jaira dod --add' und 'jaira note' lehnten im Haupt-Checkout ab ('pull it first'). Ein pull dort legt eine Kopie an, die den Ref verdeckt. Bis die Worker selbst gepullt hatten, stand die Entscheidung nur im Chat, und sie begannen ohne sie.
- **2026-12-22 17:54 · Sascha** — Beispiel aus einem anderen Projekt, 22.12.2026 17:53 UTC: Accept im Cockpit scheiterte mit 'the ticket file here is older than its ref', Datei von 15:54, Ref von 17:47. Das Cockpit soll vorher selbst ziehen (register.tsx ticketHere), tat es hier nicht; Grund ungeklaert. Verdacht aus dem Code: scheitert das vorherige 'jaira show', gilt die Datei als aktuell und es wird nicht gezogen (diskOf mit leerer Ausgabe). Der zweite Versuch ging durch.
- **2026-12-26 19:43 · Sascha** — Weg B ist beschlossen (Alex 2026-12-26, AMJB8G). J1ZPNG deckt dieses Ticket ab: Schreiben ohne Datei, die Marken 'pull it' und 'behind ref' verschwinden. Nicht abgelehnt, das entscheidet eine Person.
