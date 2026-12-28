---
id: 01M8P4BKHPQAX67KMHAV6VXHQ2
title: "jaira ask lässt eine lesende Lane einmal auf Codex laufen"
status: ideas
ready: true
creator: Berk
assignee: Berk
goal: "critique oder review bekommt eine zweite Meinung von OpenAI, ohne dass jemand etwas kopiert."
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
  Stand 28.12.2026, dieses Ticket ist jetzt der erste kleine Schnitt des Milestones andere-ki-anbieter:
  - Heute läuft jede Lane auf Claude. `show --for-lane --json` liefert schon alles, was ein anderes Modell braucht. Codex kann nur lesend laufen und JSON nach Vorgabe liefern.
  - Berk am 28.12.2026: Ueberall, wo man ein Modell waehlt, soll man auch den Anbieter waehlen koennen, auch pro parallelem Agenten und durch die Agenten-Session.
  - Bauweg im Bericht: ein Anbieter ist ein Eintrag auf dem Rechner (Tool, Modelle, Name des Schluessels). jaira startet das Tool und ruft selbst keine KI-API. Zuerst 'antworten' (Tool liest nur, jaira schreibt), spaeter 'arbeiten'.
  - Berk hat den Bauweg noch NICHT bestaetigt. Vor dem Bau seine Antwort abwarten.
  - Einzelheiten, Befehle je Tool und Quellen: ~/jaira-reports/jaira/2026-12-28/providers.md, Abschnitt "Ticket 1". Die Aufrufe fremder Tools stammen aus deren Doku und liefen hier noch nie.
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
updated-at: 2026-12-28T01:16:12Z
updated-by: Berk
---

# Lanes laufen auf verschiedenen LLM-Anbietern: API-Schluessel fuer OpenAI, Gemini, Grok oder OpenRouter hinterlegen und pro Lane den Anbieter waehlen

## Definition of Done

- [ ] Berk hat den Bauweg aus providers.md bestaetigt (jaira startet ein fremdes Tool, ruft keine KI-API selbst); die Antwort steht als Notiz am Ticket
- [-] Die Lane-Datei kann Anbieter und Modell pro Lane nennen; eine Lane ohne Angabe laeuft wie heute
- [-] API-Schluessel liegen ausserhalb des Repos; ein Test zeigt, dass kein Schluessel in .jaira/ oder einem Commit landet
- [ ] `jaira ask <id> critique --on codex` startet `codex exec --sandbox read-only`, Prompt über stdin. Test mit einem Ersatz-Programm.
- [ ] Nur Felder aus `produces` werden geschrieben. Fehlt eines oder ist die Antwort kein JSON: Exit ungleich 0, Ticket unverändert. Test.
- [ ] Codex fehlt oder ist nicht angemeldet: Die Meldung nennt den Befehl, der hilft.
- [ ] Ein Lauf auf WSL und einer auf nativem Windows ohne Git Bash stehen als Notiz am Ticket.
- [ ] Zeile in den Release-Notes.

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

