---
id: 01MAECYV6X7JPTVMR5TYW4KK5T
title: "Das Cockpit haelt Zwischenmeldungen der Worker zurueck, statt den Teamlead damit zu wecken"
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Den Teamlead weckt nur, was ihn braucht: Fragen, 'needs you', Fehler, Endstand und stehende Worker. Zwischenmeldungen kosten kein Modell und bleiben im Cockpit lesbar."
context: |-
  Jede Nachricht eines Workers weckt den Teamlead fuer einen vollen Zug, auch wenn sie nur einen Zwischenstand meldet.
  Gemessen am 22.12.2026 mit rund 4 Workern: etwa 30 solche Zuege an einem Vormittag, je rund 200k Token aus dem Cache. Drei offene Fragen an die Person gingen dabei in einer Stunde unter.
  Die Regel allein reicht nicht: core/role/builtin/jaira-worker/SKILL.md laesst schon heute nur Frage, 'needs you' und Statuszeile an den Parent zu. Die Worker schicken trotzdem Zwischenstaende.
  Heute kuerzt core/mod/builtin/jaira-cockpit/hooks/register.tsx (session.receive, prompt.submit) die Nachricht auf eine Zeile, der Zug startet trotzdem.
  Ansatz: prompt.submit darf { drop: ... } antworten, der Cache-Waechter (guarded) tut das schon. Ob das auch bei Nachrichten anderer Sessions (origin peer) den Zug verhindert, ist nicht erprobt: zuerst live pruefen. Geht es nicht, vor dem Bauen beim Teamlead melden.
  Muster echter Zwischenstaende: '<ID> in review: third bug hunt without a blocker. Waiting: fresh review agent in its own tab.' Sie enden mit 'Waiting: ...' und tragen weder 'needs you:' noch Statuszeile noch Frage.
  Entscheidungen Alex 22.12.2026: Filter und Vorarbeiter (eigenes Ticket, folgt auf dieses) werden beide gebaut; Unklares entscheidet spaeter der Vorarbeiter auf Haiku; stehende Worker bemerkt das Cockpit per Timer.
  Startet erst nach AZ549X: beide aendern register.tsx.
definition-of-done: "Live geprueft und als Notiz festgehalten: eine zurueckgehaltene Nachricht einer anderen Session startet keinen Zug des Teamleads"
tags:
  - cockpit
blocked-by: []
related: []
commits: []
created-at: 2026-12-22T08:12:49Z
updated-at: 2026-12-22T09:37:14Z
updated-by: Sascha
claimed-by: NX2CFP-79311
claimed-at: 2026-12-22T08:56:13Z
outcome-what: "Das Cockpit sortiert jede Nachricht eines Workers nach Regeln: Zwischenstaende werden am Ticket behalten, alles andere weckt den Teamlead. Dieselbe Tabelle entscheidet ueber Accept und Give back. Was nicht weckt, kommt einmal als kurze Zeile mit der naechsten Nachricht. Stehende Worker und Fragen am Board, von denen niemand erzaehlt hat, meldet der Minutentimer je einmal. Kurze Berichte kommen ganz an, lange behalten Frage, Optionen und Stand."
outcome-why: "Jede Zwischenmeldung und jeder Klick kostete einen Modellzug mit dem ganzen Kontext des Teamleads, und eine Frage ging in der gekuerzten Zeile verloren; der Worker wartete rund 40 Minuten."
outcome-resolves: "Der Teamlead wird nur geweckt, wenn er etwas zu tun hat; Fragen, 'needs you', Fehler und Endstaende kommen immer an, zurueckgehaltenes bleibt im Cockpit lesbar."
review-summary: "1) core/mod/builtin/jaira-cockpit/hooks/register.tsx takeAside: Markieren und Zuruecknehmen ueber eine Menge aus Schluessel+Zeit+Text ist umstaendlich - statt dessen in told eine Marke schreiben und beim Zuruecknehmen genau diese Marke loeschen. 2) core/mod/builtin/jaira-cockpit/hooks/register.tsx wakeForQuestions: loescht die Merker auch fuer ein Board, das gerade nicht lesbar war; die Frage kaeme ein zweites Mal - nur aufraeumen, wenn alle Boards gelesen wurden. 3) core/mod/builtin/jaira-cockpit/hooks/texts.ts: filterWords.question wird nicht mehr benutzt - entfernen; zwei Kommentare stehen ueber dem falschen Text (toSessionAccepted, toSessionStalled) - an ihren Platz."
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Das Cockpit haelt Zwischenmeldungen der Worker zurueck, statt den Teamlead damit zu wecken

