---
id: 01MAZMR5F57KVD1AFY523VFJ3F
title: "Eine verlorene Schreibung gilt als gesendet, wenn der Ref denselben Text schon einmal hatte"
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Wer ein Ticket schreibt und das Rennen verliert, erfaehrt es immer, statt 'gesendet' zu lesen."
context: |-
  sendLocal in core/refsync/local.go prueft mit HadAt, ob der Ref diesen Text schon hatte, und haelt die Schreibung dann fuer gesendet.
  updated-at speichert nur Sekunden. Nimmt eine Schreibung die vorige in derselben Sekunde zurueck, ist ihr Text gleich einem frueheren Stand. Verliert sie das Rennen gegen einen anderen Prozess, gilt sie trotzdem als gesendet.
  Derselbe Fehler in sendFile (internal/cli/refs.go:163) ist in PR 405 behoben: dort wird zuerst Box.Lost gefragt. In sendLocal ist er nur im Code gelesen, nicht nachgestellt.
definition-of-done: "Ein Test ohne Zeitabhaengigkeit stellt den Fall in sendLocal nach und ist vor der Aenderung rot; zeigt er, dass der Fall nicht eintreten kann, steht das als Notiz hier und das Ticket wird zur Ablehnung vorgelegt"
tags:
  - core
blocked-by: []
related:
  - 01MASY0EJRATMDH2TF73CFN1YW
commits: []
created-at: 2026-12-29T00:56:04Z
updated-at: 2026-12-29T07:04:19Z
updated-by: Sascha
claimed-by: NVV6MG-803606
claimed-at: 2026-12-29T04:56:58Z
outcome-what: "Eine wartende Schreibung merkt sich ihren Commit in der lokalen Kette (outbox.Entry.commit). sendLocal, settleLocal, Base, jaira pull und jaira update fragen, ob jede Aenderung bis zu diesem Commit in der Geschichte des Refs liegt (heldAs, gitref.Took), statt nach gleichem Text."
outcome-why: "Gleicher Text hiess 'gesendet'. Nahm eine Schreibung die vorige in derselben Sekunde zurueck und verlor, erfuhr es niemand."
outcome-resolves: "Punkt 1+2: der neue Test war rot und ist gruen. Punkt 3: Liste in der Notiz. Punkt 4: Release-Notiz. Geprueft: zwei Sender zugleich, Abbruch zwischen Ablehnen und Melden, Eintraege aelterer Versionen ohne Commit (weiter Textvergleich); Rechte nicht beruehrt."
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "gitref.WriteLocal entfernt (nur noch Tests riefen es), moveLocal und PutLocal zusammengelegt; Runde 3: addsNothing, changedNothing und SameSince durch eine Regel (gitref.Took) ersetzt"
test-verdict: "pass: Stand ccfee6201, betroffene Tests gruen (RC=0): core/refsync ganz, internal/cli mit Ref-Bezug (207 Tests), gitref/snapshot/release/wintrap, role. Punkte 1-4 im Baum geprueft. Am Programm (Runde 1): Rennen zweier Schreiber - einer gesendet, der andere abgelehnt und gemeldet; Remote lehnt Push ab - bleibt in der Warteschlange, geht spaeter raus. Der Fall in genau einer Sekunde nur im Test, nicht am Programm. whole suite: not run yet"
hunt-verdict: "fail: Took liest eine leere git-Antwort als 'gesendet'; GIT_LITERAL_PATHSPECS macht sie immer leer"
round: 4
back-from: testing
back-by: lane
back-count: "0"
---

# Eine verlorene Schreibung gilt als gesendet, wenn der Ref denselben Text schon einmal hatte

## Definition of Done

- [x] Ein Test ohne Zeitabhaengigkeit stellt den Fall in sendLocal nach und ist vor der Aenderung rot; zeigt er, dass der Fall nicht eintreten kann, steht das als Notiz hier und das Ticket wird zur Ablehnung vorgelegt
  proof: TestALostWriteWhoseTextTheRefHadBeforeIsTold (core/refsync/local_test.go); vor der Aenderung in 3 von 3 Faellen rot: 'is sent'
- [x] Eine verlorene Schreibung wird als verloren gemeldet, auch wenn der Ref denselben Text schon hatte
  proof: heldAs in core/refsync/local.go, Took in core/gitref/local.go; TestALostWriteWhoseTextTheRefHadBeforeIsTold, TestAnEarlierWriteOfTheEntryIsLostToo, TestNoWriteGoesOverALostOneThatIsNotToldYet, TestFilingAWriteTheRemoteHasIsNotLost
