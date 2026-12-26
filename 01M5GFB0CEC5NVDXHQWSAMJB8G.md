---
id: 01M5GFB0CEC5NVDXHQWSAMJB8G
title: "Pruefen, ob Tickets ganz auf Refs leben koennen statt als Dateien im Repo (Archiv inklusive)"
status: in-progress
ready: true
creator: berkc
assignee: "Sascha"
goal: "Entschieden und begruendet: offene Tickets leben nur auf ihrem Ref, abgelegte (logbook, archive) bleiben Dateien im Repo; die Folge-Tickets fuer Ereignis-Board, Sessions, lokalen Ref, dateilose Schreibbefehle, Migration und jaira edit sind angelegt."
context: |-
  Frage von berkc am 19.10.2026: warum muss das Archivieren in git gepusht werden? Wenn wir mit Refs arbeiten, koennen die Tickets nicht ganz aus dem Repo raus, und jeder neue Nutzer liest nur die Refs?
  Stand (geprueft): jaira archive verschiebt die Datei nach .jaira/archive/ im Repo - das braucht einen Commit. Der Ref bleibt und bekommt den Endstand (core/refsync/refsync.go:191 RecordFiled = Record). Nur jaira delete loescht den Ref (recordDelete). GWK31K (Human Review) schreibt beim Archivieren zusaetzlich eine Zeile 'archived:' auf den Ref, damit jedes Board das Ticket sofort ausblendet - ohne Commit.
  Was Dateien im Repo heute leisten:
  - Das Ticket faehrt im PR mit (Regel in CLAUDE.md: 'the ticket rides with the code'): Reviewer sehen Aenderung und Zweck an einer Stelle.
  - GitHub zeigt Dateien, Refs zeigt es nicht.
  - Von Hand lesbar und editierbar (Constraint 'Storage: Markdown ... inside the repo').
  - git clone holt refs/jaira/* nicht von selbst; jaira holt sie mit eigener Refspec.
  Was nur-Refs braechte: kein 'pull it', kein Commit fuer Archiv/Logbook, keine Merge-Konflikte in Ticket-Dateien.
definition-of-done: "Entscheidungsnotiz: was Dateien im Repo leisten, was nur-Refs leistet, was dabei verloren ginge, mit Empfehlung"
tags:
  - concurrency
blocked-by: []
related: []
commits: []
created-at: 2026-10-22T00:14:24Z
updated-at: 2026-12-26T16:45:54Z
updated-by: Sascha
claimed-by: NVV6MG-1845159
claimed-at: 2026-12-26T16:23:04Z
---

# Pruefen, ob Tickets ganz auf Refs leben koennen statt als Dateien im Repo (Archiv inklusive)

## Definition of Done

- [ ] Entscheidungsnotiz: was Dateien im Repo leisten, was nur-Refs leistet, was dabei verloren ginge, mit Empfehlung
- [ ] Falls nur-Refs: Folge-Tickets fuer Migration, PR-Ansicht des Tickets und Lesbarkeit auf GitHub angelegt
- [ ] Entschieden: geschrieben wird nur auf den Ref; die Datei im Repo ist ein Abzug, den jaira beim Commit aus dem Ref erzeugt, niemand schreibt in sie, und die CI vergleicht sie mit dem Ref (decision Alex 2026-12-26)

## Options

- [x] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-30 22:37 · Berk** — Brainstorm 30.11. (Kurzfassung; volle Notiz lag in der Session, Kernpunkte hier):
Was wirklich so ist: Der Ref ist schon die Wahrheit, die Datei ist aber der Schreibort (ErrOnRefOnly, core/ticket/store.go:152/:1549). Der lokale Ref bewegt sich erst NACH angenommenem Push (core/gitref/gitref.go:515-524) und ist der Lease; die Outbox liegt pro Arbeitsordner (core/outbox/outbox.go:127). Folge: ohne Netz/Remote sieht das Haupt-Board einen Worker-Move nicht. Board ohne Remote hat gar keine Refs (gitref.go:127). Refs werden nach dem Landen geloescht (jaira snapshot) - danach gibt es das Ticket nur als Logbook-Datei.
Weg A: Dateien bleiben, flicken (8PSE04, 1K3RA8, DPSFGE). Billig je Stueck, die Klasse 'Kopie haengt hinterher' bleibt.
Weg B (Empfehlung): Hybrid. Offene Tickets nur auf dem Ref, keine Datei im Checkout; logbook/archive schreiben die Datei aus dem Ref in den Branch, dieser Commit traegt sie in den PR. Voraussetzung: lokaler Ref bewegt sich sofort (lokales CAS per update-ref), der vom Remote bestaetigte Stand auf einem zweiten Ref. Kostet: Hand-Editieren im Checkout (Ersatz jaira edit), Migration, evtl. zwei Speicherarten fuer Boards ohne git.
Weg C: alles auf Refs inkl. Archiv/Logbook - abgelehnt: kein Ticket im PR, nichts auf GitHub, widerspricht dem Loeschen gelandeter Refs, bricht den Constraint 'Markdown inside the repo'.
Ereignisse statt Tick: gemessen im Scratch-Repo (git 2.43, fsnotify). Watch auf .git/refs/jaira/tickets allein reicht NICHT: git pack-refs/gc loescht den leeren Ordner, der Watch ist weg, spaetere update-ref kommen ohne Ereignis. packed-refs wird per Umbenennen ersetzt. Also .git (packed-refs nach Name) + refs-Kette beobachten, bei CREATE neu anmelden, und ein langsamer Sicherheits-Tick (30 s) bleibt.
Sessions (FWEF0J): RepoStateDir (store.go:893), nicht Ref. Herzschlag als Commit+Push ist zu teuer, core/session/session.go:3-6 schliesst einen Sync-Kanal mit Absicht aus, Session-IDs tragen den Rechnernamen (QYK8MD).
Risiken: R1 Lease-Bedeutung kippt, alte Builds pushen mit falschem Lease - Spike zuerst. R2 zwei Speicherarten = mehr Code statt weniger. R3 offenes Ticket liegt nur in .git, vor dem Push unsichtbar fuer ls/grep/Backup.
Vorgeschlagene Folge-Tickets (nicht angelegt): T1 Board merkt Ref-Aenderung per Ereignis; T2 = FWEF0J ueber RepoStateDir; T3 Spike lokaler Ref sofort + bestaetigter Stand auf zweitem Ref; T4 Schreibbefehle ohne Datei (loest 1K3RA8 ab); T5 logbook/archive schreiben Datei aus dem Ref + CLAUDE.md-Text (loest DPSFGE ab); T6 jaira update hebt alte Ticket-Dateien verlustfrei auf den Ref; T7 jaira edit.
Offen fuer Berk: F1 darf ein Board ohne git Dateien behalten; F2 Constraint-Wortlaut in CLAUDE.md; F3 reicht jaira edit; F4 Sicherheits-Tick 30 s oder null.
Nicht geprueft: reftable, natives Windows, WSL auf /mnt/c, CPU-Kosten des Ticks, ob ein alter Build wirklich falsch pusht (aus Code geschlossen).
- **2026-12-22 21:34 · Berk** — Berk 22.12.2026: an Sascha (Alex) uebergeben. 1K3RA8 ist jetzt durch dieses Ticket blockiert: wird Weg B gewaehlt, loest Folge-Ticket T4 (Schreibbefehle ohne Datei) 1K3RA8 ab; bei Weg A geht 1K3RA8 weiter (Branch feat/1K3RA8).
- **2026-12-22 21:43 · Sascha** — decision (Alex, 2026-12-22): Weg B. Offene Tickets leben nur auf dem Ref, abgelegte bleiben Dateien im Repo; Weg C ist abgelehnt. Die Datei fuer den PR entsteht erst, wenn das Ticket signoff erreicht hat, durch den, der den PR erstellt, und die CI. Zuerst der Versuch T3 (lokaler Ref sofort, alte Versionen). Die Idee mit den offenen Fragen steht auf dem Ticket, das diesem folgt; Berks Zustimmung steht noch aus.
- **2026-12-26 12:10 · Sascha** — Alex 2026-12-26, praezisiert Weg B: das Ticket liegt immer auf dem Ref, das ist die eine Wahrheit. Eine Kopie als Datei wird mit committet, damit Commits und PRs mit ihrem Text verstaendlich bleiben. Offen ist fuer Alex, wie man verhindert, dass Ref und Datei auseinanderlaufen.
Vorschlag Teamlead, noch nicht bestaetigt: die Datei ist nur ein Abzug, jaira schreibt sie aus dem Ref beim Commit; niemand schreibt in sie; die CI vergleicht sie mit dem Ref.
- **2026-12-26 12:15 · Sascha** — decision (Alex 2026-12-26): der Vorschlag vom selben Tag gilt, die Datei ist ein Abzug aus dem Ref. Er ersetzt die Regel vom 22.12., nach der die Datei erst ab signoff entsteht. Die Folge-Tickets T1 bis T7 sind danach zu schneiden; zuerst der Versuch T3 (lokaler Ref sofort, alte Versionen). Berks Zustimmung steht noch aus.
- **2026-12-26 12:15 · Sascha** — decision (Alex 2026-12-26): KIs sollen sich auch ohne Ticket Nachrichten schicken koennen, lokal und zwischen Rechnern, ueber einen Ref statt ueber Dateien. Grundlage ist WQNRQN.
- **2026-12-26 16:22 · Sascha** — Teamlead 2026-12-26: Auftrag an den Worker. 1) Nur der Versuch T3, in Wegwerf-Repos, nie gegen das echte Remote: der lokale Ref bewegt sich sofort, der bestaetigte Stand liegt auf einem zweiten Ref; was tun jaira 0.6.16, 0.7.0 und 0.7.2 auf demselben Board, pushen sie falsch oder geht etwas verloren? Ergebnis mit Zahlen und Befehlen ans Ticket. 2) Danach die Folge-Tickets T1 bis T7 nach der Entscheidung vom 26.12. neu schneiden und als Vorschlag ans Ticket schreiben; anlegen erst nach dem Ja der Person. Kein Produktcode auf dem Branch. Berks Zustimmung zu Weg B fehlt noch.
- **2026-12-26 16:23 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-26 16:45 · Sascha** — Versuch T3, Ergebnis (2026-12-26): So wie geplant geht es NICHT, mit vertauschten Refs geht es.
Aufbau: offizielle Release-Binaries 0.6.16, 0.7.0, 0.7.2 (Pruefsummen ok), Wegwerf-Repos mit lokalem Bare-Remote, eigenes HOME; der neue Build ist mit git-Befehlen nachgestellt, es gibt keinen Prototyp in Go. 13 Faelle; je Version dasselbe Ergebnis.
Ursache: jeder alte Build holt mit 'git fetch --prune +refs/jaira/*:refs/jaira/*' (core/gitref/gitref.go, Fetch). Das setzt jeden vorgezogenen lokalen Ref auf den Remote-Stand zurueck und loescht, was der Remote nicht kennt.

A) wie geplant: refs/jaira/tickets/<ID> sofort, bestaetigter Stand auf refs/jaira-confirmed/
- ungesendete Aenderung, dann 'jaira fetch' alt: weg, 3 von 3 Versionen, Exit 0, keine Meldung
- neues, ungesendetes Ticket: der Ref ist geloescht, 3 von 3
- es reicht 'jaira list' alt: der Hintergrund-Fetch tut dasselbe, 3 von 3; der Hintergrund-Snapshot auch, 3 von 3
- danach nur noch als loses Commit-Objekt da; nach 'git gc --prune=now' ganz weg, 3 von 3
- alter Build schreibt: lehnt erst ab (Exit 3, 'pull'); folgt man dem Rat, holt pull den Remote-Stand, die Notiz geht durch, die ungesendete Aenderung fehlt auf dem Remote, 3 von 3
- lag darunter der Stand eines Kollegen: der alte Schreibvorgang wird als 'jemand anderes war schneller' verworfen, 9 von 9 Laeufen (Kopie bleibt unter outbox/refused)
- ohne Netz passiert nichts (9 von 9)
A2) bestaetigter Stand unter refs/jaira/confirmed/: wie A, dazu loescht --prune auch den bestaetigten Ref; der naechste Push des neuen Builds wird abgelehnt, 3 von 3
B) vertauscht: refs/jaira/tickets/<ID> bleibt der bestaetigte Stand wie heute, der sofortige liegt auf refs/jaira-local/tickets/<ID>
- in keinem Fall geht eine ungesendete Aenderung verloren, auch nicht nach fetch, list, snapshot und gc, 3 von 3 Versionen
- alte Builds sehen den ungesendeten Stand nicht, wie heute

Falsch gepusht: kein alter Build hat in A, A2 oder B einen fremden Stand auf dem Remote ueberschrieben; der Lease haelt. R1 trifft also anders zu als vermutet: nicht falsch gepusht, sondern lokal verworfen.
Regel fuer den neuen Build: der Lease ist der Stand, auf dem die Aenderung aufbaut, nie der gerade bestaetigte. Mein Aufbau nahm zuerst den bestaetigten und hat damit eine Notiz des alten Builds ueberschrieben. Ist der bestaetigte Ref kein Vorfahre des lokalen: zusammenfuehren, nicht pushen.
Nicht geprueft: echter Prototyp, reftable, Windows, gleichzeitiges Schreiben im selben Moment, Loeschen gelandeter Refs (der lokale Ref braucht dann eine eigene Aufraeumregel), Milestones/Epics/Roads.

Nachstellen (Kern, Fall A gegen B), in einem Klon mit Bare-Remote nach 'jaira init' und 'jaira create'; JAIRA_NO_FETCH=1 JAIRA_NO_SNAPSHOT=1:
R=$(git for-each-ref --format='%(refname)' refs/jaira/tickets)
C=$(git commit-tree "$R^{tree}" -p $R -m unsent); git update-ref $R $C; git update-ref refs/jaira-local/x $C
jaira fetch; git rev-parse $R refs/jaira-local/x   # der erste ist zurueckgesetzt, der zweite steht noch
- **2026-12-26 16:45 · Sascha** — Entscheidungsnotiz (DoD 1), nach der Entscheidung vom 2026-12-26:
Dateien im Repo leisten: Ticket steht im PR neben dem Code, auf GitHub lesbar, mit grep und ls findbar, dauerhaftes Archiv in der Historie, geht ohne Remote.
Nur Refs leisten: ein Stand fuer alle Worktrees, kein 'pull it', keine Merge-Konflikte in Ticket-Dateien, kein Commit nur fuer den Stand.
Verloren ginge bei nur Refs: Ticket im PR, Lesbarkeit auf GitHub, das Archiv (Refs gelandeter Tickets loescht jaira snapshot), Bearbeiten im Editor, und git clone holt die Refs nicht mit.
Empfehlung: Weg B in der Fassung vom 26.12. Geschrieben wird nur auf den Ref, die Datei ist ein Abzug. Das Archiv bleibt Datei. Fuer den lokalen Stand die Refs vertauscht, siehe Versuch T3.
Hinweis zur CI: 'Datei gleich Ref' wird fast immer rot, denn der Ref laeuft nach dem Commit weiter (Notizen, Lanes). Pruefen laesst sich, ob die Datei ein Stand ist, den der Ref einmal hatte; das kann gitref.Had schon. Eine von Hand geaenderte Datei faellt damit auf, eine nur aeltere nicht.
