import { describe, expect, test } from 'claude-code/testing'
import type { LightReason } from '../hooks/board.ts'
import { executeLabelOf, langOf, WORDS, type Words } from '../hooks/words.ts'

const LANGS = ['en', 'de', 'ru'] as const
const LANE = 'in-progress'
const REASONS: LightReason[] = [
  { kind: 'refused' }, { kind: 'blockers', n: 2 }, { kind: 'staleHunt' }, { kind: 'noHunt' }, { kind: 'dodOpen', n: 2 }, { kind: 'dodIncomplete' },
  { kind: 'notReviewed' }, { kind: 'freeVerdict' }, { kind: 'reservation' }, { kind: 'oldReview', round: 2 }, { kind: 'notesUnknown' },
  { kind: 'notes', n: 2 }, { kind: 'byAPerson', n: 2 }, { kind: 'question' }, { kind: 'huntUnknown' },
]
const STEPS = ['giveBack', 'answer', 'accept', 'needWhy', 'noNext', 'needAnswer', 'needSeen'] as const

// Every text of one language, each function called with the same arguments in
// all three, under the key it has.
function said(w: Words): Record<string, string> {
  const args: Record<string, unknown[]> = {
    more: [3], openQuestions: [2, 1], accept: [LANE], giveBack: [LANE], acceptanceOf: ['AB12CD'], round: [2], lightMore: [2],
    notChecked: ['bugfix', []], reviewedIn: [2], pass: [2], backFrom: [2, LANE], age: [3 * 86_400_000], dodCount: [1, 3, 1],
    huntOnHead: ['ok'], review: [''], commitsFiles: [2, 3], seenLimits: [2, false], stillRunning: ['AB12CD', 20], nothingToFix: ['AB12CD'],
    noNext: ['AB12CD', LANE], needAnswer: ['AB12CD', LANE], needAnswerUntyped: ['AB12CD', LANE], needWhy: ['AB12CD'],
    needWhyUntyped: ['AB12CD'], seenMissing: ['AB12CD', ['x']],
  }
  const out: Record<string, string> = {}
  for (const [key, v] of Object.entries(w)) {
    if (typeof v === 'string') out[key] = v
    else if (key === 'light') for (const [c, x] of Object.entries(v)) out[`light.${c}`] = x as string
    else if (key === 'lightReason') for (const r of REASONS) out[`lightReason.${r.kind}`] = w.lightReason(r)
    else if (key === 'summary') for (const s of STEPS) out[`summary.${s}`] = w.summary(s, 1, 1, LANE, true)
    else out[key] = (v as (...a: unknown[]) => string)(...(args[key] ?? []))
  }
  return out
}

describe('the cockpit\'s buttons in the person\'s language (F99985)', () => {
  test('German and Russian have a text for every English one, and none is left in English', async () => {
    const en = said(WORDS.en)
    for (const lang of ['de', 'ru'] as const) {
      const other = said(WORDS[lang])
      expect(Object.keys(other).sort()).toEqual(Object.keys(en).sort())
      expect(Object.entries(other).filter(([k, x]) => !x || x === en[k]).map(([k]) => `${lang} ${k}`)).toEqual([])
    }
  })

  test('settings.json says German, Russian, or else English', async () => {
    expect(['Deutsch', 'de-AT', 'german', 'Russian', 'ru', 'Русский', 'English', 'français', '', undefined].map(langOf))
      .toEqual(['de', 'de', 'de', 'ru', 'ru', 'ru', 'en', 'en', 'en', 'en'])
  })

  test('a main button says in two to four words what its press does', async () => {
    const keys = ['viewAcceptance', 'readExplanation', 'answer', 'discuss', 'readDecision', 'overview', 'update', 'skipRelease', 'here', 'phone', 'away', 'answerInChat', 'dropQuestion', 'sendAnswer', 'choiceOk', 'choiceFix', 'choiceTicket', 'whyNote', 'explainAll', 'translate', 'original', 'accept', 'giveBack']
    for (const lang of LANGS) {
      const texts = said(WORDS[lang])
      expect(keys.filter(k => { const n = texts[k]!.split(/\s+/).length; return n < 2 || n > 4 }).map(k => `${lang} ${k}: ${texts[k]}`)).toEqual([])
    }
  })

  test('only the press that accepts says so, and accept and give back name the lane as it is', async () => {
    const accepts = { en: /^Accept\b/, de: /^Abnehmen/, ru: /^Принять/ }
    for (const lang of LANGS) {
      const w = WORDS[lang]
      expect(Object.entries(said(w)).filter(([k, x]) => k !== 'accept' && k !== 'acceptAll' && !k.startsWith('summary') && accepts[lang].test(x)).map(([k]) => k)).toEqual([])
      expect(STEPS.map(s => accepts[lang].test(executeLabelOf(w, s, 'done', LANE)))).toEqual([false, false, true, true, false, false, true])
      expect(executeLabelOf(w, 'accept', 'done', LANE).endsWith(' → done')).toBe(true)
      expect(executeLabelOf(w, 'giveBack', 'done', LANE).endsWith(` ${LANE}`)).toBe(true)
    }
    expect([WORDS.en.viewAcceptance, WORDS.de.viewAcceptance, WORDS.ru.viewAcceptance]).toEqual(['View acceptance', 'Abnahme ansehen', 'Посмотреть приёмку'])
  })
})