- [x] Alle weiteren Stellen, die mit Had oder HadAt 'gesendet' schliessen, sind geprueft und in der Notiz genannt
  proof: Notiz 'Had/HadAt geprueft (Punkt 3)' auf diesem Ticket
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/3VFJ3F.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 04:57 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 05:00 · Sascha** — Fall ist echt: TestALostWriteWhoseTextTheRefHadBeforeIsTold (core/refsync/local_test.go) war vor der Aenderung in allen 3 Varianten rot, 'sent' statt 'rejected'. Entscheidung (worker): eine wartende Schreibung wird an ihrem Commit in der lokalen Kette erkannt (outbox.Entry.Commit), nicht am Text. Nicht genommen: 'kam der Text nach der Lease?' - scheitert, wenn ein anderer Baum denselben Text in derselben Kette schon gesendet hat.
- **2026-12-29 05:15 · Sascha** — Had/HadAt geprueft (Punkt 3).
Umgestellt auf den Commit der Schreibung (heldAs): sendLocal (3 Stellen), settleLocal (pull/release), Base (refsync.go), lift.go (once).
Bleiben am Text, weil sie nicht 'gesendet' schliessen: ofLostChain (local.go) und hadText/Replacing - eine Datei hat keinen Commit, gefragt ist nur, ob ihr Text schon auf dem Ref war; lifting.had - ebenso; HadNewest in newOnRef - nur ein neues Ticket, es hat keinen frueheren Stand.
sendFile (internal/cli/refs.go) fragt seit PR 405 zuerst Box.Lost, bleibt.
Eine Schreibung, der auf dem Remote nichts fehlt (Ablegen ohne Textaenderung), gilt weiter als gesendet: addsNothing. Ohne das wurden 3 vorhandene Tests rot, weil gitref.tidyLocal eine Kette ohne Unterschied wegnimmt.
- **2026-12-29 05:16 · Sascha** — waiting: Tests refsync/cli/rest ueber jaira queue (Hintergrund) since 05:16
- **2026-12-29 05:26 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 05:26 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 05:28 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-29 05:28 · Sascha** — waiting: bug hunt (Agent) und Tests since 05:28
- **2026-12-29 05:31 · Sascha** — testing: note: am echten Programm nicht in einer Sekunde nachstellbar (12 Versuche, alt und neu, Rechner voll); die Tests zeichnen deshalb die Bytes direkt auf. Beobachtet, alt wie neu: Nimmt jemand seine nicht gesendete Aenderung in einer SPAETEREN Sekunde zurueck und hat inzwischen ein anderer dasselbe Feld geaendert, fuehrt mergeLocal beide still zusammen: gegen die gemeinsame Basis ist die Ruecknahme keine Aenderung. Kein Textvergleich, nicht Teil dieses Tickets; der Mensch kann es bei der Abnahme anders sehen.
- **2026-12-29 05:48 · Sascha** — bughunt: change: blocker: core/refsync/local.go:101 (addsNothing, used by heldAs at :91) - class: a lost write is called sent because only the entry's LAST commit is compared with the remote (diff e.Commit^ to e.Content), while the entry stands for every unsent write of its tree (a second write supersedes the first entry). The guard at :103 asks only whether the one refused ref contains e.Commit, and that fails in two ways: (a) the refused ref was overwritten by a later refusal; (b) the chain was refused after Base and before Record, so e.Commit was never in it, only its parent was. Example (a): tree wt sets goal "wt's", then context "ada's context"; ada sends another goal and the same context; the main tree's Flush (board and web flush only their own tree) refuses the shared chain, main writes again and is refused again; wt's Flush then reports sent, no LostRace, nothing kept, and the goal "wt's" is not on the remote. Example (b): Base, RefuseLocal by another send, Record of the second write: same result. ran: scratch tests of both, in core/refsync, go test -run Probe: both fail at 73617e4ae (report sent, 0 told for wt), both pass at f3d62dfed~1 (rejected and kept)
- **2026-12-29 05:48 · Sascha** — bughunt: pre-existing: core/refsync/refsync.go:2396 (refresh) - class: a waiting write is taken for part of the ref because its BYTES are somewhere in the ref's history, not because its commit is; Base (:2300), lift and sendLocal ask heldAs, this place still asks HadNewest. Example: wt puts a ticket back to a text the ref had before; the main tree's Flush has the shared chain refused; 'jaira pull' in wt then overwrites the file with the ref's version (Kept empty, no ErrUnsent). The file now equals the ref, so Base (:2296, first branch) lets the next write through, that write replaces the queue entry, and the lost one is never told. blame: 92538c4fd (before the ticket), Base's first branch faf9694dc (before the ticket). ran: scratch test Pull + Mutate + Flush: reports sent, 0 told for wt, the same at 73617e4ae and at f3d62dfed~1
- **2026-12-29 05:48 · Sascha** — hunt report: 2 findings, 1 of them change (a blocker), both as notes on 3VFJ3F | read whole: core/refsync (local, lost, send, lift, refsync), core/gitref/local.go, core/outbox (outbox, track, adopt), the note file and the diff of the tests; not read: gitref.go and the smaller refsync files (epic, road, prpoll, mentions, journal) | not confirmed, read only: a write that went out by itself (sender.push, a commit other than e.Commit), whose process died before the queue entry was settled and whose field somebody changed afterwards, would now be told as rejected although the remote had taken it; not reproduced
- **2026-12-29 05:48 · Sascha** — bughunt: done at 73617e4ae - first hunt, 2 findings (1 change, 1 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/gitref/local.go core/gitref/subfolder_test.go core/outbox/outbox.go core/refsync/lift.go core/refsync/local.go core/refsync/local_test.go core/refsync/lost.go core/refsync/refsync.go core/refsync/send.go core/release/notes/3VFJ3F.md
- **2026-12-29 05:49 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-29 05:49 · Sascha** — Entscheidung (worker): addsNothing (Merge gegen den Remote) faellt weg. Neu: nur eine Kette, die seit der Lease keine einzige Textaenderung hat, gilt als gesendet. Folge: in derselben Sekunde zurueckgenommen + anderer aendert ANDERES Feld -> wird als abgelehnt gemeldet statt still; lieber einmal zu viel. Dazu refresh (jaira pull), das noch HadNewest fragt: gehoert zu Punkt 3, war uebersehen.
- **2026-12-29 05:50 · Sascha** — Punkt 3, Nachtrag: refresh (jaira pull, refsync.go) fragte HadNewest nach dem Text, jetzt heldAs; Test rot vor der Aenderung. MilestoneHad: Dateien von Milestones, dort bleibt eine abgelehnte Schreibung in der Warteschlange - nicht betroffen.
- **2026-12-29 05:50 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 05:51 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 05:51 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-29 05:51 · Sascha** — waiting: bug hunt (Agent) und Tests since 05:51
- **2026-12-29 06:25 · Sascha** — bughunt: change: blocker: core/refsync/local.go:103 (changedNothing) and core/gitref/local.go:296 (SameSince) - class: an entry whose lease is older than writes the remote has meanwhile taken; the whole range lease..commit counts as unsent, although part of it is in the history of the sha that is asked about, so a last write that changed nothing is told as lost. Same answer in every caller of heldAs: local.go:265, :288, :302, :451, lift.go:216, and Base/refresh in refsync.go:2300, :2396 (there it would refuse as unsent). Example: tree wt writes W offline, another tree's send (its own Flush, or settleLocal of a release) or a push killed before its bookkeeping puts W on the remote, wt's entry keeps the lease from before W; wt files the ticket with the same bytes, tidyLocal takes that commit away, a teammate then changes another field. wt's flush: Rejected, 'somebody else wrote it', a refused mark and a kept copy, although W is in the remote's history and nothing is lost; expected Sent with the Taken notice. Also when the ticket is judged by Base before another tree's chain X is sent and filed after it: the lease is then the base of X. Brought in by 870549b0e. ran: scratch test, 3 ways in (Base before the send, sent by the other tree's Release, killed after the push) + RecordFiled + elsewhereSets + Flush: all 3 Rejected at 870549b0e, all 3 Sent/taken with core/refsync of 73617e4ae; the control with a normal settle is Sent in both. What is missing: the writes the asked sha already contains are not left out of the range
- **2026-12-29 06:25 · Sascha** — hunt report: 1 finding, a change and a blocker, as a note on 3VFJ3F | read whole: core/gitref/local.go, core/refsync/local.go; read as the correction and what it touches: record/recordRef, Base, refresh, Pull, Flush in core/refsync/refsync.go, send.go, lost.go, lift.go, core/outbox queue/settle/track | not checked: Base and Lift giving the wrong answer were read, not run; the full test suite was not run
- **2026-12-29 06:25 · Sascha** — bughunt: done at 870549b0e - fix check, 1 findings (1 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/gitref/local.go core/gitref/subfolder_test.go core/outbox/outbox.go core/refsync/lift.go core/refsync/local.go core/refsync/local_test.go core/refsync/lost.go core/refsync/refsync.go core/refsync/send.go core/release/notes/3VFJ3F.md
- **2026-12-29 06:26 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-29 06:26 · Sascha** — Entscheidung (worker): eine Regel statt Sonderfaellen (gitref.Took): eine Schreibung ist in sha, wenn jeder Commit bis zu ihrem, der Bytes aendert, in der Geschichte von sha liegt (rev-list commit ^sha -- Datei ist leer). Die Lease wird nicht gefragt: sie kann aelter sein als das, was der Remote schon hat.
- **2026-12-29 06:27 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 06:27 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 06:28 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-29 06:28 · Sascha** — waiting: bug hunt (Agent) und Tests since 06:28
- **2026-12-29 07:02 · Sascha** — bughunt: change: blocker: core/gitref/local.go:298 - class: a git call whose EMPTY answer means 'the remote has the write' uses pathspec magic, which the inherited environment can switch off; run() passes the caller's environment on. Example: with GIT_LITERAL_PATHSPECS=1 exported (also what 'git --literal-pathspecs' hands its hooks and children) ':(top)<id>.md' matches no file, rev-list prints nothing, Took says true for every write, and a write that lost to somebody else is reported as sent, taken off the queue and neither told nor kept. Rare trigger, but silent loss of the write, hence blocker by the rule. The pathspec came in with 870549b0e (SameSince) and Took now carries every heldAs answer. Same magic without that consequence checked: core/gitref/gitref.go:1206, core/gitrepo/index.go:19. ran: GIT_LITERAL_PATHSPECS=1 go test ./core/refsync -run 'TestALostWriteWhose|TestAnEarlierWrite' (all 5 cases fail: 'is sent', '0 told, want 1'; they need the variable set)
- **2026-12-29 07:02 · Sascha** — bughunt: pre-existing: core/refsync/local.go:298-329 - class: when a chain is contested, the entry being sent is told as lost without asking whether the remote already has ITS write, so the verdict depends on which tree sends first. Example: wt's write is pushed and its command dies before the bookkeeping (entry still queued), the main tree writes the goal on top, ada changes the goal on the remote; wt sends first -> wt's write is told lost, taken=false, and its file marked refused, though it is in the remote's history; main sends first -> wt's is 'sent' (l.Tip is empty then and line 255 asks heldAs). Same with the ticket filed as it is in between. No data lost, a false 'lost'. blame: 92538c4fd1, fb02cb826c, 24dd44d333 (before the ticket). ran: scratch test through go test -overlay, SendLocal + setGoal(main) + elsewhereSets(goal) + FlushAll from either tree
- **2026-12-29 07:02 · Sascha** — hunt report: 2 findings, 1 change (blocker), 1 pre-existing, both notes on 3VFJ3F | read as a correction since 870549b0e: Took, heldAs and every caller (sendLocal, settleLocal, Lift.once, Base, refresh); core/refsync/local.go, send.go, lost.go, lift.go, core/gitref/local.go, core/outbox/outbox.go read along whole | not checked: the whole core/refsync suite, it hit go's 600 s default timeout on the loaded server and gave no verdict (gitref and outbox pass). The session's start text showed me the subjects of the last commits of the branch, so I was not fully blind to what the change is for
- **2026-12-29 07:02 · Sascha** — bughunt: done at ccfee6201 - fix check, 2 findings (1 change, 1 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/gitref/local.go core/gitref/subfolder_test.go core/outbox/outbox.go core/refsync/lift.go core/refsync/local.go core/refsync/local_test.go core/refsync/lost.go core/refsync/refsync.go core/refsync/send.go core/release/notes/3VFJ3F.md
- **2026-12-29 07:03 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-29 07:03 · Sascha** — decision (worker 2026-12-29): der Pfadfilter (pathspec) in gitref.Took faellt weg, nicht die Umgebung wird abgesichert. Took geht die fehlenden Commits durch und vergleicht den Text mit dem Stand davor; was sich nicht lesen laesst, zaehlt als Aenderung. Damit kann keine leere git-Antwort mehr 'gesendet' heissen. Ziel und Punkte des Tickets bleiben gleich.
- **2026-12-29 07:04 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
