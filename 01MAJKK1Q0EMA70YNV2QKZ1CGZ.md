---
id: 01MAJKK1Q0EMA70YNV2QKZ1CGZ
title: "jaira web: Execute auf der Handy-Seite, mit Face ID unterschrieben und vom Cockpit ausgefuehrt"
status: optimize
ready: true
creator: Sascha
assignee: Sascha
goal: "Eine Person entscheidet am Handy ueber ein wartendes Ticket (ok / fix / ticket je Notiz, Text, Execute), und das Cockpit auf dem Server fuehrt genau das aus. Ein Agent kann auf der Seite nicht fuer sie entscheiden."
context: |-
  Die Seite aus ATDBN1 zeigt nur an; entscheiden kann man am Handy nicht.
  Entschieden von Alex am 2026-12-24:
  - Die Seite loest das Cockpit aus: sie legt die Entscheidung lokal ab, das Cockpit fuehrt sein eigenes Execute aus (Worker- und PR-Tab inbegriffen) und schreibt das Ergebnis zurueck. Die Regeln bleiben an einer Stelle.
  - Jede Entscheidung wird mit einem Passkey (WebAuthn, Face ID) unterschrieben. Ein Knopf allein reicht nicht: ein Agent koennte ihn druecken, eine Unterschrift kann er nicht erzeugen.
  Verworfen: PIN (laesst sich mitlesen oder raten), einmalige Kopplung per Code (ein Agent auf demselben Rechner kann den gespeicherten Zugang lesen), Name aus dem privaten Netz allein (lokal faelschbar).
  Bekannte Grenze: ein Agent unter demselben Benutzer kann weiter 'jaira move --force' aufrufen oder Dateien von jaira austauschen. Das schliesst nur ein eigener Benutzer fuer die Agenten; nicht hier.
  Voraussetzung: Passkeys brauchen HTTPS und einen festen Namen; ein privater Proxy wie tailscale serve liefert beides, --allow-host aus ATDBN1 laesst den Namen zu.
definition-of-done: "Karte mit ok / fix / ticket je Notiz, Textfeld und Execute; Vorauswahl, Zeile vor dem Knopf und Weigerungen folgen executionOf des Cockpits; Test an denselben Beispielen"
tags: []
blocked-by:
  - 01MAJJX1VPY1GJF0VW6RATDBN1
related: []
follows: 01MAJJX1VPY1GJF0VW6RATDBN1
commits: []
created-at: 2026-12-23T23:25:40Z
updated-at: 2026-12-24T00:41:52Z
updated-by: Sascha
claimed-by: NX2CFP-1920988
claimed-at: 2026-12-24T00:35:28Z
outcome-what: "Auf /waiting kann ein registriertes Handy entscheiden: ok/fix/ticket je Notiz, Text, Execute. Face ID oeffnet die Seite fuer 12 Stunden und unterschreibt einen Sitzungsschluessel, der jedes Execute unterschreibt. jaira web prueft und legt die Entscheidung ab, das Cockpit nimmt sie einmal, laesst sie noch einmal pruefen, fuehrt sein eigenes Execute aus und schreibt das Ergebnis zurueck. Neu: jaira web phone add|ls|rm, core/phone, docs/PHONE.md."
outcome-why: Am Handy konnte man wartende Tickets nur lesen; ein blosser Knopf haette auch einem Agenten gehoert.
outcome-resolves: "DoD 1-7: siehe Proofs. Geprueft: Nebenlaeufigkeit (12 gleichzeitige Cockpits, eines bekommt sie), Fehlerwege (Cockpit stirbt mittendrin: 'unclear', nie doppelt), ungewoehnliche Eingaben (Pfad als Id, fremde Notizen, kaputte Schluessel), Rechte (Herkunft, Host, Unterschrift, Terminal fuer phone add). Ganzer Weg in Chrome mit virtuellem Authenticator: 24 Pruefungen gruen. Offen: echtes Face ID auf dem iPhone."
review-summary: "none"
round: 4
back-from: review
back-by: lane
back-count: 1
review-gaps: |-
  blocker: DoD 6 - the page refreshes itself (every 60 s and when it comes back to the foreground) and, when the ticket changed, silently puts the marks back to the preselection: WaitingPage.svelte load() replaces marks[c.key] and says nothing. A person marks an edge fix, an agent writes any note, the page refreshes, and Execute now signs ok: the ticket is accepted instead of given back, and the signature holds because it names the new stand. Seen in Chrome against a real jaira web. Ticks on seen items are lost the same way
  note: edge: fix-now: Lock works in one tab only - a second open tab keeps the session key in memory (WaitingPage.svelte loadPhone checks only the end time and the registered phones) and goes on signing; look at passkey.kept() before signing
  note: limit: jaira web phone add asks for a terminal, which a program running as the same user can fake (script -qec); docs/PHONE.md names that such a program is not stopped
  note: limit: not tried on a real phone, with tailscale serve or with a live cockpit; Chrome with a virtual passkey went through code, Face ID, Execute and take
