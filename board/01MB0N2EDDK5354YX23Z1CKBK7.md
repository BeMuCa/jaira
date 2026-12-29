---
id: 01MB0N2EDDK5354YX23Z1CKBK7
title: "Nach 'weg' fragt jaira: Bist du zurueck? Ja / Teamlead bleibt am Steuer"
status: backlog
ready: false
creator: Sascha
goal: "Wer 'weg' war und wiederkommt, wird in klaren Worten gefragt und muss keine Knoepfe deuten."
context: |-
  Alex am 2026-12-29 vor der Zeile 'Where you are: away [ Back ] [ Back everywhere ]': 'путает что нажать?'
  'Back' liest sich wie 'zurueck zur vorigen Seite'. Dass der eine Knopf nur dieses Projekt meint und der andere alle, steht nirgends.
  Texte: core/mod/builtin/jaira-cockpit/hooks/texts.ts (setBack, setBackAll), dasselbe im Web unter features/set-away. 3YBZEQ aendert dieselben Dateien, darum erst danach.
definition-of-done: "Die Knoepfe heissen nach dem, was sie tun, zum Beispiel 'I am here' und 'I am here, all projects'; Cockpit und Web gleich, in allen Sprachen; Test"
tags:
  - cockpit
  - web
blocked-by: []
related: []
follows: 01MAY9KGR6AYHJGYPK123YBZEQ
commits: []
created-at: 2026-12-29T10:20:55Z
updated-at: 2026-12-29T10:26:06Z
updated-by: Sascha
---

# Knoepfe 'Back' und 'Back everywhere' sagen, was sie tun

## Definition of Done

- [ ] Statt 'Where you are: away [ Back ] [ Back everywhere ]' steht eine Frage mit zwei Antworten: 'Bist du zurueck?' - 'Ja, ich bin da' / 'Nein, der Teamlead bleibt am Steuer'; Cockpit und Web gleich, in allen Sprachen; Test (decision Alex 2026-12-29)
- [ ] 'Ja' gilt fuer alle Projekte, in denen man weg ist, und die Frage nennt sie; einen zweiten Knopf dafuer gibt es nicht; Test
- [ ] core/shipped/shipped.sha256 stimmt; core/release/notes/<ID>.md
- [ ] Schreibt die Person, waehrend sie weg ist, erscheint dieselbe Frage. 'Nein' laesst 'weg' und die Vollmacht aus 3YBZEQ, falls eingeschaltet, bestehen, auch wenn sie weiter schreibt; es schaltet die Vollmacht nie neu ein. Ohne Antwort bleibt es wie heute: die Nachricht beendet 'weg'; Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 10:26 · Sascha** — Alex 2026-12-29 im Chat: 'не понятно. наверно спросить ты вернулcя? да или оставить тимлида за главным'. Der alte Vorschlag mit neuen Knopfnamen ist damit verworfen.
