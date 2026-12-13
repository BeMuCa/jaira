---
id: 01M4X5KRHB3FMQDH04Z1YTE87T
title: "Zwei Worker treffen sich auf einem Join-Board und einigen sich, wie ihre Teile zusammenpassen"
status: human
ready: true
creator: BeMuCa
assignee: BeMuCa
goal: "Brauchen zwei verlinkte Tickets eine gemeinsame Entscheidung (Schnittstelle, Reihenfolge), treffen sich ihre Worker auf einem Join-Board, diskutieren und schreiben das Ergebnis auf beide Tickets"
context: |-
  Was heute fehlt: Zwei Agenten an zusammengehoerenden Tickets haben keinen Ort, an dem sie gemeinsam entscheiden. Jeder entscheidet fuer sich, und die Teile passen am Ende nicht.
  Berks Idee vom 14.10.: 'Man koennte auch einbauen, dass sich die beiden Worker auf einem Join-Board treffen, wo beide Agenten durch Diskussion entscheiden, was der beste Weg ist, sich zu vereinen, oder Sachen diskutieren.'
  Beispiel: Import-Button (ui-Board) und S3-Upload (backend-Board) einigen sich auf Endpunkt, Dateigroesse und Fehlerfaelle.
  Offen fuer brainstorm: ist das Join-Board ein eigenes Board mit Lanes (vorschlagen, einwenden, entscheiden) oder ein gemeinsames Ticket? Wer entscheidet bei Uneinigkeit (Mensch in der human-Lane)?
  Haengt an S0EG0M (mehrere Boards) und am Ticket fuer verlinkte Tickets mit Beruehrungspunkt.
definition-of-done: "Design als Spec, von Berk freigegeben: Form des Join-Boards, wer es startet, wie eine Einigung festgehalten wird, was bei Uneinigkeit passiert"
tags: []
blocked-by: []
related:
  - 01M4X5JKRN4AV3KX56SES0EG0M
commits: []
created-at: 2026-10-14T12:18:51Z
updated-at: 2026-12-13T22:37:37Z
updated-by: Berk
claimed-by: teamlead-lane-graph
claimed-at: 2026-11-23T22:45:37Z
question: "Join/Diskussion/Uebergabe (YTE87T): welchen Schnitt bauen? Entwurf in der Notiz 'Brainstorm 2'. A) alles in Reihenfolge: Uebergabe (YA7KW7, laeuft schon) -> Lane-Art Uebergabe DEGZ5T -> Join VBYDNG -> Diskussion mit agree NB5M9V -> boards map 8469F5 -> Board Map TUI 3N0AP8 -> Kind-Tickets GCCHN4. Kosten: 5 Lane-Schluessel, 2 Kommandos, 6 Tickets. B) nur Uebergabe + Join + Board Map (ohne Diskussion, ohne Kind-Tickets): 3 Schluessel, 4 Tickets; Diskussion bleibt Handarbeit ueber Uebergaben. C) nur YA7KW7, Rest liegen lassen, bis zwei Boards im echten Betrieb laufen. Dazu drei Einzelfragen: 1) Join-ID = Handle des wartenden Tickets, keine eigene ID - ok? 2) Uebergabe traegt vorerst Text oder ein Ticket, keine Datei (Dateien erst mit FCMP17) - ok? 3) Parallele Lanes: status bleibt eine Lane, parallel = Kind-Tickets + Join, fuer dein optimize-Beispiel sofort agents: 3 plus Skill im selben Prompt - ok? Empfehlung: A, und 1-3 ja."
round: 2
back-from: human
back-by: person
back-count: 1
---

# Zwei Worker treffen sich auf einem Join-Board und einigen sich, wie ihre Teile zusammenpassen

## Definition of Done

- [ ] Design als Spec, von Berk freigegeben: Form des Join-Boards, wer es startet, wie eine Einigung festgehalten wird, was bei Uneinigkeit passiert
- [ ] Zwei Worker an verlinkten Tickets koennen auf dem Join-Board Vorschlaege austauschen; die Einigung steht danach auf beiden Tickets; Test
- [ ] Ohne Einigung landet die Frage in der human-Lane statt still entschieden zu werden

## Options

