---
id: 01M8P4BKHPQAX67KMHAV6VXHQ2
title: "Lanes laufen auf verschiedenen LLM-Anbietern: API-Schluessel fuer OpenAI, Gemini, Grok oder OpenRouter hinterlegen und pro Lane den Anbieter waehlen"
status: ideas
ready: true
creator: Berk
assignee: Berk
goal: "Eine Lane kann auf einem anderen LLM-Anbieter als Claude laufen, und man waehlt pro Lane, welcher Anbieter und welches Modell sie bearbeitet."
context: |-
  Heute laeuft jede Lane ueber Claude; die Lane-Datei kennt nur eine Stufe (tier: cheap/strong), keinen Anbieter.
  Berks Idee vom 30.11.: in einer Session API-Schluessel hinterlegen, direkt fuer OpenAI, Gemini, Grok usw., oder allgemein eine OpenRouter-Schnittstelle, ueber die man dann Modelle auswaehlt.
  Beispiele: critique laeuft ueber OpenAI, alles andere ueber Claude. Oder: optimize einmal ueber OpenAI und einmal ueber Gemini, der Rest ueber Grok.
  Nutzen: ein zweites Modell eines anderen Herstellers sieht andere Fehler (zweite Meinung im Review/critique), und man kann Kosten pro Lane steuern.
  Offen und vor dem Bauen zu klaeren:
  - wo die Schluessel liegen (nie im Repo, nie in .jaira/ - das Board ist oeffentlich und git-synchron)
  - ob jaira die API selbst ruft oder nur sagt, welcher Agent/CLI die Lane faehrt (jaira hat keinen Runner; heute faehrt eine Claude-Session die Lane)
  - wie 'optimize auf zwei Anbietern' zu FSPJP9 (agents: N) passt
  Verwandt: CXH98W (Modell fuer Orchestrator/Worker in den Settings), 5N5T89 und HT600Q (Modell pro Lane), Q9F9W4 (Installer erkennt den Coding-Agenten).
definition-of-done: "Brainstorm hat entschieden, ob jaira die Anbieter-API selbst ruft oder einen fremden Agenten/CLI startet, und das am Ticket begruendet"
tags:
  - lanes
blocked-by: []
related:
  - 01M658C7SP4V29E95574CXH98W
  - 01M801787RYHKA0RC91M5N5T89
  - 01M803BW9Q21K6F982HTHT600Q
  - 01M6EYADS6Z2KGYE03T8Q9F9W4
commits: []
created-at: 2026-11-30T11:45:02Z
updated-at: 2026-12-28T01:15:50Z
updated-by: Berk
---

# Lanes laufen auf verschiedenen LLM-Anbietern: API-Schluessel fuer OpenAI, Gemini, Grok oder OpenRouter hinterlegen und pro Lane den Anbieter waehlen

## Definition of Done

- [ ] Brainstorm hat entschieden, ob jaira die Anbieter-API selbst ruft oder einen fremden Agenten/CLI startet, und das am Ticket begruendet
- [ ] Die Lane-Datei kann Anbieter und Modell pro Lane nennen; eine Lane ohne Angabe laeuft wie heute
- [ ] API-Schluessel liegen ausserhalb des Repos; ein Test zeigt, dass kein Schluessel in .jaira/ oder einem Commit landet

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