## Definition of Done

- [x] Live geprueft und als Notiz festgehalten: eine zurueckgehaltene Nachricht einer anderen Session startet keinen Zug des Teamleads
  proof: Notiz 'Live geprueft 22.12.2026' auf dem Ticket (consumed und drop, beide ohne turn.start)
- [x] Eine erkannte Zwischenmeldung eines Workers startet keinen Zug; Test mit fuenf echten, anonymisierten Beispielen
  proof: tests/triage.test.ts 'a message of another session > is held back and kept' (8 anonymisierte Beispiele); hooks/triage.ts kindOf
- [x] 'needs you', Frage mit Optionen, Fehler und Statuszeile wecken den Teamlead immer, auch wenn 'Waiting:' im Text steht; Test
  proof: tests/triage.test.ts 'reaches the teamlead: ...' (13 Faelle, alle mit 'Waiting' im Text); hooks/triage.ts kindOf
- [x] Eine unklare Nachricht weckt den Teamlead, solange kein Vorarbeiter laeuft; Test
  proof: tests/triage.test.ts UNCLEAR-Faelle in 'reaches the teamlead'; Ziel an einer Stelle: hooks/triage.ts ROUTE
- [x] Zurueckgehaltene Nachrichten gehen nicht verloren: das Cockpit zeigt sie je Ticket, und /cockpit report <ID> liefert den ganzen Text; Test
  proof: tests/triage.test.ts 'is held back and kept', 'held ones never push out a report'; tests/board.test.ts 'a held message shows in the frame by ticket, until its pane was read'
- [x] Steht ein Worker still (Tab im Leerlauf, etwa 20 Minuten nichts Neues am Ticket, Ticket in einer Agenten-Lane), weckt das Cockpit den Teamlead genau einmal mit einer Zeile; Test (Entscheidung Alex 22.12.2026)
  proof: tests/board.test.ts 'a worker that stands still wakes the teamlead once...', 'a standstill is left to the ticket's parent session'; tests/triage.test.ts stalledOf
- [x] Die Worker-Rolle sagt ausdruecklich: Zwischenstaende nur als jaira note, nie an den Parent
  proof: core/role/builtin/jaira-worker/SKILL.md 'When you wait' und 'Do not swallow what the human should hear'
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/W4KK5T.md
- [x] Eine Nachricht, die beim Teamlead ankommt, sagt ihren Inhalt selbst: kurze Nachrichten bleiben ungekuerzt, lange behalten Kernaussage, Frage und Stand, nicht nur die Ticket-ID; Test mit den Beispielen (Entscheidung Alex 22.12.2026)
  proof: tests/triage.test.ts 'what the teamlead reads'; hooks/digest.ts digest
- [x] Laesst sich eine Nachricht nicht zurueckhalten, bleibt der heutige Weg (kuerzen und ablegen) in der verbesserten Form; er wird nicht entfernt (Entscheidung Alex 22.12.2026)
  proof: hooks/register.tsx sorted() ruft digest() weiter auf; tests/cockpit.test.ts 'a long report naming a ticket is shortened and kept'
- [x] Ein Knopfdruck der Person im Cockpit weckt den Teamlead nur, wenn er etwas zu tun hat: ein anderes Ticket ist dadurch startbar, ein Schritt nach der Abnahme ist offen, oder etwas ging schief (kein Worker gestartet, Pull Request nicht geoeffnet); sonst nicht; Test je Fall (Entscheidung Alex 22.12.2026)
  proof: core/mod/builtin/jaira-cockpit/hooks/triage.ts:23 kindOfPress; tests/board.test.ts 'what a press costs the teamlead' (5 Faelle weckt, 4 weckt nicht, Give back ohne Worker), 'a pull request that never appears'
- [x] Was den Teamlead nicht geweckt hat, steht am Ticket und kommt mit der naechsten Nachricht, die ihn ohnehin erreicht, als eine kurze Zeile mit (z. B. 'inzwischen angenommen: <ID>'), genau einmal; Test (Entscheidung Alex 22.12.2026)
  proof: core/mod/builtin/jaira-cockpit/hooks/register.tsx:334 takeAside/wake/enter; tests/board.test.ts 'comes with the person's next message, exactly once', 'comes with a worker's report', 'a message that was dropped'; live: context erreicht das Modell bei getippter und bei Peer-Nachricht
