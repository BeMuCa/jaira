---
id: 01MAECYZV0ETHTYEM3JRXT42NY
title: "Ein Vorarbeiter auf kleinem Modell entscheidet, ob eine unklare Worker-Nachricht den Teamlead weckt"
status: backlog
ready: true
creator: Sascha
assignee: ""
goal: "Pro Board laeuft ein guenstiger Agent, der dem Teamlead abnimmt, was keine Entscheidung ist. Der Teamlead bleibt das Gespraech mit der Person."
context: |-
  Der Filter im Cockpit (W4KK5T) erkennt klare Faelle ohne Modell. Uebrig bleiben unklare Nachrichten und Fragen, deren Antwort schon in einer Regel steht. Beides weckt heute den teuren Teamlead.
  Idee von Alex, Entscheidung 22.12.2026: Filter und Vorarbeiter werden beide gebaut, und bei unklaren Nachrichten entscheidet Haiku, ob sie den Teamlead wecken.
  Rahmen: eigener Herdr-Tab, einer pro Board. Kein Subagent, denn der stirbt mit der Teamlead-Session und hat keine Adresse.
  Er entscheidet nichts, was Abwaegung braucht. Beispiel: eine Bughunt-Schleife nach Runde 3 beenden, das brauchte zweimaliges Lesen der Befunde.
  Stehende Worker bemerkt das Cockpit per Timer (W4KK5T), nicht der Vorarbeiter.
  Vor dem Bauen im Plan klaeren: wie Nachrichten zu ihm kommen (Weiterleitung durch das Cockpit oder Adresse ueber spawn.sh --parent) und welche Fragen er selbst beantworten darf. Die Liste der Regeln bestaetigt Alex.
  NV33JM streicht die Rolle jaira-dispatcher (ein Agent pro Ticket). Der Vorarbeiter ist einer pro Board und darf sie nicht wieder einfuehren.
definition-of-done: "Eine Rolle Vorarbeiter laeuft in eigenem Tab auf Haiku, genau einmal pro Board, und ueberlebt das Ende der Teamlead-Session; Test fuer den Start"
tags:
  - cockpit
blocked-by:
  - 01MAECYV6X7JPTVMR5TYW4KK5T
  - 01MAEDCP4HME4110PWX62AYQY0
  - 01MAEEB7HA1E7XJGTN3MHN9YXE
related: []
follows: 01MAECYV6X7JPTVMR5TYW4KK5T
commits: []
created-at: 2026-12-22T08:12:53Z
updated-at: 2026-12-22T10:54:00Z
updated-by: Sascha
rejected-kind: wontfix
rejected-why: "Not needed: across 1634 worker messages from six projects only 11 fit a foreman, all of them disputed (MB7WNH). Unclear messages are read by Haiku inside the cockpit filter instead (DWWQMQ)."
rejected-by: Sascha
rejected-at: "2026-12-22T10:54:00Z"
---

# Ein Vorarbeiter auf Haiku sortiert unklare Worker-Nachrichten und beantwortet mechanische Fragen

## Definition of Done

- [ ] Eine Rolle Vorarbeiter laeuft in eigenem Tab auf dem Modell, das der Benchmark waehlt (Vorgabe Haiku), genau einmal pro Board, und ueberlebt das Ende der Teamlead-Session; Test fuer den Start
- [ ] Unklare Nachrichten gehen an ihn; er weckt den Teamlead oder legt sie ab, und jede Entscheidung ist im Cockpit nachlesbar (Entscheidung Alex 22.12.2026)
- [-] Er beantwortet nur Fragen, fuer die eine geschriebene Regel in seiner Rolle steht, und notiert Antwort und Regel am Ticket; alles andere geht wortgleich an den Teamlead
  proof: Entscheidung Alex 22.12.2026: der Vorarbeiter antwortet vorerst nicht
- [-] Alex hat die Liste der Regeln bestaetigt
  proof: Entscheidung Alex 22.12.2026: der Vorarbeiter antwortet vorerst nicht
- [ ] 'needs you' geht nie ueber ihn, sondern direkt an den Teamlead; Test
- [ ] Laeuft kein Vorarbeiter oder antwortet er nicht, weckt die Nachricht den Teamlead; Test
- [ ] Der Teamlead kann eine Zusammenfassung mit einer Zeile pro Ticket abrufen
- [ ] Release-Note in core/release/notes/<ID>.md
- [ ] Der Vorarbeiter fuehrt ein Tagesjournal ausserhalb des Repos (eine Zeile pro Ereignis, nur anhaengen, nach 14 Tagen geloescht); der Teamlead liest daraus Weitergeleitetes und selbst Entschiedenes seit dem letzten Blick; Test
- [ ] Ein neu gestarteter Vorarbeiter macht am gespeicherten Stand weiter: letzte Nachricht, offene Weiterleitungen; Test
- [-] Fragen der Worker, auch mit Optionen, gehen zuerst an den Vorarbeiter; ohne passende geschriebene Regel gibt er sie sofort und wortgleich an den Teamlead weiter, keine bleibt liegen; Test (Entscheidung Alex 22.12.2026)
  proof: Entscheidung Alex 22.12.2026: der Vorarbeiter antwortet vorerst nicht