- [x] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-23 22:45 · BeMuCa** — Brainstorm (Teamlead, 2026-11-23). Was der Code zeigt: mehrere Boards je Repo gibt es (S0EG0M, done; .jaira/boards/<name>/ mit eigenen Lanes), Tickets kennen related und blocked-by, Loops mit max-rounds und die human-Lane mit Frage gibt es. Es fehlt nur der Ort und die Regel, wer dort wann schreibt. jaira startet keine Agenten - 'treffen' heisst: beide Worker schreiben nacheinander auf dasselbe Ticket.
Weg A - Join-Board: ein Board 'join' mit drei Lanes vorschlagen -> antworten -> geeinigt; antworten hat rejects-to vorschlagen mit max-rounds 3. Ein Join-Ticket (related zu beiden, beide blocked-by darauf) laeuft durch. Wer zuerst an den Beruehrungspunkt kommt, legt es an. Nach 3 Runden ohne Einigung greift die bestehende Loop-Grenze und es geht mit Frage in human. Bei 'geeinigt' schreibt der Worker die Einigung als Notiz auf beide Tickets. Kosten: ein mitgeliefertes Board mit 3 Lane-Dateien und ein Absatz im Worker-Skill, fast kein neuer Binary-Code; im Lane-Graph (WFHPZT) von selbst sichtbar. Gibt auf: nichts Erzwungenes - dass die Notiz auf beiden Tickets landet, steht im Prompt, kein Gate prueft es.
Weg B - wie A, plus ein Kommando 'jaira agree <join-id>', das die Einigung auf beide Tickets schreibt und die blocked-by loest, und ein Gate, das 'geeinigt' ohne das ablehnt. Kosten: ein Kommando, ein Gate, Tests. Gibt: DoD 2 ('steht danach auf beiden Tickets') ist geprueft statt erhofft.
Weg C - kein Board, nur ein gemeinsames Ticket in den normalen Lanes mit Notizen. Am kleinsten; aber die Runden sind nicht sichtbar, es gibt keine Grenze, und im Graph erscheint nichts - das Gegenteil von dem, was Berk am 14.10. und 23.11. beschrieben hat.
Empfehlung: B, in zwei Schritten gebaut (erst A als Lanes und Skill-Text, dann agree und Gate). DoD 1 verlangt Berks Freigabe der Form - deshalb human. Nicht am Code geprueft: ob blocked-by ueber Boardgrenzen hinweg greift.
- **2026-11-30 02:31 · Berk** — Antwort Berk 30.11.2026 (woertlich): 'Ich meinte eher dass es eine lane gibt wo die beiden dann diskutieren. Oder auch eine Lane wo einfach der board A worker dem Board B Worker was uebergeben kann. zb ein artifakt (koennte auch ein anderes ticket dafuer existieren)' / 'so boards scheint aber auch eine gute idee zu sein. Man koennte dann zb 4 boards kombinieren board A und board B werden kombiniert durch die join lane und dann folgt board C als kombination. Man sollte aber auch einzelne Join lanes haben koennen, die man zur runtime so einstellen kann dass sie von einem bestimmten Board den Output reingejoined bekommen. zb haben wir board a, ueber join lane kommt ein artifact von board b rein und dann geht board a weiter. fuer board b war das zb eine lane bei der man ein artifact zb uebergeben hat an das board a, und dann gehts in board b auch weiter mit anderen lanes. Das soll umsetzbar sein, und in der board map view dann schoen visualisierbar per graphs.' Frueher (24.11.): die Join-Lane legt fest, auf wie viele Agenten sie wartet (Fan-out davor) und optional aus welchen Lanes sie kommen; dafuer eine Join-ID. Damit: weder A/B/C allein - neuer Brainstorm: Diskussions-Lane, Uebergabe-Lane (Artefakt von Board A an Board B), Join-Lane mit Quelle zur Laufzeit, Join-Boards (A+B -> C).
- **2026-11-30 02:36 · Berk** — Brainstorm 2 (Teamlead, 2026-11-30) - Schnitt fuer Berks Antwort vom 30.11.

Weitere Wuensche Berk 30.11. (woertlich, standen noch nicht hier): 'Wir koennten die Lane-Graph-Sicht mit der Multi-Board-Geschichte kombinieren. Die Multi-Board-Sicht zeigt die aktiven Boards als Liste oder in einer groesseren Ansicht, wo man die Lane-Graphs pro Board sieht und wie sie ueber Join-, Discuss-Lanes usw. kombiniert sind.' Und: 'Kann man 2 Lanes parallel ansetzen?' (Beispiel: 3 Agenten drehen die optimize-Schleife, daneben laeuft eine Skill-Lane mit einem optimize-Skill).

