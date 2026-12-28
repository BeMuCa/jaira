---
id: 01MASY0EJRATMDH2TF73CFN1YW
title: "Die Ticket-Datei im Repo ist ein Abzug des Refs: jaira schreibt sie beim Commit, die CI prueft sie"
status: backlog
ready: false
creator: Sascha
goal: "Commits und PRs zeigen das Ticket neben dem Code, ohne dass jemand die Datei pflegt oder sie vom Ref abweicht."
context: |-
  Heute ist die Ticket-Datei Schreibort und Kopie zugleich. Kopien bleiben in git status liegen, und eine alte Kopie sieht aus wie der gueltige Stand.
  Zu bauen: jaira erzeugt die Datei beim Commit aus dem Ref, logbook und archive ebenso. Von Hand schreibt niemand hinein. Die CI prueft das.
  Rahmen (Entscheidung Alex 2026-12-26, Weg B, Ticket AMJB8G): geschrieben wird ein Ticket nur auf seinem Ref, einer git-Referenz unter refs/jaira/. Die Datei unter .jaira/tickets/ ist nur noch ein Abzug davon.
  Zwei Refs je Ticket: refs/jaira/tickets/<ID> ist der vom Remote bestaetigte Stand, refs/jaira-local/tickets/<ID> der sofortige (kommt mit MHERA9).
  Die CI darf nicht 'Datei gleich Ref' pruefen: der Ref laeuft nach dem Commit weiter (Notizen, Lanes), das waere fast immer rot. Pruefbar ist, ob die Datei ein Stand ist, den der Ref einmal hatte; das kann gitref.Had in core/gitref/gitref.go. So faellt eine von Hand geaenderte Datei auf, eine nur aeltere nicht.
  Im Plan zu klaeren:
  - Wer schreibt die Datei: ein git-Hook oder ein jaira-Befehl. Hooks kommen mit git clone nicht mit.
  - PRs aus einem Fork: das CI-Token darf dort nicht in den Branch schreiben, die CI kann nur pruefen. Die Refs muss sie vom Remote des Boards holen.
  - Refs gelandeter Tickets loescht 'jaira snapshot'. Ohne Ref darf die Pruefung nicht rot werden.
  Loest ab: DPSFGE (Ticket-Kopien in git status) und JDFAGN (Idee, Datei erst ab signoff; diese Regel hat Alex am 2026-12-26 ersetzt).
  Nicht ohne das Migrations-Ticket ausliefern, das diesem folgt: sonst gehen Aenderungen verloren, die nur in vorhandenen Dateien stehen.
definition-of-done: "Ein Commit mit Code traegt die Ticket-Datei im Stand des Refs, ohne Handarbeit; Test"
tags:
  - concurrency
  - ci
blocked-by:
  - 01MASY0ABFWQ2FWCFGXXJ1ZPNG
related:
  - 01M4TRC37SNBER05X090DPSFGE
  - 01MAFVBRSS1BA83MVN84JDFAGN
follows: 01M5GFB0CEC5NVDXHQWSAMJB8G
commits: []
created-at: 2026-12-26T19:42:26Z
updated-at: 2026-12-28T04:13:11Z
assignee: alex
assigned-by: alex
updated-by: alex
claimed-by: NVV6MG-1108640
claimed-at: 2026-12-28T04:13:01Z
---

# Die Ticket-Datei im Repo ist ein Abzug des Refs: jaira schreibt sie beim Commit, die CI prueft sie

## Definition of Done

- [ ] Ein Commit mit Code traegt die Ticket-Datei im Stand des Refs, ohne Handarbeit; Test
- [ ] logbook und archive schreiben ihre Datei aus dem Ref; Test
- [ ] Die CI wird rot, wenn eine Ticket-Datei nie ein Stand ihres Refs war, und bleibt gruen, wenn der Ref nur weitergelaufen oder schon geloescht ist; die Faelle sind getestet, auch fuer einen PR aus einem Fork
- [ ] In einem Checkout, der das Ticket nicht bearbeitet, hinterlaesst kein jaira-Befehl eine Ticket-Datei in git status; Test
- [ ] CLAUDE.md (Satz 'Storage: Markdown with frontmatter, inside the repo'), der Agenten-Block und die Rollen beschreiben den neuen Weg
- [ ] go test fuer die beruehrten Pakete gruen, mit -race; Release-Notiz unter core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 04:13 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
