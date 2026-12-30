// Self-contained, as a contract must be: these mirror hooks/board.ts.
export type Waiting = {
  id: string; board?: string; title: string; lane: string; verdict: string; question: string; acceptTo: string | null; assignee: string
}
export type Counts = { worker: number; review: number; person: number }

// What the cockpit's band and pane draw from, held by the host for the
// session so a hot reload keeps it.
export type BoardView = { waiting: Waiting[]; theirs: Waiting[]; counts: Counts }
export type CacheState = { tokens: number; lastAnswerAt: number | null; ttl: number }
// Where the person is for this project: this mirrors hooks/presence.ts. isUntold: an
// absence no session told about yet. hasMandate: the teamlead may accept for them while
// they are away; isActing: it does now, for they said so themselves.
// isKept: they said they are not back, so what they write does not end it. awayIn: every
// project they are away in, by name; isEverywhere: that is all of them.
// isUnread: somebody set it once and jaira did not answer.
export type Presence = { state: 'here' | 'phone' | 'away'; until?: number; isAll?: true; isKept?: true; awayIn?: string[]; isEverywhere?: true; isUntold?: true; hasMandate?: true; isActing?: true; isUnread?: true }
export type ThreadTally = { questions: number; stale: number }
// One open question of the session's threads: this mirrors hooks/threads.ts Ask.
export type Ask = { thread: number; ticket?: string; title: string; question: string; options: string[]; askedAt?: number; body?: string; written?: true; askedBy?: string; answeredAt?: number; settled?: 'answered' | 'dismissed' | 'moved' | 'replaced'; answer?: string }
// What the Overview pane draws: these mirror hooks/overview.ts.
export type OverviewRow = { id: string; lane: string; board?: string; title: string; who: string; reason: string }
export type OverviewEvent = OverviewRow & { kind: 'created' | 'parked'; at: string }
export type Overview = {
  working: OverviewRow[]; queue: OverviewRow[]; parked: OverviewRow[]; history: { day: string; events: OverviewEvent[] }[]; lanes: string[]
  missing: MissingBoard[]
  theirs: Waiting[]
}
// A board that could not be read, '' for any besides the default one: this
// mirrors hooks/board.ts Missing.
export type MissingBoard = { name: string; why: string }

// The open pull requests the Overview pane lists, or why they could not be
// read: this mirrors hooks/overview.ts Prs.
export type OverviewPrs = {
  rows: { group: 'person' | 'running' | 'broken'; number: number; url: string; tickets: string[]; title: string; draft: boolean; reason: string }[]
  failed?: string
}

// What the Workers tab draws: these mirror hooks/overview.ts.
export type Worker = { id: string; role: string; state: 'working' | 'idle' | 'question' | 'blocked'; lane: string; board?: string; title: string; open: number }