test-verdict: "pass: Runde 1 ganze Suite gruen (go test ./... RC=0, -race core/phone core/web, Cockpit 1255, Seite 61, dist frisch, shipped-manifest), Runde 2 die betroffenen Teile erneut gruen. DoD 1-7 im Baum geprueft. Ganzer Weg in Chrome mit virtuellem Authenticator gegen das echte Binary: 24 Pruefungen (falscher Code, ohne Nutzerpruefung, Schluessel nicht auslesbar, Ticket geaendert, Sperren, Handy entfernt). Zwei Schreiber: 12 gleichzeitige take, eines bekommt die Entscheidung. Nicht geprueft: echtes iPhone, tailscale serve, ein laufendes echtes Cockpit (Vertrauensfrage von Claude Code)."
hunt-verdict: "pass: bughunt done at a3184f4f9, 0 change, 0 pre-existing; Runde 1 hatte 2 Kanten, beide geschlossen"
review-verdict: "send-back: DoD 6 - a ticket that changes while the person marks it resets fix to ok without a word, and Execute then accepts it"
review-round: 3
review-verdict-gaps: |-
  blocker: DoD 6 - the page refreshes itself (every 60 s and when it comes back to the foreground) and, when the ticket changed, silently puts the marks back to the preselection: WaitingPage.svelte load() replaces marks[c.key] and says nothing. A person marks an edge fix, an agent writes any note, the page refreshes, and Execute now signs ok: the ticket is accepted instead of given back, and the signature holds because it names the new stand. Seen in Chrome against a real jaira web. Ticks on seen items are lost the same way
  note: edge: fix-now: Lock works in one tab only - a second open tab keeps the session key in memory (WaitingPage.svelte loadPhone checks only the end time and the registered phones) and goes on signing; look at passkey.kept() before signing
  note: limit: jaira web phone add asks for a terminal, which a program running as the same user can fake (script -qec); docs/PHONE.md names that such a program is not stopped
  note: limit: not tried on a real phone, with tailscale serve or with a live cockpit; Chrome with a virtual passkey went through code, Face ID, Execute and take
review-check: |-
  1. On the computer, in the repository, run: jaira web --no-open --port 7420 --allow-host <machine>.<tailnet>.ts.net
  2. In a second terminal run: tailscale serve --bg 7420
  3. Run: jaira web phone add iPhone - it prints a code
  4. On the phone open https://<machine>.<tailnet>.ts.net/waiting, type the code, press Register - Face ID asks, then the button Unlock with Face ID to decide appears
  5. Press it - ok / fix / ticket buttons appear under each note, and a line Open until ...
  6. Press fix on a note that was ok - the line above Execute says give back with 1 note to fix. Do not press Execute yet
  7. On the computer run: jaira note <id> "test" for that ticket
  8. Switch to another app on the phone and back - the page must say that the ticket changed, and your fix must not have turned into ok unseen. Today it does: the line says Execute: done and nothing else
  9. With a Claude Code session with the cockpit open in the repository, press fix and Execute - within a minute the page says what became of it, and the ticket is back with its worker
  10. Press Lock - the ok / fix / ticket buttons are gone until Face ID
