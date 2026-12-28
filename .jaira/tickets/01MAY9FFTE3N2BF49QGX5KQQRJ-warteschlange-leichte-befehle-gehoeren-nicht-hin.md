---
id: 01MAY9FFTE3N2BF49QGX5KQQRJ
title: "Warteschlange: leichte Befehle gehoeren nicht hinein, und langes Warten faellt auf"
status: critique
ready: true
creator: alex
assignee: Sascha
goal: Ein Befehl von Sekunden wartet nicht hinter Laeufen von Minuten.
context: "Rueckmeldung eines anderen Teamleads vom 2026-12-28. Ob ein Befehl schwer oder leicht ist, raet heute der Worker. Ein Formatierer wartete einmal rund 50 Minuten als Art 'build' in 'jaira queue'."
definition-of-done: "Die Worker- und Tester-Rolle nennen, was nicht in die Schlange gehoert (z.B. Formatierer, Linter einer Datei, einzelne schnelle Tests)"
tags:
  - roles
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T12:19:51Z
updated-at: 2026-12-28T19:22:41Z
updated-by: Sascha
claimed-by: NX2CFP-20755
claimed-at: 2026-12-28T19:16:17Z
executed-by: opus-5-6 medium
outcome-what: "'jaira queue run': kleine Laeufe warten, sobald der naechste grosse Lauf 5 Minuten wartet und neben die laufenden grossen passt (hoechstens 10 Minuten). Eine Warnzeile kommt, wenn ein Befehl dreimal so lange wartet, wie seine Art dauert. Worker- und Tester-Rolle nennen, was nicht in die Schlange gehoert."
outcome-why: "Ein Formatierer stand 50 Minuten als 'build' in der Schlange, und grosse Laeufe wurden von einem Strom kleiner Laeufe ueberholt."
outcome-resolves: "Leichte Befehle laufen direkt, zu langes Warten faellt auf, grosse Laeufe verhungern nicht. Geprueft: Gleichzeitigkeit (Entscheidung faellt weiter unter registry.lock), Fehlerwege (keine neuen), ungewoehnliche Eingaben (nie gemessen, 0 Sekunden, kein Speicherwert der Plattform), Rechte (nichts Neues von aussen)."
---

# Warteschlange: leichte Befehle gehoeren nicht hinein, und langes Warten faellt auf

## Definition of Done

- [x] Die Worker- und Tester-Rolle nennen, was nicht in die Schlange gehoert (z.B. Formatierer, Linter einer Datei, einzelne schnelle Tests)
  proof: core/role/builtin/jaira-worker/SKILL.md:299 und core/role/builtin/jaira-role-tester/SKILL.md, Absatz zu 'jaira queue run' ('What takes seconds does not belong in the queue at all')
- [x] 'jaira queue run' warnt, wenn ein Befehl viel laenger wartet, als er nach frueheren Laeufen dauert, und nennt den Weg ohne Schlange; Test
  proof: core/queue/queue.go:89 (tooLong), internal/cli/queue.go (Meldung 'has waited for ...'); Tests TestTooLong, TestQueueWarnsOfALongWait
- [x] docs/COMMANDS.md und core/release/notes/<ID>.md
  proof: docs/COMMANDS.md:71, core/release/notes/5KQQRJ.md
- [x] Ein grosser Lauf verhungert nicht: wartet er laenger als eine feste Zeit, starten keine kleinen Laeufe mehr vor ihm, bis er dran ist; Test
  proof: core/queue/queue.go:211 (starved), Aufruf :191; Test TestSmallRunsLetAnOverdueHeavyOneGoFirst

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 15:56 · alex** — Gesehen am 2026-12-28 bei E38458: zwei Laeufe der Art 'cockpit' (mit 3 Kernen geplant) warteten seit 15:17 ueber 38 Minuten, waehrend mehrere kleine Go-Laeufe danach starteten.
- **2026-12-28 19:18 · Sascha** — decision (worker 2026-12-28), DoD 4: Der grosse Lauf gilt nach 5 Minuten Wartezeit als ueberfaellig. Dann warten kleine Laeufe, aber nur wenn er ohne die kleinen Laeufe schon Platz haette. Passt er auch ohne sie nicht (ein Video belegt die Kerne), starten kleine weiter: ihr Warten wuerde ihm nicht helfen und widerspraeche dem Ziel. Ein kleiner wartet so hoechstens 10 Minuten: haben die laufenden kleinen bis dahin nicht aufgehoert, ist es ein Dauerlaeufer und Warten nutzt nichts. Das ist enger als der Wortlaut 'keine kleinen Laeufe mehr' - bei der Abnahme bitte ansehen.
- **2026-12-28 19:18 · Sascha** — decision (worker 2026-12-28), DoD 2: 'viel laenger' = dreimal die gemessene Dauer der Art (oder des als schwer gemerkten Befehls). Einmal eine Zeile auf stderr. Ohne Messung keine Warnung.
- **2026-12-28 19:22 · Sascha** — Verworfen: am augenblicklichen Zustand der Maschine messen, ob der grosse Lauf ohne kleine passt. Der Wert schwankt bei jedem Blick (alle 500 ms), ein einziger Blick liesse wieder einen kleinen durch. Es zaehlt nur der geplante Bedarf der laufenden grossen Laeufe.
- **2026-12-28 19:22 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
