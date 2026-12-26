// What the Claude models charge for input and for the prompt cache: the one
// table the cache guard (cache.ts), cost_eq in ~/.jaira/metrics.csv (metrics.ts)
// and scripts/lane-eval/metrics.sh count with. Pure.
//
// The script cuts the object below out of this file and reads it as JSON, so
// it stays valid JSON between its first and last line: quoted keys, no
// comments, no trailing comma. (A mod cannot import a .json file.)
//
// input: US dollars per million input tokens. over: the input price of a
// prompt longer than that many tokens. read, write: times the input price, for
// a cache read and for a cache write that lives five minutes or an hour.
// model: finds the table's key in a model id: anything may stand before it, a
// date, "[1m]" or a Bedrock or Vertex ending after it, and the version may be
// written 5.6. Any other ending is a model the table does not have, never the
// one whose name it starts with. unknown: what a model outside
// the table is counted with; Anthropic's rule for "all other models" is the
// read, the input price is the one Opus had when the guard was written.
// Fast mode, twice the input price, is not counted: a mod is not told of it.
export const PRICES = {
  "source": "https://platform.claude.com/docs/en/about-claude/pricing",
  "checked": "2026-12-23",
  "model": "claude-[a-z]+-[0-9]+([-.][0-9]{1,2})?(?=$|[@:\\[]|-[0-9]{8}|-v[0-9]|-latest)",
  "write": { "5m": 1.25, "1h": 2 },
  "unknown": { "input": 5, "read": 0.1 },
  "models": {
    "claude-fable-5-2": { "input": 8, "read": 0.025 },
    "claude-mythos-5-2": { "input": 8, "read": 0.025 },
    "claude-fable-5-1": { "input": 10, "read": 0.025 },
    "claude-mythos-5-1": { "input": 10, "read": 0.025 },
    "claude-fable-5": { "input": 10, "read": 0.1 },
    "claude-mythos-5": { "input": 10, "read": 0.1 },
    "claude-opus-5-6": { "input": 4, "read": 0.05 },
    "claude-opus-5-5": { "input": 4, "read": 0.05 },
    "claude-opus-5": { "input": 5, "read": 0.1 },
    "claude-opus-4-8": { "input": 5, "read": 0.1 },
    "claude-opus-4-7": { "input": 5, "read": 0.1 },
    "claude-opus-4-6": { "input": 5, "read": 0.1 },
    "claude-opus-4-5": { "input": 5, "read": 0.1 },
    "claude-opus-4-1": { "input": 15, "read": 0.1 },
    "claude-opus-4": { "input": 15, "read": 0.1 },
    "claude-sonnet-5-6": { "input": 2, "read": 0.05 },
    "claude-sonnet-5-5": { "input": 2, "read": 0.05 },
    "claude-sonnet-5": { "input": 2, "read": 0.1 },
    "claude-sonnet-4-6": { "input": 3, "read": 0.1 },
    "claude-sonnet-4-5": { "input": 3, "read": 0.1 },
    "claude-sonnet-4": { "input": 3, "read": 0.1 },
    "claude-haiku-5-5": { "input": 0.1, "read": 0.1, "over": { "tokens": 100000, "input": 0.5 } },
    "claude-haiku-4-5": { "input": 1, "read": 0.1 }
  }
}

export type Price = { input: number; read: number; over?: { tokens: number; input: number } }

// The model's prices, or undefined for one the table does not have.
export function priceOf(model: string): Price | undefined {
  const key = new RegExp(PRICES.model).exec(model)?.[0].replace('.', '-') ?? ''
  return Object.hasOwn(PRICES.models, key) ? (PRICES.models as Record<string, Price>)[key] : undefined
}

export type CacheTtl = keyof typeof PRICES.write

// What writing this many tokens to the cache costs, in dollars. usdPerMTok is
// the person's own input price and goes before the table; isGuess says that
// neither they nor the table know the model's price.
export function writeCost(input: { tokens: number; model: string; ttl: CacheTtl; usdPerMTok?: number }): { usd: number; isGuess: boolean } {
  const { tokens, model, ttl, usdPerMTok } = input
  const known = priceOf(model)
  const listed = known?.over !== undefined && tokens > known.over.tokens ? known.over.input : known?.input
  const perMTok = usdPerMTok ?? listed ?? PRICES.unknown.input
  return { usd: (tokens * PRICES.write[ttl] * perMTok) / 1_000_000, isGuess: usdPerMTok === undefined && known === undefined }
}

export type Usage = {
  input_tokens?: number
  cache_creation_input_tokens?: number
  // The part of the cache writes that lives an hour; the rest lives five minutes.
  ephemeral_1h_input_tokens?: number
  cache_read_input_tokens?: number
  output_tokens?: number
  model?: string
}

// Input and cache of one answer in input-token prices of its model, not rounded.
export function costEq(u: Usage): number {
  const hour = u.ephemeral_1h_input_tokens ?? 0
  const read = (priceOf(u.model ?? '') ?? PRICES.unknown).read
  return (u.input_tokens ?? 0)
    + ((u.cache_creation_input_tokens ?? 0) - hour) * PRICES.write['5m'] + hour * PRICES.write['1h']
    + (u.cache_read_input_tokens ?? 0) * read
}