---

# jaira web: Execute auf der Handy-Seite, mit Face ID unterschrieben und vom Cockpit ausgefuehrt

## Definition of Done

- [x] Karte mit ok / fix / ticket je Notiz, Textfeld und Execute; Vorauswahl, Zeile vor dem Knopf und Weigerungen folgen executionOf des Cockpits; Test an denselben Beispielen
  proof: core/web/ui/src/pages/waiting/model/decide.ts planOf ruft executionOf, summary und executeRefusal des Cockpits selbst auf; decide.test.ts 'Execute: ...' (11 Beispiele)
- [x] Die Seite wird einmal mit Face ID (Passkey, Nutzerpruefung verlangt) geoeffnet und bleibt 12 Stunden offen, danach oder nach 'Sperren' fragt sie neu. Beim Oeffnen erzeugt das Handy einen nicht auslesbaren Sitzungsschluessel (WebCrypto, extractable false), den der Passkey unterschreibt; jedes Execute wird damit still unterschrieben, ohne neue Abfrage. Tests: ohne Sitzung, abgelaufen, falscher Schluessel, falscher Host, ohne Nutzerpruefung (Entscheidung Alex 2026-12-24)
  proof: core/phone/verify.go verify + passkey.ts open/lock; TestWhatIsNotSignedByThePhoneIsRefusedTwice (no session, expired, another passkey, another session key, another host, nobody verified)
- [x] Die Unterschrift gilt einmal, kurz, und nur fuer dieses Ticket, diesen Commit und genau diese Auswahl; Wiederholen und veraenderter Inhalt werden abgelehnt; Test
  proof: core/phone/store.go Submit; TestASignatureCountsOnceAndShortly, 'the choice changed' in TestWhatIsNotSignedByThePhoneIsRefusedTwice
- [x] Ein Handy wird nur mit einem Einmalcode registriert, den die Person am Rechner anfordert; der Code verfaellt nach wenigen Minuten und Versuchen; registrierte Handys lassen sich auflisten und entfernen; Test
  proof: core/phone/store.go NewCode/openCode/Register, internal/cli/web_phone.go; TestACodeRegistersOnePhoneForAFewMinutesAndTries, TestPhonesAreListedAndRemoved
- [x] Das Cockpit prueft die Unterschrift selbst noch einmal, bevor es ausfuehrt, fuehrt jede Entscheidung hoechstens einmal aus und schreibt Ergebnis oder Grund der Weigerung zurueck; Test
  proof: register.tsx phoneDecisions ueber 'jaira web decisions take' (store.go Take: erst genommen, dann geprueft); TestOneOfManyCockpitsTakesADecision, board.test.ts 'a decision signed on a phone'
- [x] Hat sich das Ticket seit dem Anzeigen geaendert (Lane, Commit, Notizen), wird nichts ausgefuehrt und die Seite sagt es; laeuft kein Cockpit, bleibt die Entscheidung liegen und die Seite sagt es; Test
  proof: core/web/waiting.go Holds, internal/cli/web_phone.go standOf/workCommit, decide.ts carried; TestATicketThatMovedOnIsNotDecidedAbout; decide.test.ts 'a ticket that changes under the marks' und 'what became of a decision, and a cockpit that is not there'
