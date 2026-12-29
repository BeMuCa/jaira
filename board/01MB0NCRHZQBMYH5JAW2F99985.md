---
id: 01MB0NCRHZQBMYH5JAW2F99985
title: "Cockpit: die Knoepfe sagen in der Sprache der Person, was beim Druck passiert"
status: backlog
ready: false
creator: Sascha
goal: "Wer das Cockpit zum ersten Mal sieht, versteht jeden wichtigen Knopf und die Abnahme, ohne jemanden zu fragen."
context: |-
  Berk am 2026-12-29, ueber Alex: im Cockpit sind alle Knoepfe unverstaendlich, die Abnahme auch. Alex sah dasselbe bei 'Back' (1CKBK7).
  Alex dazu: 'я бы даже сделал его мульти язычным. ну главные кнопки зависят от языка'.
  Heute sind alle Texte englisch und stehen an einer Stelle: core/mod/builtin/jaira-cockpit/hooks/texts.ts. Oben in der Datei steht ausdruecklich 'in English whatever the language'; das ist mit Alex' Wort ueberholt.
  Die Sprache der Person gibt es schon: "language" in ~/.jaira/settings.json, heute nur fuer Uebersetzungen genutzt.
  Beispiele, die nichts erklaeren: 'Execute', 'fix', 'ticket', 'Give back', 'Acceptance', 'Hunt', 'x done'.
definition-of-done: "Eine Liste aller Knoepfe mit altem und neuem Text und dem, was der Druck ausloest, steht im Ticket; Alex sieht sie vor dem Umbau (decision Alex 2026-12-29)"
tags:
  - cockpit
  - acceptance
blocked-by: []
related: []
follows: 01MB0N2EDDK5354YX23Z1CKBK7
commits: []
created-at: 2026-12-29T10:26:33Z
updated-at: 2026-12-29T10:27:44Z
updated-by: Sascha
---

# Cockpit: die Knoepfe sagen in der Sprache der Person, was beim Druck passiert

## Definition of Done

- [ ] Eine Liste aller Knoepfe mit altem und neuem Text und dem, was der Druck ausloest, steht im Ticket; Alex sieht sie vor dem Umbau (decision Alex 2026-12-29)
- [ ] Jeder Hauptknopf nennt die Folge in zwei bis vier Worten; Abnehmen und Zurueckgeben sagen, wohin das Ticket geht; Test
- [ ] Die Hauptknoepfe und die Abnahme erscheinen in der Sprache aus settings.json: Deutsch, Russisch, Englisch; jede andere oder keine ergibt Englisch; Test, der bei einem fehlenden Text scheitert
- [ ] Worte, die das Cockpit oder die Agenten auswerten (Status:, ok, fail, Lane-Namen, 'needs you:'), bleiben unveraendert; Test
- [ ] Lange Texte passen auch in ein schmales Fenster; Test mit der laengsten Sprache
- [ ] core/shipped/shipped.sha256 stimmt; core/release/notes/<ID>.md
- [ ] Ein Knopf, der nur etwas oeffnet, heisst nicht wie eine Entscheidung: die Abnahme oeffnet 'Abnahme ansehen' / 'посмотреть приёмку', 'Abnehmen' steht nur auf dem Knopf, der wirklich abnimmt; Test (decision Alex 2026-12-29)

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

