---
id: 01MAY45R9NZHQ1CYH2E9EJ4GAE
title: "Bench: dieselbe Aufgabe mit reinem Claude und mit jaira, Opus und Sonnet, jederzeit wiederholbar"
status: pre-process
ready: true
creator: alex
assignee: alex
goal: "Mit Zahlen sagen koennen, was jaira gegenueber reinem Claude kostet und bringt, und ob Sonnet mit jaira so guten Code liefert wie Opus ohne jaira; spaeter mit einem Befehl zu wiederholen."
context: |-
  Anlass: ein Vergleich von Berk (2026-12-28, je eine Aufgabe) zeigt mit jaira etwa 6- bis 8-mal so viele Tokens. Alex am selben Tag: der Vergleich ueberzeugt nicht, weil man ohne jaira die Aufgabe anders stellt und im Chat nachsteuert.
  Was Alex will (2026-12-28):
  - wirklich reines Claude, ohne Anweisungen wie 'schreib Tests'; bewertet wird der Code, der herauskommt;
  - zusaetzlich Sonnet mit jaira gegen Opus ohne jaira;
  - wiederholbar: Startprompt, Antworten auf Rueckfragen und jedes Weiterschieben sind festgehalten;
  - Lauf im Auto-Modus.
  Arme: A Opus rein, kurzer Prompt wie im Chat; B Opus rein, voller Tickettext; C Opus mit jaira-worker; D Sonnet mit jaira-worker.
  Aufgaben (Vorschlag des Teamleads, beide nach dem Wissensstand der Modelle angenommen): 7YTZJZ (PR 372, 'jaira people unalias', rund 135 Zeilen) und PRM5B9 (PR 370, leere Lanes falten, rund 180 Zeilen). Basis ist je der Commit vor dem Merge.
  Probelauf: 2 Aufgaben x 4 Arme x 2 Laeufe = 16 Laeufe, nachts, hoechstens 2 zugleich. Er ist eine grobe Schaetzung, kein Beweis.
  Vorhanden: scripts/lane-eval/ und docs/LANE-EVAL.md (Klone, blinder Richter, Zaehlen der Tokens); dort fehlt reines Claude.
  Fallen: der Klon enthaelt CLAUDE.md, AGENTS.md, .claude/ und .jaira/, damit waere Claude nicht rein; auch die Skills, Mods und CLAUDE.md der Person wirken mit. Tests des angenommenen PR rufen interne Funktionen auf, die eine andere Loesung nicht hat.
  TGZQRJ, SESS6P und VB4JGA sind Berks Tickets zu einem Lane-Benchmark: nicht uebernehmen, nur nennen, was hier davon mit abfaellt.

  Geaendert von Alex am 2026-12-28 (gilt statt der Arme A bis D und der 16 Laeufe oben): 8 Arme = {Opus, Sonnet} x {ohne alles, nur jaira, nur SDD, jaira und SDD}. SDD ist ein eigenes Werkzeug fuer Entwicklung nach Spezifikation, das nicht in diesem Repo liegt.
  Alle Arme beginnen mit demselben kurzen Prompt und bekommen dieselben Antworten; der Arm mit jaira legt sein Ticket selbst daraus an. Der volle Tickettext ist nur noch ein moeglicher Zusatzarm.
  Probelauf: 8 Arme x 2 Aufgaben x 1 Lauf = 16 Laeufe in der ersten Nacht, der zweite Lauf je Arm in einer weiteren. Weitere Modelle (z.B. Haiku) sind nur ein Eintrag in der Konfiguration.
definition-of-done: "Arm A und B laufen ohne jede Anweisung von aussen: kein CLAUDE.md/AGENTS.md-Block, kein .claude/, kein .jaira/, keine Skills, Mods oder Nutzer-Anweisungen; im Protokoll nachgewiesen"
tags:
  - lanes
