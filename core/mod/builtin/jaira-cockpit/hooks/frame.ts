// The engine wraps what an agent sends in frames of its own: <agent-message>
// around a SendMessage, a [Subagent hand-back] disclaimer above a subagent's
// final report (every report line indented two spaces), <task-notification>
// XML around a background task's end. /cockpit report shows the report, so
// the frame is taken off here and kept as one header line. Pure, like digest.ts.

// Each is a frame only where the engine puts it, at the front: an agent quotes
// one like any other text, and what stands around a quote must not get lost.
// For the same reason each runs to its last closing tag, and only the engine's
// own note may follow it - cut short, where a long report was (filter.ts).
const HANDBACK = /^\s*(?:<artifact-content-authored-by-others\/>\s*This agent read Artifact content[^\n]*\n\s*)?\[Subagent hand-back\][\s\S]*?The report follows:\s*\n/
const AGENT_MESSAGE = /^\s*(?:Another Claude session sent a message:\s*)?<agent-message\b[^>]*>([\s\S]*)<\/agent-message>([\s\S]*)$/
const ENGINE_NOTE = /^\s*(?:(?:That "other Claude session" is|This came from another Claude session)[\s\S]*(?:permission laundering\.?|\n\[… cut at \d+ characters\])\s*)?$/
const NOTIFICATION = /^\s*<task-notification>([\s\S]*)<\/task-notification>\s*$/
const RESULT = /<result>([\s\S]*)<\/result>/

// Another session's message: its text between the engine's tags, and under it
// the engine's own paragraph about what that session has read. The last of
// each is the engine's: one the message quotes stands before it, or has other
// words behind it.
const PEER_OPEN = /^\s*<cross-session-message\b[^\n]*?>[ \t]*\n/
const PEER_CLOSE = '</cross-session-message>'
const PEER_NOTE = '\n<artifact-content-authored-by-others/>'
const PEER_NOTE_SAYS = /^\s*The session that sent this message has handled Artifact content[^\n]*$/

// What another session wrote, as it stands in `text`; undefined where the text
// is no such message. A digest takes its place inside the frame, so the
// address to answer to and the engine's paragraph stay.
export function peerText(text: string): string | undefined {
  const open = PEER_OPEN.exec(text)
  const close = text.lastIndexOf(PEER_CLOSE)
  if (open === null || close < open[0].length || !ENGINE_NOTE.test(text.slice(close + PEER_CLOSE.length))) return undefined
  const inner = text.slice(open[0].length, close).trimEnd()
  const note = inner.lastIndexOf(PEER_NOTE)
  return (note >= 0 && PEER_NOTE_SAYS.test(inner.slice(note + PEER_NOTE.length)) ? inner.slice(0, note) : inner).trim()
}

// The name the sending session goes by: a worker's names its ticket.
export function peerName(text: string): string {
  return /\bfrom-name="([^"]*)"/.exec(PEER_OPEN.exec(text)?.[0] ?? '')?.[1] ?? ''
}

// The address it sent from: its session's messaging socket.
export function peerAddress(text: string): string {
  return /\bfrom="([^"]*)"/.exec(PEER_OPEN.exec(text)?.[0] ?? '')?.[1] ?? ''
}

function tag(xml: string, name: string): string | undefined {
  return new RegExp(`<${name}>\\s*([\\s\\S]*?)\\s*</${name}>`).exec(xml)?.[1]
}

function dedent(text: string): string {
  return text.replace(/^ {2}/gm, '')
}

// What the agent itself said, with no frame of the engine's around it.
export function body(text: string): string {
  const peer = peerText(text)
  if (peer !== undefined) return peer
  const handback = HANDBACK.exec(text)
  if (handback !== null) return dedent(text.slice(handback[0].length)).trim()
  const message = AGENT_MESSAGE.exec(text)
  if (message !== null && ENGINE_NOTE.test(message[2]!)) return body(message[1]!)
  const notification = NOTIFICATION.exec(text)?.[1]
  const result = RESULT.exec(notification ?? '')
  const head = result === null ? notification : notification!.slice(0, result.index)
  // One that ends before its result begins is a quote, and another follows it.
  if (head === undefined || head.includes('</task-notification>')) return text.trim()
  if (result !== null) return body(result[1]!)
  return tag(head, 'summary') ?? head.replace(/<[^>]+>/g, '').trim()
}

// Who sent it, in a few words: the origin, and the agent where the frame
// names one ("peer · general-purpose", "task-notification · Agent \"review\"").
export function source(text: string, origin: string, agent?: string): string {
  const named = agent ?? tag(NOTIFICATION.exec(text)?.[1] ?? '', 'summary')
  return named === undefined || named === '' ? origin : `${origin} · ${named}`
}
