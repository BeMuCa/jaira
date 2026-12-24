---
id: 01MAJKK1Q0EMA70YNV2QKZ1CGZ
title: "jaira web: Execute auf der Handy-Seite, mit Face ID unterschrieben und vom Cockpit ausgefuehrt"
status: in-progress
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
updated-at: 2026-12-24T00:23:21Z
updated-by: Sascha
claimed-by: NX2CFP-778627
claimed-at: 2026-12-24T00:02:36Z
outcome-what: "Auf /waiting kann ein registriertes Handy entscheiden: ok/fix/ticket je Notiz, Text, Execute. Face ID oeffnet die Seite fuer 12 Stunden und unterschreibt einen Sitzungsschluessel, der jedes Execute unterschreibt. jaira web prueft und legt die Entscheidung ab, das Cockpit nimmt sie einmal, laesst sie noch einmal pruefen, fuehrt sein eigenes Execute aus und schreibt das Ergebnis zurueck. Neu: jaira web phone add|ls|rm, core/phone, docs/PHONE.md."
outcome-why: Am Handy konnte man wartende Tickets nur lesen; ein blosser Knopf haette auch einem Agenten gehoert.
outcome-resolves: "DoD 1-7: siehe Proofs. Geprueft: Nebenlaeufigkeit (12 gleichzeitige Cockpits, eines bekommt sie), Fehlerwege (Cockpit stirbt mittendrin: 'unclear', nie doppelt), ungewoehnliche Eingaben (Pfad als Id, fremde Notizen, kaputte Schluessel), Rechte (Herkunft, Host, Unterschrift, Terminal fuer phone add). Ganzer Weg in Chrome mit virtuellem Authenticator: 24 Pruefungen gruen. Offen: echtes Face ID auf dem iPhone."
review-summary: |-
  core/web/ui/src/pages/waiting/ui/WaitingPage.svelte load(): ein Fehler von /api/phone oder IndexedDB nimmt die ganze Liste mit - loadPhone fuer sich abfangen und den Grund daneben zeigen; ebenso unlock(): ein Browser, der nichts speichert, soll trotzdem offen sein
  core/web/ui/src/pages/waiting/model/waiting.ts reasonText/dodText/huntText sagen Saetze aus texts.ts ein zweites Mal, obwohl texts.ts jetzt mit gebaut wird - t.* aufrufen, die Kopien und den Test, der sie vergleicht, streichen
round: 2
back-from: critique
back-by: lane
back-count: 1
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
  proof: core/web/waiting.go Holds, internal/cli/web_phone.go standOf/workCommit; TestATicketThatMovedOnIsNotDecidedAbout; decide.test.ts 'what became of a decision, and a cockpit that is not there'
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
