---
id: 01MAZMR5F57KVD1AFY523VFJ3F
title: "Eine verlorene Schreibung gilt als gesendet, wenn der Ref denselben Text schon einmal hatte"
status: testing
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
updated-at: 2026-12-29T05:28:01Z
updated-by: Sascha
claimed-by: NVV6MG-803606
claimed-at: 2026-12-29T04:56:58Z
outcome-what: "Eine wartende Schreibung merkt sich ihren Commit in der lokalen Kette (outbox.Entry.commit). sendLocal, settleLocal, Base und jaira update fragen danach (heldAs) statt nach gleichem Text."
outcome-why: "Gleicher Text hiess 'gesendet'. Nahm eine Schreibung die vorige in derselben Sekunde zurueck und verlor, erfuhr es niemand."
outcome-resolves: "Punkt 1+2: der neue Test war rot und ist gruen. Punkt 3: Liste in der Notiz. Punkt 4: Release-Notiz. Geprueft: zwei Sender zugleich, Abbruch zwischen Ablehnen und Melden, Eintraege aelterer Versionen ohne Commit (weiter Textvergleich); Rechte nicht beruehrt."
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "gitref.WriteLocal entfernt (nur noch Tests riefen es), moveLocal und PutLocal zu einem zusammengelegt; superseded/waiting bleiben beide: einer liefert den Eintrag, der andere nur ja/nein"
---

# Eine verlorene Schreibung gilt als gesendet, wenn der Ref denselben Text schon einmal hatte

## Definition of Done

- [x] Ein Test ohne Zeitabhaengigkeit stellt den Fall in sendLocal nach und ist vor der Aenderung rot; zeigt er, dass der Fall nicht eintreten kann, steht das als Notiz hier und das Ticket wird zur Ablehnung vorgelegt
  proof: TestALostWriteWhoseTextTheRefHadBeforeIsTold (core/refsync/local_test.go); vor der Aenderung in 3 von 3 Faellen rot: 'is sent'
- [x] Eine verlorene Schreibung wird als verloren gemeldet, auch wenn der Ref denselben Text schon hatte
  proof: heldAs in core/refsync/local.go, benutzt in sendLocal; derselbe Test, dazu TestNoWriteGoesOverALostOneThatIsNotToldYet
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