- [x] Ohne --allow-host und ohne registrierten Passkey aendert sich an jaira web nichts; Hilfe, Release-Notiz und kurze Anleitung nennen auch die bekannte Grenze (jaira move --force)
  proof: TestWithoutAllowHostThereIsNoPhone, TestAllowHostReadsAndNeverWrites unveraendert gruen; docs/PHONE.md 'What does not', core/release/notes/KZ1CGZ.md, Hilfe in internal/cli/web.go

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-23 23:26 · Sascha** — Alex 2026-12-24: Face ID einmal beim Oeffnen der Seite, nicht bei jedem Execute; das ersetzt 'jede Entscheidung wird mit dem Passkey unterschrieben' im Kontext. Teamlead: kein blosses Sitzungs-Cookie, sonst koennte ein Agent auf dem Rechner eine Entscheidung direkt ablegen. Der Passkey unterschreibt den Sitzungsschluessel, der Sitzungsschluessel die Entscheidung; das Cockpit prueft beide. 12 Stunden sind der Vorschlag des Teamleads.
- **2026-12-24 00:02 · Sascha** — Teamlead 2026-12-24: freigegeben fuer heute Nacht, Rechner bleibt bis 08:00 an. Zweig steht auf feat/atdbn1; nach dessen Merge upstream/master hereinholen. Die Seite /waiting und core/web/ui wiederverwenden, Regeln aus jaira-cockpit/hooks/board.ts importieren. WebAuthn moeglichst mit der Go-Standardbibliothek pruefen (ES256), sonst die Abhaengigkeit begruenden. Face ID laesst sich hier nicht echt testen: mit dem virtuellen Authenticator von Chromium pruefen und im Bericht sagen, was am Handy noch zu pruefen ist. Umfang klein halten; waechst eine Regel mit jeder Runde, die kleinere Loesung nehmen. Kein PR. Last: nice -n 19, GOMAXPROCS=4 go test -p 2.
- **2026-12-24 00:02 · Sascha** — parent session: uds:/run/user/1000/cc-socks/4072.sock
- **2026-12-24 00:05 · Sascha** — Entscheidungen des Workers, je mit Grund (offen fuer Widerspruch): 1) Lesen bleibt wie in ATDBN1 ohne Face ID moeglich; Face ID oeffnet das Entscheiden. Ein Sperrbild nur im Browser waere vorgetaeuschter Schutz. 2) Geprueft wird an einer Stelle, in Go (core/phone): der Server beim Annehmen, und das Cockpit noch einmal ueber 'jaira web decisions take', das die Entscheidung unter einer Sperre als genommen markiert, BEVOR sie geprueft und ausgefuehrt wird - hoechstens einmal, auch nach einem Absturz. 3) 'kurz' heisst: eine Unterschrift muss binnen 2 Minuten beim Server sein; angenommen liegt sie hoechstens bis zum Ende ihrer 12-Stunden-Sitzung. 4) 'phone add' geht nur an einem Terminal (wie move es prueft). 5) Kein CBOR und keine neue Abhaengigkeit: getPublicKey() liefert SPKI, crypto/x509 und crypto/ecdsa reichen; die Attestation ist 'none', das Handy nennt seinen Schluessel so oder so selbst. 6) Face ID am echten Handy bleibt ungeprueft und steht im Bericht (Vorgabe Teamlead), kein eigener DoD-Punkt.
- **2026-12-24 00:23 · Sascha** — critique: core/web/ui/src/pages/waiting/ui/WaitingPage.svelte load(): ein Fehler von /api/phone oder IndexedDB nimmt die ganze Liste mit - loadPhone fuer sich abfangen und den Grund daneben zeigen; ebenso unlock(): ein Browser, der nichts speichert, soll trotzdem offen sein
core/web/ui/src/pages/waiting/model/waiting.ts reasonText/dodText/huntText sagen Saetze aus texts.ts ein zweites Mal, obwohl texts.ts jetzt mit gebaut wird - t.* aufrufen, die Kopien und den Test, der sie vergleicht, streichen
- **2026-12-24 00:27 · Sascha** — bughunt: change: core/phone/store.go:336 - class: a waiting decision that can no longer be carried out still counts as "on its way" until a cockpit looks or 24 h pass (keepFor); two ways into it: its session ended, or its phone was removed. Submit asks only for State != Done, and web/phone.go:72 with ui model/decide.ts:65 goes on saying "the decision waits until one is opened", Execute disabled (WaitingPage.svelte:178), although verify will refuse it. docs/PHONE.md says it waits "until the 12 hours are over; the page says that too" - the page does not. Example: no cockpit open, Execute 5 min before the 12 h end, new Face ID after it: a second Execute is refused with "a decision about this ticket is on its way already", 11 h later still; same for a newly registered phone after "phone rm" of the lost one. Nothing wrong is carried out, and opening a cockpit clears it: an edge, no blocker; ran: scratch test in core/phone (Submit, clock past the session, Submit again; and Remove, Register, Submit), both refused
- **2026-12-24 00:27 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2417 - class: a press that did something without reaching the last lane is reported to the phone with moved=false, which the page writes in red as "Not carried out: ..." (ui model/decide.ts:68); places: heldInSignoff starting the pull request lane (register.tsx:1403-1408), accepting stopped after an approval lane was passed (register.tsx:1282-1291, at != w.lane). Example: board with .jaira/pr-when signoff, accept from the phone: the pull request lane starts and a note is written, the phone shows "Not carried out: <id> stays in signoff: opening the pull request ...". The text behind the colon is right in the first place, the verdict before it is not; an edge, no blocker; read
- **2026-12-24 00:27 · Sascha** — hunt report: 2 findings, both change, no blocker, as notes on KZ1CGZ | read whole: core/phone, core/web (web.go, phone.go, waiting.go), internal/cli/web.go, web_phone.go, web_waiting.go, the ui pages/waiting; NOT read whole: the cockpit hooks (board.ts, register.tsx, texts.ts) - the diff and the functions the phone path calls (carryOut, accept, giveBack, once, refreshBoard, snapshotOf, gapItems); board.test.ts, web_test.go, waiting.test.ts, README.md, docs/COMMANDS.md as a diff; ui/dist and shipped.sha256 not read (go test ./core/shipped passes) | not checked: a real phone (Face ID, and whether Safari still allows credentials.create after the awaited code check), tailscale serve, a live cockpit; phoneDecisions sets phoning only after await carries, so the minute and the ten-second timer can both enter - no harm found, take hands each decision out once
- **2026-12-24 00:27 · Sascha** — bughunt: done at acdf295dd - 2 findings (2 change, 0 pre-existing) in 37 files, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/phone/export_test.go core/phone/phone_test.go core/phone/phonetest/phonetest.go core/phone/store.go core/phone/verify.go core/release/notes/KZ1CGZ.md core/shipped/shipped.sha256 core/web/phone.go core/web/ui/dist/assets/index-4y8sBKtf.css core/web/ui/dist/assets/index-B8ANNIJw.js core/web/ui/dist/assets/index-C9ftKLd7.js core/web/ui/dist/assets/index-ODfSTEog.js core/web/ui/dist/index.html core/web/ui/src/pages/waiting/api/phone.ts core/web/ui/src/pages/waiting/model/decide.test.ts core/web/ui/src/pages/waiting/model/decide.ts core/web/ui/src/pages/waiting/model/passkey.ts core/web/ui/src/pages/waiting/model/waiting.test.ts core/web/ui/src/pages/waiting/model/waiting.ts core/web/ui/src/pages/waiting/ui/DecideForm.svelte core/web/ui/src/pages/waiting/ui/PhoneBar.svelte core/web/ui/src/pages/waiting/ui/WaitingCard.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte core/web/waiting.go core/web/web.go core/web/web_test.go docs/COMMANDS.md docs/PHONE.md internal/cli/web.go internal/cli/web_phone.go internal/cli/web_phone_test.go internal/cli/web_waiting.go
- **2026-12-24 00:33 · Sascha** — Runde 2: beide Kanten der Jagd geschlossen (store.go Current: eine wartende Entscheidung, deren Sitzung endete oder deren Handy entfernt ist, ist vorbei und blockiert nichts; die Seite nennt 'nicht bewegt' kein Scheitern mehr). Sackgasse: ein echtes Cockpit in einem Wegwerf-Repo braucht die Vertrauensfrage von Claude Code, die nur eine Person beantwortet - nicht geprueft. Und: ein Test mit tmux braucht 'tmux -f /dev/null', sonst stellt tmux-continuum alte Fenster der Person her.
- **2026-12-24 00:33 · Sascha** — waiting: bug hunt round 2 (subagent) since 01:33
- **2026-12-24 00:34 · Sascha** — hunt report: 0 findings, 0 change | read only as a diff since acdf295dd, with the surrounding code: core/phone/store.go, phone_test.go, core/web/phone.go, register.tsx phoneDecisions, ui decide.ts, decide.test.ts, WaitingPage.svelte, shipped.sha256; no module read whole; ui/dist not read, but a fresh vite build is identical to it; go tests of core/phone (three also with -race), core/web, core/shipped, internal/cli (Phone|Decision) and the 36 waiting ui tests pass | not checked: a real phone (Face ID, Safari), tailscale serve, a live cockpit, the cockpit's own tests; the hunter saw the ticket's full text by mistake before the hunt, so these eyes were not quite fresh
- **2026-12-24 00:34 · Sascha** — bughunt: done at a3184f4f9 - 0 findings (0 change, 0 pre-existing) in 39 files, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/phone/export_test.go core/phone/phone_test.go core/phone/phonetest/phonetest.go core/phone/store.go core/phone/verify.go core/release/notes/KZ1CGZ.md core/shipped/shipped.sha256 core/web/phone.go core/web/ui/dist/assets/index-4y8sBKtf.css core/web/ui/dist/assets/index-B8ANNIJw.js core/web/ui/dist/assets/index-C9ftKLd7.js core/web/ui/dist/assets/index-CqQvH878.css core/web/ui/dist/assets/index-ODfSTEog.js core/web/ui/dist/assets/index-PGDICYvH.js core/web/ui/dist/index.html core/web/ui/src/pages/waiting/api/phone.ts core/web/ui/src/pages/waiting/model/decide.test.ts core/web/ui/src/pages/waiting/model/decide.ts core/web/ui/src/pages/waiting/model/passkey.ts core/web/ui/src/pages/waiting/model/waiting.test.ts core/web/ui/src/pages/waiting/model/waiting.ts core/web/ui/src/pages/waiting/ui/DecideForm.svelte core/web/ui/src/pages/waiting/ui/PhoneBar.svelte core/web/ui/src/pages/waiting/ui/WaitingCard.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte core/web/waiting.go core/web/web.go core/web/web_test.go docs/COMMANDS.md docs/PHONE.md internal/cli/web.go internal/cli/web_phone.go internal/cli/web_phone_test.go internal/cli/web_waiting.go
- **2026-12-24 00:35 · Sascha** — waiting: review lane (new agent) since 01:35
- **2026-12-24 00:39 · Sascha** — review: done at a3184f4f9
- **2026-12-24 00:39 · Sascha** — review: blocker: DoD 6 - WaitingPage.svelte load() replaces the person's marks with the preselection when the stand changed, without a word. Reproduced in Chrome (virtual passkey) against a real jaira web: marked fix, 'jaira note' by an agent, visibilitychange, the summary went from 'give back with 1 note to fix' to 'Execute: done', and 'decisions take' handed out choice accept. Wanted: the card says that the ticket changed since the person marked it, and Execute does nothing until they have seen it; a mark on a note whose text is unchanged should not be lost. Test it. In the same round the fix-now edge from review-gaps: Lock in one tab does not lock another. Ran green: go tests of core/phone and core/web (-race), core/shipped, internal/cli (Web|Phone|Waiting|Decision), 61 ui tests, 1255 cockpit tests (claude plugin test); a fresh vite build equals ui/dist.
- **2026-12-24 00:41 · Sascha** — Runde 3: Marken bleiben an ihrer Notiz (decide.ts carried), nach einer Aenderung sperrt Execute, bis die Person 'I have looked' drueckt; Sperren gilt in allen Tabs (isOpen liest IndexedDB); Geschwister gefunden und geschlossen: beim Auffrischen klappte die erste Karte von selbst auf, also konnte ein anderes Ticket unter den Finger rutschen. e2e: 32 Pruefungen in Chrome gruen.