- [ ] Der Vorarbeiter beantwortet keine Fragen und schreibt keinem Worker; er entscheidet nur wecken oder ablegen, und im Zweifel weckt er; Test (Entscheidung Alex 22.12.2026)
- [ ] Fragen der Worker gehen direkt an den Teamlead, nicht ueber den Vorarbeiter; Test (Entscheidung Alex 22.12.2026)
- [-] Ein Benchmark auf echten, anonymisierten Worker-Nachrichten mit Markierung vergleicht Regeln ohne Modell, Haiku und laya; Pflicht: keine uebersehene Frage, danach zaehlen unnoetige Weckrufe; das Ergebnis steht am Ticket (Entscheidung Alex 22.12.2026)
  proof: eigenes Ticket HN9YXE
- [ ] Der Teamlead oder die Person kann eine falsche Entscheidung im Journal markieren; die Markierungen sind die Beispiele fuer den Benchmark
- [ ] Ist der Prompt-Cache des Vorarbeiters abgelaufen, startet er frisch aus dem Journal, statt den alten Kontext neu zu schreiben; Test (Entscheidung Alex 22.12.2026)
- [-] Erster Versuch vor dem Bau des Vorarbeiters: laya bewertet echte Worker-Nachrichten und Fragen danach, was zum Teamlead muss und was der Vorarbeiter uebernehmen koennte; es wird nur gemessen, nichts danach verschickt; Ergebnis am Ticket (Entscheidung Alex 22.12.2026)
  proof: eigenes Ticket HN9YXE
- [ ] laya ist eine freiwillige Ergaenzung und wird ueber uv installiert; ohne uv oder laya laeuft alles wie sonst; Test (Entscheidung Alex 22.12.2026)
- [ ] Haiku heisst immer die neueste Haiku-Version (heute 5.5, spaeter die naechste), ueber den Alias statt einer festen Versionsnummer; nie 4.5. Das tatsaechlich benutzte Modell steht im Ergebnis bzw. im Journal (Entscheidung Alex 22.12.2026)

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-22 08:13 · Sascha** — Idee von Alex 22.12.2026, ueber eine andere Teamlead-Session weitergegeben: Journal pro Tag und Stand fuer den Neustart. Vorschlag dazu: ~/.jaira/foreman/<board>/<YYYY-MM-DD>.jsonl mit Zeit, Ticket, Art (progress, nudged, decided-by-rule, escalated), kurzem Text, Worker; daneben state.json. Nicht in einem Temp-Ordner, denn den leert ein Neustart. Nie committen: Wichtiges steht als Notiz am Ticket. Im Plan klaeren: gibt es schon einen Ordner pro Board, den man mitnutzt, und zeigt das Cockpit das Journal an.
- **2026-12-22 08:17 · Sascha** — Entscheidung Alex 22.12.2026: Alex hat die Gesamtidee bestaetigt. Fragen der Worker gehen zuerst an den Vorarbeiter, nur 'needs you' geht an ihm vorbei direkt zum Teamlead. Bekanntes Risiko: irrt er sich, erreicht eine Frage die Person nicht; deshalb im Zweifel weitergeben und jede eigene Antwort ins Journal.
- **2026-12-22 08:23 · Sascha** — Entscheidung Alex 22.12.2026: Reihenfolge ist Filter (W4KK5T), dann Fragen im Cockpit (2AYQY0), dann der Vorarbeiter. Fragen, die er weitergibt, nutzen das Format aus 2AYQY0.
- **2026-12-22 08:31 · Sascha** — Entscheidung Alex 22.12.2026, ersetzt die vom selben Tag: der Vorarbeiter antwortet vorerst niemandem, weil ein kleines Modell sich irren kann. Er sortiert nur Unklares; Fragen gehen direkt an den Teamlead. Antworten kommen spaeter, Regel fuer Regel, wenn der Benchmark es traegt. Reicht der Filter ohne Modell, entfaellt das Modell. Kandidat laya (https://github.com/nandhakishorm/laya): laeuft lokal, waehlt nur unter festen Antworten, lernt aus Beispielen, meldet Unsicherheit (abstain). Braucht Python und Modelldateien, darf also hoechstens eine freiwillige Ergaenzung sein, denn jaira ist eine einzelne Binary. Bisher nur die README gelesen, nichts ausprobiert.
- **2026-12-22 08:32 · Sascha** — Entscheidung Alex 22.12.2026: laya kommt ueber uv, damit niemand Python selbst einrichten muss. Erster Versuch ist die Frage: was muss zum Teamlead, was reicht beim Vorarbeiter. Der Vorarbeiter antwortet weiterhin nicht; der Versuch misst nur, ob man ihm das spaeter zutrauen kann.