Was der Code heute kann (am 30.11. geprueft, jaira 0.6.1 auf einem Wegwerf-Board):
- blocked-by greift ueber Boardgrenzen: ein Ticket auf Board ui mit blocked-by auf ein Ticket auf default wird beim Move abgelehnt ('blocked by ... not a terminal lane').
- 'jaira show <id> --for-lane' reicht nur Felder des eigenen Tickets (input-requires). Nichts von einem verlinkten Ticket kommt an - auch keine Notiz, die man dort hinterlaesst.
- Ein Ticket hat genau eine Lane (status). Eine Lane kennt keine Art: core/lane/lane.go hat agentic, rejects-to, max-rounds, requires-*, aber nichts ueber andere Boards.
- agents: N je Lane (FSPJP9) und die Compact View (v, internal/tui/pipeline.go, WFHPZT) sind gebaut, aber nicht gemergt. Board anlegen/Katalog (Y2C9QN, 4G07X9) und aktive Boards (KVMG0K) ebenso.
- Artefakt-Dateien gibt es nicht (FCMP17, backlog, 4 offene Fragen). Tickets reisen auf Refs und sind ueberall sichtbar, Dateien eines Branches nicht.

Grundsatz des Schnitts: kein neues Ding ausser der Uebergabe. Alles andere sind Schluessel in der Lane-Datei plus ein Gate. jaira startet weiter nichts; 'treffen' heisst: zwei Worker schreiben abwechselnd, jaira sagt wer dran ist und wann es weitergeht.

1. Uebergabe (der Baustein, = YA7KW7): 'jaira handover <von-id> --to <an-id> "<text>"'. Text, kein Dateianhang. Der Empfaenger sieht alle Uebergaben an ihn in 'show --for-lane' (Schluessel handovers: von, wann, Text) und einen Hinweis, wenn seit seinem letzten Lane-Start eine neue oder geaenderte dazukam. Eine Uebergabe darf statt Text ein Ticket nennen (--ticket <id>) - Berks 'koennte auch ein anderes Ticket dafuer existieren'.
2. Lane-Art Uebergabe: Schluessel 'handover-to: <board>' in der Lane-Datei. Das Gate laesst das Ticket erst aus der Lane, wenn eine Uebergabe an ein Ticket auf dem Board <board> geschrieben ist. Danach laeuft Board B mit seinen eigenen Lanes weiter.
3. Lane-Art Join: Schluessel 'join-from: <board>[, <board>]' und 'join-wait: <n>' (Standard: alle). Das Gate laesst das Ticket erst aus der Lane, wenn n Uebergaben von Tickets dieser Boards da sind. Zur Laufzeit je Ticket ueberschreibbar: 'jaira set <id> join-from=<board oder ticket-ids> join-wait=<n>' - das ist Berks 'zur Runtime einstellen'. Join-ID = der Handle des wartenden Tickets; die Quellen nennen ihn mit --to. Keine zweite ID.
4. Lane-Art Diskussion: Schluessel 'discuss: true', dazu das vorhandene max-rounds. Zwei verlinkte Tickets stehen beide in einer discuss-Lane; die Worker schreiben abwechselnd Uebergaben (= Runden). 'jaira agree <id> --with <andere-id> "<text>"' schreibt die Einigung auf beide Tickets; erst dann laesst das Gate beide weiter. Nach max-rounds ohne agree wird die naechste Runde abgelehnt und die Frage geht in human (DoD 3). Das ist Weg B vom 23.11., nur als Lane statt als eigenes Board.
5. Join-Board (A + B -> C): braucht nichts Eigenes. Board C beginnt mit einer Join-Lane 'join-from: a, b'; die letzten Lanes von A und B tragen 'handover-to: c'. Vier Boards sind dasselbe zweimal.
6. Board Map: 'jaira boards map' (Text und --json, fuer Agenten) und in der TUI eine zweite Stufe der Compact View: jede aktive Board-Zeile ist ihr Lane-Graph (renderStep aus pipeline.go wiederverwendet), Kanten von jeder handover-to-Lane zur passenden join-from-Lane, Diskussions-Lanes markiert, an Join-Lanes 'wartet 1/2'. Die Kanten kommen nur aus den Lane-Dateien - Lane-Datei bleibt die Quelle.

Bewusst nicht im Schnitt:
- Dateien als Artefakt. Eine Datei auf Branch A sieht der Worker auf Branch B nicht. Erst FCMP17 klaeren; bis dahin traegt die Uebergabe Text oder ein Ticket.
- jaira startet oder weckt keinen Agenten. Der wartende Worker sieht es bei 'jaira next' / 'show --for-lane'.
- Echte parallele Lanes (siehe unten).
- Ein eigenes Schema fuer Lane-Arten: wartet auf NFJCTK/BGZ0SW (Berks eigenes Go).

