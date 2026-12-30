---
id: 01MAZ89ZH7FMTFNV1AVFVQQMT1
title: "Checkliste: Reste aus 5AVTFV bei Ueberschriften ohne Leerzeichen und zitierten Ueberschriften"
status: testing
ready: true
creator: Sascha
assignee: Sascha
goal: "Es gibt eine klare Regel, welche #-Zeile unter Options und After done einen Abschnitt beginnt, und die Liste wird ueberall gleich gelesen."
context: |-
  Reste aus Review und Fehlersuche von 5AVTFV (2026-12-28); keiner blockiert, es sind seltene, von Hand geschriebene Texte.
  Stelle: core/ticket/sections.go:117 und :124. Es braucht zuerst eine Regel, sonst zieht jede Korrektur die naechste nach sich (5AVTFV brauchte sechs Runden).
definition-of-done: "Regel entschieden und als Kommentar bei sections.go: wann oeffnet '##Plan:' oder '#Plan' unter Options einen Plan, wann ist es Text wie '#12 see the plan'"
tags:
  - core
blocked-by: []
related: []
follows: 01MAYSJ2YDZT2GK7RWE45AVTFV
commits:
  - a5f569f79cbf361ff2fdfac98fad8ecc3ee12524
  - 4cc572ea22f61a13bbc3a85d49333478ef1a27ed
  - c8bbd5ff6f338c11bef1f883097161dd52ce27b6
  - bb42c71456710a3399ab6c22b8c90cc46d24db07
  - c9026e83932b9b0482f367c74d39559f6a1fa774
  - 4fe251890e59a87290d16a721df36938f3566700
  - 1033c566a5359011ed800b8c8e2f51a6df57ca87
  - 69c9ba1eab6c3cd793dc2578c0b713d3c08e5a3c
  - 9498b786f2a282824e6c6f75ef55814d9522af62
  - d9aa969a73cf4e82a3dc128f79024fe59a618cc6
  - b9a446fce706b96cd796bb0dccc1719d1bfa5b5c
  - 12368ea653653d3b6d674a9ca164aad71ccb448c
  - 3f6cda5ee70989de285646c6e182c5fc871f7a7b
  - be008aa064dbe40aee7f081036a6a8de32c00975
  - 420f926b3b7ee2a645551148c873bd8160e14177
  - 023e5ecca2581945f26d05e6d652b858ab836e87
  - a5c4390c8a4fb0bcfa8a44ccd4c75e46812f3517
  - 08ef5e986059bad11764c308c2ca8ba87c255d30
  - 6f29c2e4eeb22783b60a8feeb7a1c0e1e12ec308
  - 43e8cf607a02cdce7a844e61da55ac3324c0ed55
  - b1bc242f207e68ba9d1832cfedf25186ee5ab1f4
  - 32b2d7a283acfb8369c53278649fcff3bb9db4ad
  - f57dbb5af4f0e70ec412016e0dd4d3b17b3c13f4
  - 10db390fea52a7e0f683a8709e20d0971d445d24
  - 009126785360b3e83790e1f8eadce398080e37b3
  - 68deb5090a735b5e9cd2ad6ca7c4d71934a92880
  - 01f762a9786876d4cd857a912fa2ee11132e3b93
  - a95ff810d998a777819c231c8952171bb20247a4
  - b773032dc85150673ffc5fbccbb337870e686804
  - b2aca753c013df39532d622e0c0d5a18f1de4c03
  - 8d52f696ee89d4c4ee6f49ccc5f41a40f6842fa4
  - bf74d05d1ae54448d93ffb939593ecb756c06fad
  - ef52d434e5faf5ca4fc0df3ecdcb028e5191a0ac
  - b9c935e7d7c70a7314fe31b83e897da14a80c1f9
  - ad5e96a06cfd40f7c3947a93b11f52c735ae0cf2
  - b1e8c95e369efc99d8860fad7becc73a5bf4c85d
  - 110dbfc60b4bc08c8b14c18021edb0208d3cd807
  - a51f7ec52966e2ad7dda2cec694c68800e01dad6
  - 7287aab602478c63657d88300bd1c55efbafef48
  - ddca89978c43c631d8709ddde897a8198f31a0e0
  - 8e382fb1e6ca59c9870aaa518f37441484cfed43
  - 7c37aab8ac9e790d1f32b4519e51e07537702b62
  - 6d5262faa2aa92328c228c439127e4aff0ec58b2
  - ae585793a0f315e285155f36c4dd3098efba82e5
  - f9336c2d1fcdda6386b614e606191f52b2c56c42
  - f5344fe85f7110c3cac504c2fb8bf0c9c108285e
  - 4fe6cfa2a2b7d77d2a2a52e9c7d08b8fe23eef9e
  - b6ad577c29c37b692dddfa9e9c6b061e4e907e16
  - 0cf9eec8c0023ecf5f27f1431671874a7fa68c5d
  - 933c748ff48888d6693e2c36ee19b480507ef366
  - 4e806bb60b8055d9ad6d86891f1890450960f8b0
  - 8a9839a9925dbb7c62f6f84e6127d7441c329763
  - ba138878613b182f100185ceffa9c585d0c8fee6
  - baa46bfcb0c3c4988b8df7bdbf94f5ecaad25acb
  - cbd942f4961238583cd0a5b799daea665bd1607d
  - 983c3663b08dbb199140a339d1af0f7b6769e21c
  - cf5c7303ccc19651355dfb4fc1212a25f06d11af
  - 8f049810df487d21ba132b6d430c999dc2460afd
  - 89c6b2fd1259bf7da34eb3a1f261568920622c15
  - ded017f79078926215c9bab803bff6892afbd709
  - a5511f04fc13cd35a61d3c78f0681b53e09cbcbf
  - d52026a64805df26898004a4b886903e9dbf4829
  - 08169b990b4af9cd11e5eacab31afd67fd6ef321
  - be6eb64034019c357572e0b262a41cc4ea155e1d
  - 90d46a0889fbaffdbbfa575f808c7e1496d0955e
  - c8efb32d7f7b615714e45e9bb7b0dff1118de77a
  - db6fd1a2ced199b8a3e91fb0fed9b457c479dde6
  - 44aaa640a0d815d57402a7b7cc9d3f7eb112236f
  - 5b25a0e51dab33109e0be91e831c52c424d66dae
  - f01546024902c38c3fd419469e75333c1cae8926
  - 8c353f42283a75667c070f055e25ea92970ba064
  - aa02a5703a5695c6103b694283d288fefd06ad86
  - 44a76f492baa0b272654bfcb68f39d00938297ac
  - 1addede4a9764a32a29e9f6284189c0e8b47c75a
  - 7e367aba101ed49da4e119985c0f8abba9d1216e
  - 571c46576a0094e6dd7781959e79037217c91d78
  - 3f6cca8bcf42f9a5909b16453caa0a39b25a0b65
  - cdafce7692c5800698c3247a0c680d059f5b807e
  - 77f0702c07c5c5f079571efe3447a7bfe3bfd0d1
  - 7ca611a5ff67a99ddbf18f5e82b2f0204133fe3a
  - 656f9530eabfdb73eec28b7df6c50993501168bf
  - ccef9aee384eaa08d9b890b8fde68ca1cb4c1378
  - 478fbdec6f06060889eca165cddc4616b7a35857
  - 127f3db57de1e8cff4afa1b6107d0fe2b764f61c
  - 0d5226c15f733ad922cb874f275a59863b1d3733
  - 9c5c9184e23fb6808584b0bf8c3416f21fb2cbaa
  - 9be3d4ff721bc1336600239d5d3ec6e33f977094
  - 8b87b811d28f72327d56ab7a2950467a6b11750a
  - 6d2f9e8a1a7df503a2cb0178dd93a4e958347ef1
  - 83c6226a731988c022b1bb7c5441f294e682c3cd
  - 8d91ed97e6dfa8023904c55c54d777ee1400afdc
  - 80e2a892c64032bfe438375884c15bdfb2829bcf
  - 10f0c1eaba803f81e50cebc605ed5bcb61b8d2a8
  - f29a3eef4a5ebc349cba976cabc7872bd950c749
  - ed88d2e679eea25a57bc1c1ea59e7c5f33f873e8
  - 55905e313c18a206af67b6acb0fd25c9b39fa1ef
  - be3d41fd6d87ad742257668c0b75a120700f3bd2
  - d2eb793fee1fe28f51e71710fa72a1548a567da2
  - 7d86e20cf7c70162ed35714f75f58d38ba1532d8
  - 248d1f217ae2a98cd1d62b58265555ebe60052a6
  - 1b0a180077533f278552c837ec5d48b49175660c
  - 164b57e4a542999e8bb902eb70e77b888f4264e7
  - dab7bcedc29cb4d53a6a1c971fe463ed26f93421
  - 7a22320496b2557e1ae2bd2a1f9fe9f18398dd1b
  - 4ed8396bb4539182bf623f60d600ffd10475651c
  - 15d34cd0f787593853069654a0a83b37e610d89a
  - f11bad53595918428fff9f307c8ac7e495e0c653
  - 8d1c083dcdc121826708a3a0d3a6e1d5a434e960
  - 5266d62985645feefd2286f54064c8caea0a67d6
  - cc01e084fed323925fc2dd3f126231f8c959c987
  - 0ae302a331f35accd5f4bb3b8d7e6410a5298c2d
  - 17153a8ba5afd3a3f6ffc62bfc2864d1ab7089c1
  - d315c2a1243c557087bf27c4a512d4eb704820e7
  - 575eaab8553f6b1546fed8d74d23ed43d9063194
  - 464ac44f975e5ca1e1bb346149d48a2c2cf02773
  - 2c496a3d0b72b55a3aae82c4eadbb581966a7159
  - 9dc5d8c280c25e614f881540d91ebb902321b705
  - 2881ec458ea645c4fc2620ab4fe6dcb9e041d29d
  - 4fabdec91cd9a664739b94a42d345d93b6cc392d
  - 46d45a080b2b37d3ef6faeb279c2b64d2b8f38c7
  - 9e710b73ef59dc843f8e9b78151fe6fa99cd8b82
  - 16a931078a03a442d884cb8c19fa2f813e374738
  - 20cffa5511ce0f9798a99bb9442857954c5b5391
  - 6eca94e40ea575b6289276f57813a66de732943e
  - 276ef9126dff020e4ca2ffdac10fb77806affd38
  - 096e3e495eb1409118d61b71eefe59cb93ff3639
  - cd175a548ad50b46d84e5f97ddf0c94e7651313b
  - bfa2902147088fe4ce2710a20286866cebd3d3bc
  - 095e96a3ace876406ab87ca7b509a9fac047b62d
  - 3b5aa472beaa21dbe00343dc5779372ded207b40
  - 068893779e9331599455fd973f9a996499529183
  - b3eae9a0684bcb74a52fa9abe753c075171294f1
  - 36c22660005e2af369d812398060aa8412d3c177
  - ed840089a94dec0e5093258df219db6885ad6378
  - 6729a3c1121dc045b6a72aa53292e8878746e464
  - d34fa3cb206eea147f0fb251c771ba8da64379b0
  - 3a9d95cccb96ae235543cfdc2b6d677a204dc48c
  - ef9ceeec8582d31c17497868e0b50b7670603776
  - 144cbe114c2bcad4cb5a2b31d8921eb2d0e2be83
  - 99cbb4c4013866fcfd6caa6ceba46f3e52cda057
  - 94af638175937a08ff45f024f01bda394bd65d4b