declare module 'claude-code' {
  interface PluginState {
    'jaira-cockpit': {
      // null: this project has no board, or no jaira on PATH.
      board: BoardView | null
      cache: CacheState
      threads: ThreadTally
      // The open questions the 'Waiting for you' pane lists, asked last first.
      asks: Ask[]
      // The questions settled in the last 24 hours, settled last first (CSQXKR).
      asked: Ask[]
      // The pane's Translate: the person's language, read when the pane
      // opened (none: no button); whether the translation is shown, a call is
      // out, and each text's translation.
      asksShown: { language?: string; on: boolean; busy: boolean; texts: Record<string, string> }
      // The ticket the Acceptance pane shows.
      giving: string | null
      // The review notes that pane lists, each with what the person chose
      // for it (fix now, follow-up, accept).
      choosing: { id: string; items: { text: string; cls: 'blocker' | 'edge' | 'limit' | 'elsewhere'; choice: 'now' | 'later' | 'accept'; earlier?: 'now' | 'later' | 'accept'; follow?: string; isNew?: true }[] } | null
      // The definition-of-done items only a person ticks ('seen by a
      // person: ...'), open on the ticket the Acceptance pane shows, each
      // with whether the person ticked it there (board.ts SeenItem).
      seen: { id: string; items: { n: number; text: string; checked: boolean }[] } | null
      // What each subagent of this session left running in the background, by
      // the agent's id: this mirrors hooks/progress.ts Run.
      runs: Record<string, { id: string; what: string; at: number; path?: string; until?: number }[]>
      // The tickets talked about: the handles in the person's last message and
      // in Claude's last answer, and those of them that are on a board, as the
      // band shows them (this mirrors hooks/talk.ts Talked).
      talk: { prompt: string[]; answer: string[]; rows: { id: string; board?: string; title: string; goal: string; lane: string; step?: { to: string; missing?: string } }[] }
      // Whether the band shows all of them, not the first three.
      talkOpen: boolean
      // How many reports nobody has read, on the Reports tab's button.
      unreadReports: number
      // Whether the Overview's board is being read right now.
      overviewReading: boolean
      // What the Reports tab shows: a ticket, '*' for every ticket's
      // reports, null for the list of tickets.
      paneTicket: string | null
      // The tab's reports as it was opened on this view: the first it holds,
      // how many of all tickets' it asks for (filter.ts ViewAt), and which nobody had read before (filter.ts
      // reportId). drawn moves when the store has something else to show.
      reportsView: { from: number; shown: number; fresh: string[]; drawn: number }
      // Its Translate: the person's language, read when it opened (none: no
      // button); whether the translation is shown, a call is out, and how many
      // reports the last press could not translate.
      reportsShown: { language?: string; on: boolean; busy: boolean; failed: number }
      // Moves once a minute, so the cache countdown redraws.
      minute: number
      // A newer jaira release the band offers Update and Dismiss for, with
      // the version installed; null when there is none or it was dismissed.
      release: { installed: string; latest: string } | null
      // What the update pane shows before anything is written: the versions
      // and what 'jaira update --roles --lanes --dry-run' said.
      upgrade: { from: string; to: string; preview: string } | null
      // Tickets with messages held back and not read yet: this mirrors
      // hooks/filter.ts heldOf.
      held: { id: string; n: number; byModel?: number }[]
      // The last thing a button did, shown under the band until the next.
      notice: string | null
      // The ticket a notice speaks of while its Execute is at work, with the
      // lane it was pressed in: once either is over, so is the notice.
      noticeOf: { text: string; id: string; lane: string } | null
      // What the message pane shows: an error, or an explanation, whole.
      message: { title: string; text: string } | null
      // The explanation the explanation pane shows, with its ticket, and
      // the ticket the own-answer pane asks about.
      explaining: { id: string; text: string; decided?: string; question?: true } | null
      answering: { id: string; question?: true } | null
      // The Acceptance pane's head and history, read when it was opened:
      // these mirror hooks/board.ts Story, with what git and the forge add.
      story: {
        id: string
        story?: { title: string; goal: string; what: string; why: string; round: number; back?: { count: number; from: string }; dod: { done: number; superseded: number; total: number }; verdict: string; created?: number }
        commits?: { commits: number; files: number }
        // The language the person set in settings.json when the pane opened;
        // without one the pane has no Translate.
        language?: string
        release: string[]
        pr: boolean
        // What became of the last give-back (board.ts Returned), and whether
        // the limits accepted before are unfolded.
        turn?: { round: number; lastBack: string }
        returned?: { points: { text: string; state: 'fixed' | 'stays' | 'unclear'; why: string }[]; tellsNew: boolean; isStale: boolean; unmatched?: string }
        showsLimits?: boolean
      } | null
      // What the person typed into the Acceptance pane's field so far.
      typed: string
      // Why the last Execute changed nothing - a gate that refused done - by
      // ticket, shown in the pane until the next press.
      refusal: { id: string; text: string } | null
      // Explain on one note, by ticket and note text: the sentence, or ''
      // while the model is asked.
      reasons: Record<string, Record<string, string>>
      // The head and review notes of each ticket in the person's language,
      // original text to the text shown, while Translate is on for it; a text
      // without an entry is shown as written.
      rephrased: Record<string, Record<string, string>>
      // The ticket whose Translate waits for the model, or null.
      translating: string | null
      // The newest bug hunt of each ticket the band shows, as jaira's brief
      // says it stands: ok, fail, unknown or skipped.
      hunts: Record<string, 'ok' | 'fail' | 'unknown' | 'skipped'>
      // The explanation an Explain chat wrote onto each ticket the band shows,
      // and the decision that answered it, when one did.
      explained: Record<string, { text: string; decided?: string }>
      // The decisions Discuss chats wrote back, by ticket, until read.
      decided: Record<string, string>
      // What the person used: the five-hour and seven-day windows, or cost.
      used: string
      // Whether the band shows every waiting ticket, not the first three.
      expanded: boolean
      // Whether the Overview shows the teammates' waiting tickets one by one.
      theirsOpen: boolean
      // The tickets whose Accept, Give back or Explain was pressed and has
      // not yet done its part, each with when, so a late end frees only its own.
      busy: Record<string, number>
      // The board the Overview pane shows, read when its button was pressed;
      // null when no board could be read.
      overview: Overview | null
      // The open pull requests, null until first read.
      overviewPrs: OverviewPrs | null
      // The Overview pane's tab, its folded sections and the people its Log
      // is filtered to — chosen and left out, per row — kept for the session
      // across closing and opening it. New keys, not overviewPeople/Lanes:
      // those held string[] in older builds and may survive a hot reload.
      overviewTab: 'queue' | 'log' | 'workers' | 'reports'
      overviewFolded: Record<string, boolean>
      overviewPeopleFilter: { only: string[]; not: string[] }
      overviewLanesFilter: { only: string[]; not: string[] }
      overviewKindsFilter: { only: string[]; not: string[] }
      // The Workers tab: its agents, read while it is open; each ticket's
      // colour and hat, kept while it stays on the board; when each agent
      // (<id>/<kind>) was first seen; the first line of each ticket's last
      // report; the frame the stone last lost a chunk (-1: never); and the
      // frame the animation is at.
      workers: Worker[] | null
      // The boards that read left out.
      workersMissing: MissingBoard[]
      // Why Herdr's tabs are missing from that read; null where they are not.
      workersUnlisted: string | null
      workersColors: Record<string, string>
      workersHats: Record<string, string>
      workersSince: Record<string, number>
      workersReports: Record<string, string>
      workersFell: number
      workersFrame: number
    }
  }
}
