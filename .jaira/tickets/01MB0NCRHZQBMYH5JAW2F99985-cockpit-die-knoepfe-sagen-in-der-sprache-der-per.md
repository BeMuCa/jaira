---
id: 01MB0NCRHZQBMYH5JAW2F99985
title: "Cockpit: die Knoepfe sagen in der Sprache der Person, was beim Druck passiert"
status: todo
ready: true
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
updated-at: 2026-12-30T00:28:12Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-4145112
claimed-at: 2026-12-29T22:39:06Z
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
- [ ] seen by a person: the cockpit band and the Acceptance pane with language Russisch in a narrow terminal window: buttons wrap, none is cut, the wording is understandable

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 22:38 · Sascha** — Teamlead 2026-12-29 (Alex away, usage limit short): branched from feat/1ckbk7. Put the list old button -> new text -> effect (EN/DE/RU) on the ticket so Alex can read it in the morning; build it then without waiting. Subagents on sonnet, mechanical ones on haiku. Correct blockers only, edges become notes. Only touched tests, through 'heavy'; the whole suite runs once in the batch PR. Push your branch to origin, open no PR.
- **2026-12-29 22:39 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 22:40 · Sascha** — BUTTON LIST (old -> EN / DE / RU : what a press does). <lane> = jaira lane name, never translated.
Band:
1. Acceptance -> View acceptance / Abnahme ansehen / Посмотреть приёмку : only opens the acceptance pane
2. Read explanation -> Read the explanation / Erklärung lesen / Читать объяснение : opens the explanation on the ticket
3. Answer -> Answer question / Frage beantworten / Ответить на вопрос : opens the open question with its options
4. Discuss -> Talk it over / Im Chat besprechen / Обсудить в чате : opens a chat about the question
5. Read decision -> Read the decision / Entscheidung lesen / Читать решение
6. +N more, show fewer -> +N more, show fewer / +N weitere, weniger zeigen / ещё N, свернуть
7. Overview -> Board overview / Board-Übersicht / Обзор доски : opens the overview
8. Update -> Update jaira / jaira aktualisieren / Обновить jaira : shows what an update changes, asks again
9. Dismiss -> Skip this release / Release überspringen / Пропустить этот релиз
10. Back, Phone, Away -> I'm back, I'm on phone, I'm away / Ich bin zurück, Ich bin am Telefon, Ich bin weg / Я здесь, Я на телефоне, Меня нет ; '... everywhere / überall / везде' for all projects
11. threads: N open question(s), M left lying -> N open questions, M left / N offene Fragen, M liegen / вопросов: N, отложено: M : opens the questions
Acceptance pane:
12. Execute (accept) -> Accept → <lane> / Abnehmen → <lane> / Принять → <lane> : moves the ticket on (the only button that accepts)
13. Execute (give back) -> Give back → <lane> / Zurück an <lane> / Вернуть в <lane> : ticket goes back to the worker
14. Execute (open question) -> Send the answer / Antwort senden / Отправить ответ : answer goes to the worker
15. ok / fix / ticket -> leave it / fix now / new ticket ; so lassen / jetzt beheben / neues Ticket ; оставить / исправить / новый тикет
16. ? -> Why it matters / Warum wichtig? / Почему это важно : one-sentence reason under the note
17. Explain all -> Explain the notes / Notizen erklären / Объяснить замечания : a chat explains the review
18. Translate, Original -> Translate ticket, Show original / Ticket übersetzen, Original zeigen / Перевести тикет, Показать оригинал
19. Close -> Close / Schließen / Закрыть
Questions pane:
20. Answer in the chat… -> Answer in the chat… / Im Chat antworten… / Ответить в чате…
21. x done -> Drop this question / Frage verwerfen / Убрать вопрос : the question is closed without an answer
Kept English on purpose: the page on the phone (jaira web), toasts after a press, the overview tabs, the cold-cache and upgrade dialogs.
- **2026-12-29 22:52 · Sascha** — waiting: cockpit plugin tests (claude plugin test, background) since 22:43
- **2026-12-29 23:25 · Sascha** — Board tests do not fit one 600s run on this loaded machine (load 12): run them split into 5 files in a copy (scratch probe), one after another; 5000ms timeouts are load. waiting: that run since 23:26
- **2026-12-30 00:28 · Sascha** — correction to the button list: DE for 'overview' is 'Board-Übersicht öffnen' (2-4 words). waiting: split board test run since 00:28