created-at: 2026-12-28T21:18:36Z
updated-at: 2026-12-30T06:36:29Z
updated-by: Sascha
claimed-by: NVV6MG-3815
claimed-at: 2026-12-30T05:39:44Z
outcome-what: "one rule for which # line opens a checklist; a quoted Definition of Done below After done counts in both sections; progressNotes/trimNotes read dated notes only"
outcome-why: "a quoted or glued # line moved ticked options to the plan, or hid criteria from the move gate; list bullets were counted as notes"
outcome-resolves: "rule commented above scanSections; cases in sections_test.go and noteslast_test.go; release note written"
executed-by: sonnet-5-6 medium
review-summary: none
review-gaps: none
test-verdict: "pass: at a5f569f79 core/ticket, core/gate, core/move, internal/wintrap, shipped-file check, internal/cli (-run Note|Resume|Dod|Logbook|Plan|Show|Lane|Option), internal/tui (-run Detail|Checklist|Note), go vet all green; scratch board: quoted '## Plan the rollout' below Options keeps ticked planning, fenced ##Definition of Done below After done is refused by move to done (rc=3); unknown ticket rc=5; two parallel notes both land, a list stays inside its note. Whole suite not run yet."
hunt-verdict: "fail: a newly opened glued Plan refuses the glued Definition of Done / After done below it"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# Checkliste: Reste aus 5AVTFV bei Ueberschriften ohne Leerzeichen und zitierten Ueberschriften