Antwort auf 'Kann man 2 Lanes parallel ansetzen?': Heute nein, ein Ticket hat eine Lane.
- Weg A, Kind-Tickets: das Ticket legt N Kinder an (--parent), jedes laeuft seine Lane, das Eltern-Ticket wartet in einer Join-Lane (Punkt 3, join-wait N). Kosten: nichts ueber die Join-Lane hinaus. Schwaeche: schreibende Kinder brauchen je einen eigenen Worktree.
- Weg B, status wird eine Menge: jede Stelle, die eine Lane liest, aendert sich (Gates, Move, Loops, back-count, claimed-by, Spalten der TUI, drei Move-Schreibstellen), dazu Formatwechsel mit Migration. Gross, und gegen 'kleiner als paca'.
- Weg C, eine Lane mit zwei Teilen: agents: 3 (FSPJP9) plus der Skill-Aufruf im Prompt derselben Lane. Kein Code. Schwaeche: ein Ergebnis und ein Verdict, im Graph eine Lane statt zwei.
Empfehlung: C sofort fuer Berks Beispiel (optimize mit 3 Agenten plus Skill), A sobald die Join-Lane steht, B nicht.

Baureihenfolge (Folge-Tickets, alle follows YTE87T): YA7KW7 Uebergabe (startet jetzt, braucht keine Entscheidung - seine DoD verlangt genau das) -> Lane-Art Uebergabe -> Lane-Art Join -> Lane-Art Diskussion mit agree -> boards map (CLI) -> Board Map in der TUI (erst nach Merge von WFHPZT und KVMG0K) -> Kind-Tickets warten im Join (Skill-Text). CDGJV3 (Boards nacheinander) ist die Anwendung von handover-to plus ein Absatz im Teamlead-Skill.

Was dagegen spricht: fuenf neue Lane-Schluessel und zwei Kommandos sind viel fuer ein Werkzeug, das klein bleiben will; und bisher hat niemand zwei Boards im echten Betrieb benutzt (dieses Repo hat nur default). Deshalb zuerst nur YA7KW7 und danach Berks Wort, bevor Punkt 2-6 gebaut werden.

Nicht geprueft: wie sich zwei Sessions vertragen, die fast gleichzeitig auf dieselbe Ticket-Datei schreiben (Uebergabe auf dem Sender- oder dem Empfaenger-Ticket ablegen) - das klaert die Plan-Lane von YA7KW7 am Code.
- **2026-11-30 04:00 · Berk** — Teamlead 2026-11-30, Nachtrag nach dem Bau von YA7KW7: Der Reviewer hat mit einem Bare-Remote und zwei Klonen ausgefuehrt, dass ein 'jaira move' aus Klon 2 einen Ref pusht, der eine zuvor aus Klon 1 gepushte Notiz desselben Tickets verliert. Das gab es vor YA7KW7 (verwandt: 1K3RA8, Schreibbefehl holt den Ref selbst nach). Es trifft den ganzen Schnitt hier, weil jede Uebergabe auf das Ticket des Empfaengers schreibt - also zwei Sessions auf einer Datei. Bevor Join- und Diskussions-Lanes gebaut werden, sollte 1K3RA8 gemergt sein oder dieser Fall dort ausdruecklich geprueft werden.
- **2026-11-30 11:45 · Berk** — Berk 30.11.: Kind-Tickets sind der Weg. Die Abhaengigkeit wird beim Anlegen festgelegt: Ticket A bekommt mit, dass es auf Ticket B wartet (z.B. blocked-by/depends-on B), und die Join-Lane laesst A erst weiter, wenn B die geforderte Lane erreicht hat. Pruefen, ob das vorhandene blocked-by dafuer reicht, statt ein neues Feld zu bauen.
- **2026-12-13 22:37 · Berk** — Entscheidung Berk im Chat 13.12.2026: Schnitt A, alle sieben in dieser Reihenfolge: YA7KW7 -> DEGZ5T -> VBYDNG -> NB5M9V -> 8469F5 -> 3N0AP8 -> GCCHN4. NB5M9V und GCCHN4 nicht zurueckstellen (Claude hatte vorgeschlagen, sie erst bei zwei echten Boards zu bauen; Berk: warum warten). Einzelfragen 1-3: ja (Join-ID = Handle des wartenden Tickets; Uebergabe traegt Text oder Ticket, keine Datei; parallel = Kind-Tickets + Join, agents: 3 fuer optimize).