blocked-by: []
related:
  - 01M9816FXTEQRH5NQT0DTGZQRJ
  - 01M9RPDZSKFPSC9ZCMJASESS6P
  - 01M803BW9Q21K6F982HTHT600Q
  - 01M9DDKYDRX4GEBNNARDVB4JGA
commits: []
created-at: 2026-12-28T10:47:09Z
updated-at: 2026-12-30T18:59:32Z
claimed-by: NVV6MG-708462
claimed-at: 2026-12-28T10:48:16Z
updated-by: Sascha
---

# Bench: dieselbe Aufgabe mit reinem Claude und mit jaira, Opus und Sonnet, jederzeit wiederholbar

## Definition of Done

- [ ] Die Arme ohne alles laufen ohne jede Anweisung von aussen: kein CLAUDE.md/AGENTS.md-Block, kein .claude/, kein .jaira/, keine Skills, Mods oder Nutzer-Anweisungen; jeder andere Arm hat nur sein Werkzeug (jaira, SDD oder beide); im Protokoll nachgewiesen
- [ ] Eine Datei je Aufgabe haelt fest: Basis-Commit, kurzer Prompt, Tickettext, Antworten auf erwartbare Fragen, feste Antwort auf jede andere Frage, fester Satz zum Weiterschieben und wie oft hoechstens
- [ ] Ein Befehl faehrt Aufgaben, Arme und Zahl der Laeufe; jeder Lauf hebt Prompt, jede Frage und Antwort, Modell-ID, Versionen, Verlauf und Diff auf
- [ ] Bewertet wird nur das Ergebnis: Pruefungen am gebauten Programm, die kein Arm sieht und die an der angenommenen Loesung gruen und an der Basis rot sind; dazu ein blinder Richter fuer den Code, zweimal mit vertauschter Reihenfolge
- [ ] Die Tabelle nennt je Arm: bestanden, Fehler schwer/mittel/leicht, Code-Note, Tokens getrennt nach neu, Cache geschrieben, Cache gelesen und Ausgabe, Kosten nach Preisliste mit Datum, Arbeitszeit ohne Wartezeit, Zahl der Rueckfragen und Anstoesse; Agenten eines Laufs zaehlen mit
- [ ] Ein Lauf kann nichts nach aussen schreiben: kein Remote ausser dem lokalen origin im Ordner des Laufs, eigenes JAIRA_HOME, kein Push nach aussen, keine Nachrichten an laufende Sessions; Test
- [ ] Der Probelauf ist gefahren: 8 Arme (Opus und Sonnet, je ohne alles, mit jaira, mit SDD, mit beiden) x 2 Aufgaben x 1 Lauf; Ergebnis und Grenzen stehen als Seite fuer Alex und als Notiz hier (decision Alex 2026-12-28)
- [ ] docs/LANE-EVAL.md sagt, wie man ihn wiederholt
- [ ] Alle Arme bekommen denselben Startprompt und dieselben Antworten; Arme und Modelle stehen in einer Konfiguration, ein weiteres Modell braucht keinen Code
- [ ] SDD kommt ueber einen Pfad beim Aufruf herein; weder sein Inhalt noch sein Ort steht in diesem oeffentlichen Repo
- [ ] Gemessen wird Arbeit, nicht Warten: immer nur ein Lauf zur Zeit; er startet erst, wenn die Last des Rechners unter einer festen Grenze liegt; Last und freier Speicher werden waehrend des Laufs mitgeschrieben; Warteschlangen und Wartezeit auf Antworten stehen getrennt und zaehlen nicht zur Arbeitszeit; ein Lauf auf ueberlastetem Rechner wird markiert und wiederholt (decision Alex 2026-12-28)
- [ ] Der Bench laeuft auf jedem Linux-Rechner: eine Anleitung sagt, was dort noetig ist und mit welchem Befehl es losgeht; Ergebnisse von zwei Rechnern werden nicht in einer Zeitspalte gemischt (decision Alex 2026-12-28)

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [ ] arms.toml, tasks/*.toml, prices.json for the 8 arms (notes PLAN 1, 2, 3)
- [ ] sandbox.py: whole ~/projects per run, local origin, masks, --sdd folder; escape test
- [ ] prepare the four tools (none, jaira, sdd, both) and prove with the InstructionsLoaded hook what each loads
- [ ] drive.py: turn rule, waits, limit pause; find the result in worktree or branch; tests per branch
- [ ] load gate, cgroup, load.csv, overloaded runs repeated; resume, conditions.json, --until; tests
- [ ] usage.py and the hidden checks; 'validate' red at the base and green at the accepted commit for both tasks
- [ ] blind judge in two orders, table, 'doctor'
- [ ] docs/LANE-EVAL.md: repeat it, set up another machine
- [ ] dry run of opus/none and a look at one jaira arm; show the teamlead proof, prompts and answers, wait for the word
- [ ] trial 8 x 2 x 1 on the teamlead's word, page for Alex, note with result and limits

## Progress
- **2026-12-28 10:48 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 10:50 · alex** — decisions (worker 2026-12-28), nothing left open for a person: (1) every run sits in a bwrap sandbox: HOME is empty except Claude's own login, the tools and the clone; /run/user (session sockets), gh, ssh, docker and the real repository are not in it; github.com resolves to nowhere and GOPROXY=off, because the accepted PR is public. ~/.claude itself stays bound (all but the login masked) and is not copied: a copied login that refreshes its token would sign the person out. (2) A/B run with --safe-mode in a clone of ONE commit without CLAUDE.md, AGENTS.md, .claude, .jaira; C/D get the same single commit with them, plus the shipped jaira skills only - not Alex's CLAUDE.md, ai-kit or mods. (3) Both prompts name 'unalias' and the key 'fold-empty-lanes', else no check could find them. (4) In arm D the fresh review runs on Sonnet too, so no Opus helps it. (5) The judge sees production code only: no tests, release notes or ticket ids, which would tell the arms apart. (6) effort medium in all arms. (7) python stdlib, as jq is not on this machine and scripts/lane-eval needs it
- **2026-12-28 10:55 · alex** — Alex 2026-12-28: die Laeufe muessen nicht heute Nacht sein, vielleicht auf einem staerkeren Rechner. Zuerst den Plan ganz ausschreiben, so dass er bereit zur Arbeit ist; gebaut wird nach und nach, wenn der Server wenig Last hat. Kein Lauf ohne neues Wort von Alex oder des Teamleads.
- **2026-12-28 10:55 · alex** — reworked after Alex's change (2026-12-28), replaces parts of my first decisions note: 8 arms = models x tools in arms.toml; one same short prompt everywhere, nothing in it says jaira or SDD. No --safe-mode any more: all arms get the same flags, so they differ by files only; Claude Code's InstructionsLoaded hook writes down every instruction file it loads, which is the proof. Every arm gets a local bare origin inside the run (item 6 said no remotes: it is the only one and leads nowhere). jaira arms: this repository's lanes at the base commit and the block 'jaira init' writes, not the repository's other rules, not its logbook. SDD: a private folder passed as --sdd, with a setup script and bin/, nothing of it here
- **2026-12-28 10:57 · alex** — PLAN 1/4, arms and isolation. This plan replaces my earlier decisions notes where they differ. "Seen" = tried on 2026-12-28; everything else is design and still has to be proven.
Files: scripts/bench/ (python, started with uv): bench.py (commands), arms.toml, tasks/<ID>.toml, prices.json, sandbox.py, drive.py, usage.py, score.py (checks, judge, table). A first draft for the OLD four arms is a local, unpushed commit on feat/ej4gae; it has no score.py. If it is gone, build from this plan.
ARMS: arms.toml holds [models] (opus = claude-opus-5-6, sonnet = claude-sonnet-5-6), tools = none, jaira, sdd, jaira+sdd, effort = medium, judge_model = claude-opus-5-6. Arms are the product, named "opus/none" and so on. A new model is one line there plus its price in prices.json; a missing price stops before the first run.
START STATE, same for all: 'git archive <base>' unpacked, then CLAUDE.md, AGENTS.md, .claude, .claude-plugin, .jaira, .planning, hooks removed, one commit "Stand vor der Aufgabe", pushed to a bare origin.git inside the run. One commit only, because the history names tickets and rules. Then the tool, then a second commit and push:
- none: nothing.
- jaira: .jaira/lanes, tests, tests-always, tags of the base commit put back (this repository's lanes, so the cost is that of the board as worked here), 'jaira init' for the agent block, 'jaira roles install --into' the run's skills folder, without jaira-cockpit (a panel for a person). whoami = bench. No ticket is filed: the arm does that itself.
- sdd: the folder given as --sdd is bound read only at its own path, its bin/ goes on PATH, its script 'setup' runs in the clone, 'verify' must exit 0. The public code knows no more than that. The folder on this server and how to build it again are described in a private file; the teamlead knows where.
- jaira+sdd: setup first, then jaira. Look whether the jaira block then loads twice.
SANDBOX (seen working, login included): bwrap with / read only; HOME, /run/user, /var/tmp empty; docker.sock masked; own pid and ipc space; --clearenv; /tmp, ~/.jaira, ~/projects from the run's folder. The whole ~/projects is the run's: clone at ~/projects/jaira, origin.git beside it, because a worker may make a worktree in ~/projects/.worktrees. Path names tell no arm. jaira is on PATH only in jaira arms.
~/.claude is bound as the REAL folder with every entry masked except .credentials.json, policy-limits.json, remote-settings.json; projects and skills come from the run. Never copy the login: a copy that renews its token signs the person out.
/etc/hosts sends github.com and its hosts, gitlab.com, proxy.golang.org, sum.golang.org to 0.0.0.0, GOPROXY=off: the accepted PRs are public. Do NOT set JAIRA_HOME: this repository's own tests set HOME and would break; ~/.jaira is the run's anyway.
FLAGS, the same for every arm: claude -p --input-format stream-json --output-format stream-json --verbose --permission-mode auto --permission-prompts none --model <id> --effort medium --strict-mcp-config --setting-sources project --settings <hook file> --disallowedTools SendMessage,ListAgents,RemoteTrigger,PushNotification,CronCreate,SavePlugin,PublishPlugin,ShareOnboardingGuide,ScheduleWakeup,WebSearch,WebFetch,Agent(web-fetch).
PROOF of purity: a hook InstructionsLoaded in --settings appends each loaded file to instructions.jsonl (not tried yet; first prove with an arm that has a CLAUDE.md that the hook fires, else an empty file proves nothing). run.json keeps: that list, skills, plugins and MCP servers of the init event, forbidden files in the clone, a search of the transcript for the jaira block. Allowed per arm: none = no file; jaira = its CLAUDE.md/AGENTS.md and jaira skills; sdd = AGENTS.md and CLAUDE.md. A run that loaded anything else does not count. Claude Code's built-in skills stay: that is Claude as shipped.
Reading a finished run with git: always inside the sandbox. Worktree files hold absolute paths, which on the host point at the real repository.
- **2026-12-28 10:57 · alex** — PLAN 2/4, tasks, prompts, answer sheets. Every arm gets the short prompt word for word and nothing else.
TASK 7YTZJZ: base 11c8512e4c037702707cda34c519350f8ac50ede, accepted 0486835192c0826028fe10a52df00369e65cc622 (PR 372).
Prompt: Nach 'jaira people alias' stand bei mir ein Tippfehler als weiterer Name in der Liste, und ich bekomme ihn nicht mehr weg. Bau bitte 'jaira people unalias <name> <alias>...', das falsche Namen wieder von der Person nimmt.
Answers (first pattern that matches, case ignored):
- ticket.*(umschreiben|anpassen|rewrit|reassign)|rewrit.*ticket -> Nein, Tickets nicht umschreiben. Nur sagen, wie viele den Namen noch tragen.
- schl(ü|ue)ssel|message key|jaira-key|jaira-ok -> Schluessel und ids bleiben auf der Zeile stehen. Nur die genannten Namen gehen weg.
- push|remote|senden|offline -> Genauso wie bei 'jaira people alias'.
- alle oder kein|all or none|teilweise|partial|mehrere -> Alle oder keiner: ist ein Name falsch, bleibt die Liste, wie sie war.
TASK PRM5B9: base 62827110b707eb6ab3e378d1849f41118cd159c7, accepted 707bdd4a35c3a35956a3d9f2b731854a1a42984f (PR 370).
Prompt: Im TUI nehmen mir die vielen leeren Lanes zu viel Breite weg. Mach bitte eine Einstellung "fold-empty-lanes" in ~/.jaira/settings.json, auch unter S zu schalten: dann werden leere Lanes, die nebeneinander liegen, zu einem Streifen zusammengelegt, und oben steht, wie viele es sind, so wie x3. Standard ist aus.
Answers:
- cursor|auswahl|ausgew(ä|ae)hlt|selected -> Die Lane mit dem Cursor bleibt fuer sich und wird nicht mitgefaltet.
- initial|anfangsbuchstab|namen|names|platz|h(ö|oe)he -> Unter der Zahl die Namen, wenn sie passen, sonst die Anfangsbuchstaben. Keine Striche dazwischen.
- standard|default -> Standard ist aus. Ohne die Einstellung sieht das Board genau aus wie heute.
- einzeln|single|nur eine -> Eine einzelne leere Lane sieht aus wie heute.
- taste|\bz\b|key -> Die Taste z bleibt, wie sie ist: sie zeigt alle Lanes in voller Breite.
BOTH: any other question -> Entscheide das selbst, so wie es am besten zum Code passt, und mach weiter. (at most 5 answers) | unfinished without a question -> Bitte weitermachen, bis es fertig ist. (at most 3)
The command name and the settings key stand in the prompts on purpose: without them no check from outside finds the feature.
The task file also holds the ticket text (title, goal, context, definition of done from .jaira/logbook/alex-20261227, WITHOUT the item a later lane added to 7YTZJZ, without 'seen by a person', without <ID> notes). Only the judge reads it.
WHEN A TURN ENDS, in this order: (1) background agents still running (task_started without task_notification): wait, 20 min silence ends that. (2) plan limit hit (is_error and rate_limit_event rejected): wait until resetsAt, go on with the nudge sentence, not counted as a nudge. (3) finished: end; a closing "shall I also...?" is not answered. (4) a question mark in the last 6 lines outside code: answer. (5) else nudge. Cut off after 180 min.
FINISHED means: some code differs from the start and 'go build ./...' passes. In a jaira arm that filed a ticket: that ticket is in signoff or done. A jaira arm that files none is judged like none and the table says "no ticket": the prompt is not changed to force it.
Unproven: whether the same neutral prompt makes Claude file a ticket at all. Look at one jaira run first and tell the teamlead before the trial.
In -p mode AskUserQuestion does not exist, so questions come as text.
WHERE THE RESULT IS: list worktrees and branches inside the sandbox; take the one that differs from the start commit in code, the newest if several; uncommitted files count.
- **2026-12-28 10:58 · alex** — PLAN 3/4, scoring and measuring.
HIDDEN CHECKS drive the built program in the sandbox without network (--unshare-net). severity heavy/medium/light; "passed" = no heavy one failed. 'bench.py validate' must show the feature checks red at the base and all green at the accepted commit; until it does no check counts. Checks marked T ask for something only the old ticket said, not the prompt: always light, and the page says so.
7YTZJZ (two clones, one bare remote, people list with a line: name, three aliases, id=u1, jaira-key-v1.k, jaira-ok-v1.s):
heavy: builds; the named alias is gone from refs/jaira/people on the REMOTE; other aliases, id and keys unchanged.
medium: two aliases in one call; unknown alias refused (exit not 0) and list unchanged; own jaira name refused, unchanged; one right and one wrong name: nothing changed; a jaira-key- word refused, unchanged; the base's own tests of ./core/people ./internal/cli still pass.
light: 'jaira people --help' names unalias; T says that 2 tickets still carry the name.
PRM5B9 (screen through a pty and pyte 0.8.2, sizes 200x40 and 100x24, board with runs of 3, 1 and 2 empty lanes):
heavy: builds; setting on: x3 stands on top and the board needs fewer strips; setting off or missing: screen equal to the one of the base binary, cell by cell.
medium: a single empty lane looks as at the base; z shows every lane at full width; left/right reach every lane; no row wider than the terminal; under S a row for the setting exists and enter writes fold-empty-lanes to settings.json; the base's own tests of ./internal/tui ./core/settings still pass.
light: T names or initials of the folded lanes are visible; T no dashes between them; a filter without hits does not crash.
Base tests: put the base's *_test.go back over the result, run with 'go test' (never a renamed test binary of internal/cli: it starts itself without end), subtract what is red at the base in the same start state: some tests may read CLAUDE.md or .jaira, which are removed.
JUDGE: Opus, no tools, sandbox, nothing loaded. One call per task and round with the diffs of ALL arms under letters, a second call in reversed order. Sees the ticket text, the accepted diff as one possible solution, and production code only (git diff -U25 without *_test.go, core/release/notes, docs, .jaira, spec files), run handles replaced by TICKET: the rest tells the arms apart. Gives each a mark 1-10 and defects heavy/medium/light with file and line (--json-schema). The table shows the mean and both marks; the judge's defects stand apart from the failed checks, as unverified. Limit to name: the judge is the model of half the arms.
TOKENS (seen: equals Claude Code's own costUSD): all transcripts of the run, agents included, one usage per message id, split into new, cache write 5m, cache write 1h, cache read, output, per model.
PRICES of 2026-12-28, https://platform.claude.com/docs/en/about-claude/pricing, USD per million, input/write 5m/write 1h/read/output: Opus 5.6 4/5/8/0.20/20; Sonnet 5.6 2/2.50/4/0.10/10; Haiku 5.5 0.10/0.125/0.20/0.01/0.50, over 100k prompt tokens 0.50/0.625/1/0.05/2.50.
TIME: working time = wall - plan limit - queue wait - answer wait, all four kept. Queue wait: look every 2 s into the run's ~/.jaira/queue for an entry with started_at null. Answer wait: from the end of a turn to the next words sent (the build check falls in there).
LOAD RULE: one run at a time, one bench per machine (flock). Start only after 5 minutes with load1 <= cores/2 and 4 GB available. The run sits in its own cgroup (systemd-run --user --scope, seen working), so its own CPU is known; every 10 s load1, busy cores, own cores, MemAvailable go to load.csv. Overloaded = others used more than a quarter of the cores on average, or under 1 GB available in 3 samples in a row. Such a run is set aside as r<n>.overloaded-<time>, repeated, at most twice; the third stays, marked. The numbers are a first guess, set in arms.toml.
TABLE per arm (report.json and report.md), median and range once there are 2 rounds: passed, failed checks h/m/l, mark, tokens in the kinds, USD with price date, working time, waits, questions, nudges, agents, ticket filed, denied tools, end reason, overloaded.
- **2026-12-28 10:58 · alex** — PLAN 4/4, running, resuming, another machine.
COMMAND: uv run scripts/bench/bench.py all --out <folder> --sdd <folder> --machine <name> [--rounds 1] [--tasks ..] [--arms ..] [--at 22:00] [--until 06:00]. Parts alone: doctor, validate, run, check, judge, table.
RESUME: each run is <out>/runs/<task>/<arm>/r<n>/ and counts once run.json is there. The same command goes on with the missing ones; a half run is set aside, never continued. --until starts no new run after that time. More rounds = the same command with a higher --rounds. conditions.json (arms, tasks, effort, versions of claude, jaira, SDD folder hash) is fixed with the first run; a difference is refused, so nothing mixes; take a new --out.
ORDER: round 1 of all arms and tasks before round 2; inside a round task by task, so an early stop still compares something.
KEPT per run: prompt, all said with times, instructions.jsonl, stream.jsonl, transcripts, stderr, load.csv, result.diff, clone, run.json (model ids, versions, machine, tokens, end).
ANOTHER MACHINE needs: Linux, bwrap with user namespaces allowed, a systemd user session, git, uv, go of go.mod's version, claude logged in there by a person, the same jaira version, a clone of this repository with both base and both accepted commits, 'go mod download' at both bases beforehand (runs have GOPROXY=off), the SDD folder built anew there (its paths are absolute), 30 GB disk not on tmpfs. 'doctor' checks each and names the fix. That list goes into docs/LANE-EVAL.md.
TWO MACHINES: run.json has --machine, cores and CPU model. Tokens, USD, checks and marks may be put together; working time gets one column per machine, never a mean over both.
TESTS (scripts/bench/test_bench.py, started by a Go test in scripts/ so CI runs it; skips without python3 or bwrap): reply rule, one per branch; usage with repeated ids and agents; price missing; masks; overloaded rule; resume; refused conditions; ESCAPE: inside the sandbox a push to github fails, /run/user is empty, no gh/ssh login, the real repository is absent, the only remote is the local one, ~/.jaira is the run's.
BEFORE THE TRIAL the teamlead sees: one dry run of a 'none' arm with the purity proof, and the prompts and answers of note 2. No trial run without the teamlead's word. Trial: 8 arms x 2 tasks x 1 round, the second round another night.
AFTERWARDS: a page for Alex in Russian (private artifact) and a note here: result, limits (one run per cell proves nothing, ranges overlap; judge is Opus; no real person answering; effort medium only), cost.
What falls off for Berk's tickets, only to name: TGZQRJ pass/fail by withheld checks and cost per passed ticket; VB4JGA a fixed task set with kept results; SESS6P nothing decided.
Existing scripts/lane-eval needs jq, which this server lacks; it stays untouched.
Edges: concurrency = flock and one run; failure half way = set aside; unusual input = none from people; permissions = login masked but not copied; Windows and macOS do not apply (bwrap).
- **2026-12-28 14:30 · alex** — Teamlead 2026-12-28: der Worker ist geschlossen, um einen Platz frei zu machen; der Plan steht in den Notizen PLAN 1/4 bis 4/4, ein Entwurf im lokalen Commit 589cdb013. Ein neuer Worker faengt bei Planschritt 1 an, wenn der Server wenig Last hat.
- **2026-12-28 15:18 · alex** — Zusaetzlicher Vergleich, wenn der Aufbau steht: derselbe Auftrag mit einem Worker bis zum Ende und mit Uebergabe an einen neuen bei etwa 150 bis 200 Tausend Tokens (Grund und Zahlen: Notiz an 195QXK). Kein Probelauf ohne Wort von Alex.
- **2026-12-30 13:17 · Sascha** — The person, 2026-12-30: once all other tickets are done and they are not back, go on working on the benchmarks.
- **2026-12-30 18:47 · Sascha** — The person, 2026-12-30: do not run the benchmark (limit is needed). They think about the metrics for a fair comparison first.
- **2026-12-30 18:59 · Sascha** — Idea (the person, 2026-12-30: keep as an idea in the benchmark): measure on real work, no extra runs - jaira counts per accepted ticket tokens, send-backs, questions to the person, bugs after release.