## Definition of Done

- [x] Regel entschieden und als Kommentar bei sections.go: wann oeffnet '##Plan:' oder '#Plan' unter Options einen Plan, wann ist es Text wie '#12 see the plan'
  proof: core/ticket/sections.go: comment 'Which # line opens a checklist is one rule' above scanSections
- [x] Eine zitierte Zeile mit 'plan' unter Options nimmt keine angehakten Optionen mit; Test
  proof: core/ticket/sections_test.go TestSectionsOfHeadings 'quoted fence/comment/item text below options'
- [x] Ein '##Definition of Done' in einem Codeblock unter After done: move und logbook urteilen gleich; Test
  proof: core/ticket/sections_test.go 'quoted ##Definition of Done below after done' rows: boxes counted as DoD, which move gates
- [x] internal/cli/tickets.go:946 und resume.go:254 zaehlen nur echte Notizen, nicht jede Zeile mit '- '; Test
  proof: internal/cli/noteslast_test.go TestNotesAreReadPastALineThatIsNoSection
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/VQQMT1.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 05:39 · Sascha** — Teamlead 2026-12-30 (Alex away, limit short): subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR.
- **2026-12-30 05:41 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 05:41 · Sascha** — decision (worker 2026-12-30): a section name counts bare, with or without a colon ('#Plan', '##Plan:'); a plan name among other words ('#12 see the plan', '## Plan the rollout') is text where it was quoted or glued; Definition of Done and After done names keep counting as before. Quoted '## ...' exception now holds below After done as well as below Options, so move and logbook see the same boxes. Real notes = ticket.Notes' dated entries.
- **2026-12-30 05:55 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 05:55 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 05:55 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 05:55 · Sascha** — critique/optimize: nothing to change. Weighed: quoted '## ... definition of done ...' below After done now moves the following boxes to the criteria (stricter, intended); unquoted '## Plan:' below After done stays a subheading as before (edge, unchanged).
- **2026-12-30 06:05 · Sascha** — waiting: bug hunt (subagent) since 06:06
- **2026-12-30 06:06 · Sascha** — bughunt: change: blocker: core/ticket/sections.go:139 - class: a quoted line (indented, in a fence or comment) below "## After done" now counts as a heading (level >= 2; a bare Plan name, or any Definition of Done / After done heading), so it cuts the after-done list and moves what follows into another checklist; example: after-done "- [ ] upload", next line "  ## Plan", then "- [ ] tag": tag is now a Plan item (before: after=[upload, tag]). logbook gates on after-done only (internal/cli/logbook.go:313, core/ticket/store.go:882), so a ticket already in done files with tag still open. Same with a fenced "##Definition of Done" (tag becomes DoD) and "## Plan:" in a comment (tag becomes Plan). Also AddItem: after-done item "upload...\n## Plan\nsection" then a second add inserts the second item between the first and its further lines (core/ticket/checklist.go itemEnd stops at the new heading). ran: go test -run ZZProbe on copies of HEAD and HEAD~1 (old keeps all in after-done, AddItem intact); logbook gate: read
- **2026-12-30 06:06 · Sascha** — hunt report: 1 finding (1 change, blocker), note on VQQMT1 | read whole: sections.go, sections_test.go, body.go, resume.go, noteslast_test.go, release note, bodyview.go, checklist.go; tickets.go around show/trimNotes and its change | not run: the full test suite, and the logbook command end to end (gate read in code only)
- **2026-12-30 06:06 · Sascha** — bughunt: done at a5f569f79 - first hunt, 1 findings (1 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/VQQMT1.md core/ticket/body.go core/ticket/sections.go core/ticket/sections_test.go internal/cli/noteslast_test.go internal/cli/resume.go internal/cli/tickets.go
- **2026-12-30 06:07 · Sascha** — testing: class: a quoted line below After done moves boxes OUT of After done; fix: only a Definition of Done name opens there, and it adds the section (union with After done) instead of replacing it; itemEnd keeps an indented heading that keeps the section
- **2026-12-30 06:07 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 06:08 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 06:09 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 06:09 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 06:09 · Sascha** — waiting: bug hunt of the fix (subagent) and a short test run
- **2026-12-30 06:15 · Sascha** — bughunt: change: core/ticket/sections.go:174-180 (seen through AddItem, core/ticket/checklist.go AddItem) - edge, not a blocker. class: a box standing in two sections makes an append to one of them join the other; example: "## After done\n- [ ] upload\n  ## Definition of Done\n- [ ] tag\n" + add after-done "NEW" -> NEW is also a definition-of-done item, so the last lane is refused on it although it was filed as after-done (the same way an added criterion joins After done when the last DoD box sits in such a block). ran: scratch test calling AddItem and parsing the result
- **2026-12-30 06:15 · Sascha** — hunt report: 1 finding (change, not a blocker), note on VQQMT1; no pre-existing ones | read whole: core/ticket/checklist.go; read as diff: core/ticket/sections.go, core/ticket/sections_test.go, plus their readers in core/ticket/bodyview.go | ran core/ticket tests (pass); internal/cli tests not run
- **2026-12-30 06:15 · Sascha** — bughunt: done at 4cc572ea2 - fix check, 1 findings (1 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/VQQMT1.md core/ticket/body.go core/ticket/checklist.go core/ticket/sections.go core/ticket/sections_test.go internal/cli/noteslast_test.go internal/cli/resume.go internal/cli/tickets.go
- **2026-12-30 06:15 · Sascha** — waiting: closing bug hunt (subagent); fix check's one finding is an edge (append to a box standing in two sections), left as a note
- **2026-12-30 06:35 · Sascha** — bughunt: change: blocker: core/ticket/sections.go:128-150 - class: a one-sign or quoted bare "#Plan", newly a heading that opens the plan (below Options/After done, or as first line of a body with no title), makes the glued "##Definition of Done" / "##After done" below it be refused (line 135, in&held != 0), so boxes that were counted as criteria or after-done before are now plan steps; examples: "## Options\n- [x] a\n#Plan\n- [ ] p\n##After done\n- [ ] tag" -> after-done old [tag], new [] (logbook no longer waits); "## After done\n- [ ] tag\n#Plan\n- [ ] p\n##Definition of Done\n- [ ] crit" -> DoD old [crit], new []; "#Plan\n##Definition of Done\n- [ ] crit" (no title) -> DoD old [crit], new []; ran: scratch go test comparing checklistUnder of c8bbd5ff6 and 4cc572ea2 on these bodies. The move into done still holds the boxes (as plan), the logbook gate does not. Narrow input: hand-written glued headings.
- **2026-12-30 06:35 · Sascha** — bughunt: pre-existing: core/ticket/sections.go:131-135 - class: a bare glued "##After done" (or "##Definition of Done") below a plan or DoD section opens nothing, so its boxes stay in that section and the logbook does not wait for them; example: "## Plan\n- [ ] p\n##After done\n- [ ] tag" -> tag is a plan step, after-done empty; same result on c8bbd5ff6 (ran: same scratch test with "##Plan"); contradicts the new doc comment "a line that is nothing but a section name ... is meant as that section".
- **2026-12-30 06:35 · Sascha** — hunt report: 2 findings, notes on VQQMT1 (1 change, a blocker; 1 pre-existing) | read whole: sections.go, body.go, checklist.go, resume.go, the note, the trim/brief parts of tickets.go; read as diff only: the rest of tickets.go; not read: sections_test.go and noteslast_test.go beyond the diff stat | not checked: no CLI run and no test suite, the box differences were confirmed at package level; ran a differential fuzz of the section walk (about 100k bodies per run). Nothing of the ticket was read beyond jaira hunt output.
- **2026-12-30 06:35 · Sascha** — bughunt: done at 4cc572ea2 - closing hunt, 2 findings (1 change, 1 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/VQQMT1.md core/ticket/body.go core/ticket/checklist.go core/ticket/sections.go core/ticket/sections_test.go internal/cli/noteslast_test.go internal/cli/resume.go internal/cli/tickets.go
- **2026-12-30 06:36 · Sascha** — testing: decision (worker 2026-12-30): take the cause out - '#Plan' and '##Plan:' open no plan below a section (as on master), only outside every section; with that the new bare/colon logic goes. The pre-existing finding (glued ##After done below Plan/DoD) stays a note for the person.