- [x] Der Stand am Ticket geht vor dem Wortlaut: ist das Feld question gesetzt oder steht das Ticket in human oder signoff, wird eine Nachricht dazu nie zurueckgehalten, und ihre gekuerzte Zeile beginnt mit 'question:' oder 'needs you:' samt Frage; Test mit einer Nachricht, die im Text wie eine Zwischenmeldung aussieht
  proof: core/mod/builtin/jaira-cockpit/hooks/board.ts:185 asksOfTicket, register.tsx sorted; tests/board.test.ts 'a ticket that waits for somebody' (question, human, signoff)
- [x] Sicherheitsnetz ohne Modell: der Timer des Cockpits findet Tickets mit gesetztem question-Feld, zu denen den Teamlead noch keine Zeile erreicht hat, und weckt ihn je Frage genau einmal; Test
  proof: core/mod/builtin/jaira-cockpit/hooks/register.tsx:649 wakeForQuestions; tests/board.test.ts 'a question nobody told of wakes once', 'a question whose message arrived does not wake again'

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-22 08:18 · Sascha** — Entscheidung Alex 22.12.2026: Gesamtidee bestaetigt. DoD 3 gilt fuer Fragen, solange kein Vorarbeiter laeuft: dann wecken sie den Teamlead. Sobald XT42NY gebaut ist, gehen Fragen zuerst an den Vorarbeiter; 'needs you', Fehler und Statuszeile weiter direkt an den Teamlead. Den Filter so bauen, dass das Ziel fuer Fragen und Unklares an einer Stelle steht.
- **2026-12-22 08:29 · Sascha** — Entscheidung Alex 22.12.2026: der heutige Weg, Nachrichten kuerzen und ablegen, bleibt als Ausweichweg und soll mehr Information erhalten als jetzt. Beobachtet am selben Tag: aus einem Satz wie 'critique und optimize ohne Befund, warte auf bug hunt' wurde nur '[shortened by jaira-cockpit] <ID> - full report: /cockpit report <ID>'. Der Teamlead musste jedes Mal den Bericht nachladen, das kostet einen weiteren Zug. Geht das Zurueckhalten nicht, meldet der Worker das weiter, baut aber den Ausweichweg fertig und wartet nicht.
- **2026-12-22 08:31 · Sascha** — Entscheidung Alex 22.12.2026, ersetzt die fruehere Notiz zu Fragen: Fragen der Worker gehen auch mit Vorarbeiter direkt an den Teamlead. Nur Unklares geht spaeter an ihn. Startet, sobald AZ549X in signoff steht, auf dessen Branch gestapelt; die Abnahme von AZ549X wird nicht abgewartet.
- **2026-12-22 08:55 · Sascha** — Teamlead 22.12.2026: gestartet, waehrend AZ549X noch in signoff steht (Entscheidung Alex: Abnahme nicht abwarten). Der Branch feat/w4kk5t setzt auf feat/az549x (e06945e32) auf; dessen Commits gehoeren nicht zu diesem Ticket. Kommt AZ549X zurueck, den Parent-Branch hineinmergen. Vor dem Wechsel nach signoff .jaira/lanes/in-progress.md auf HEAD zuruecksetzen, wenn es nur die Kopie aus dem Haupt-Checkout ist.
- **2026-12-22 08:56 · Sascha** — parent session: uds:/run/user/1000/cc-socks/1003991.sock
- **2026-12-22 08:56 · Sascha** — Teamlead 22.12.2026: AZ549X kam auf zwei kleine Aenderungen in handOver() (hooks/register.tsx) und deren Texten zurueck. handOver() und ihre Texte hier nicht anfassen; sobald der Parent den sha schickt, feat/az549x per merge (kein rebase) hineinholen.
- **2026-12-22 08:59 · Sascha** — Live geprueft 22.12.2026, Claude Code 2.1.355, eigene Testsession mit Probe-Plugin, Nachrichten per SendMessage aus dieser Session: session.receive mit { consumed } -> kein prompt.submit, kein turn.start, keine Zeile im Chat. prompt.submit mit { drop } (origin peer) -> kein turn.start, im Chat steht 'Prompt dropped by a hook: <reason>'. Eine Nachricht ohne beides startet den Zug (Gegenprobe). Also consumed fuer andere Sessions, drop nur fuer eigene Subagenten (die kommen allein durch prompt.submit). Nebenfund: zwei verschiedene Nachrichten, die auf dieselbe Zeile gekuerzt werden, verwirft die Engine als 'identical to the previous message' - die alte Kurzform ohne Inhalt verlor so jede zweite Meldung. Der from-name im Rahmen <cross-session-message> traegt oft selbst eine Ticket-ID; der Rahmen und der Absatz <artifact-content-authored-by-others/> muessen vor dem Einordnen weg.
- **2026-12-22 09:16 · Sascha** — Entscheidung Alex 22.12.2026: Knopfdruecke im Cockpit wecken den Teamlead nur bei Bedarf. Heute schickt jeder Accept und jede Rueckgabe eine Zeile per prompt.submit in seine Session (register.tsx, toSessionAccepted und toSessionGivenBack) und startet einen Zug. Ebenso die Zeile 'pull request #n is open - follow it': sie weckt fuer jede Aenderung am Pull Request. Regeln ohne Modell. 'Startbar' heisst: jaira next nennt nach dem Accept ein Ticket, das vorher blockiert war.
- **2026-12-22 09:17 · Sascha** — decision: gehalten wird nur, was als Zwischenstand erkannt ist UND kein Zeichen fuer Frage, Anrede, Fehler traegt; alles andere weckt. Gemessen an den markierten Nachrichten aus HN9YXE (nur Zahlen): Trainingshaelfte 0 von 101 noetigen Nachrichten gehalten, 64 von 126 Zwischenstaenden gespart; Pruefhaelfte (einmal, danach nichts mehr angepasst) 0 von 119 gehalten, 66 von 141 gespart. 'PR offen, wartet auf CI/Review' wird gehalten (Entscheidung Alex A2 in HN9YXE).
- **2026-12-22 09:17 · Sascha** — decision: der stehende Worker wird nur von der Parent-Session des Tickets gemeldet, solange deren Socket lebt; sonst meldet die Session, die es zuerst sieht (ein Eintrag im gemeinsamen store). Bekannte Grenze: ein Worker, der laenger als 20 min nur auf einen eigenen Subagenten wartet, wird einmal gemeldet - Herdr zeigt seinen Tab als idle. Live geprueft mit dem fertigen Mod: Zwischenstand gehalten ohne Zug und unter 'Held back:' sichtbar, Frage kam ganz an.
- **2026-12-22 09:21 · Sascha** — Vorfall 22.12.2026 auf einem anderen Board (gemeldet von dessen Teamlead): Nach der dritten Rueckgabe setzte ein Worker question mit drei Optionen und schrieb dem Teamlead. An kam nur '[shortened by jaira-cockpit] <ID> - full report: ...', ohne Frage. Der Teamlead hielt es fuer eine Zwischenmeldung, der Worker wartete rund 40 Minuten, bemerkt hat es die Person. Bei einem zweiten Ticket stand die Frage in der gekuerzten Zeile und wurde sofort beantwortet. Folge: nicht nur am Wortlaut entscheiden, sondern am Ticket.
- **2026-12-22 09:32 · Sascha** — decision: Klick und Zwischenmeldung gehen durch dieselbe Tabelle (ROUTE in triage.ts) und denselben Speicher (Berichte am Ticket). Was nicht weckt, haengt am naechsten Eingang als context, nicht im Text der Person; die Zeile des Cockpits selbst traegt es im Text, weil der Hook dort nicht laeuft. 'pull request #n is open' weckt nicht mehr, kommt mit der naechsten Nachricht; 'jaira pr --watch' unter einem Monitor weckt weiterhin je Aenderung, das gehoert nicht zum Cockpit. Neu: wird der Pull Request nach dem Accept 20 min nicht gefunden, weckt es.
- **2026-12-22 09:32 · Sascha** — decision: Frage am Board: 2 min Frist, damit die Nachricht des Workers zuerst kommen kann. Bekannte Grenzen: setzt der Teamlead question selbst, wird er einmal an seine eigene Frage erinnert; nach /clear (neue Session) kommt die 'Meanwhile'-Zeile der alten Session nicht mehr, sie bleibt am Ticket.
- **2026-12-22 09:36 · Sascha** — critique 1: 1) core/mod/builtin/jaira-cockpit/hooks/register.tsx takeAside: Markieren und Zuruecknehmen ueber eine Menge aus Schluessel+Zeit+Text ist umstaendlich - statt dessen in told eine Marke schreiben und beim Zuruecknehmen genau diese Marke loeschen. 2) core/mod/builtin/jaira-cockpit/hooks/register.tsx wakeForQuestions: loescht die Merker auch fuer ein Board, das gerade nicht lesbar war; die Frage kaeme ein zweites Mal - nur aufraeumen, wenn alle Boards gelesen wurden. 3) core/mod/builtin/jaira-cockpit/hooks/texts.ts: filterWords.question wird nicht mehr benutzt - entfernen; zwei Kommentare stehen ueber dem falschen Text (toSessionAccepted, toSessionStalled) - an ihren Platz.
