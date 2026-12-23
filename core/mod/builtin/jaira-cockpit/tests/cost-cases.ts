// What an answer costs in input-token prices, for the cockpit's own count
// (prices.test.ts) and scripts/lane-eval/metrics.sh alike: its test,
// scripts/lane_eval_metrics_test.go, cuts the list out and reads it as JSON,
// so it stays valid JSON between its first and last line.
// Every answer: 1000 tokens of input, 2000 written to the cache, 10000 read.
// hour: how many of the 2000 live an hour; null where the answer does not say.
export const CASES = [
  { "model": "claude-opus-5-6", "hour": 0, "costEq": 4000 },
  { "model": "claude-opus-5-6", "hour": 2000, "costEq": 5500 },
  { "model": "claude-opus-5-6", "hour": 500, "costEq": 4375 },
  { "model": "claude-opus-5-6", "hour": null, "costEq": 4000 },
  { "model": "claude-opus-5-6[1m]", "hour": 0, "costEq": 4000 },
  { "model": "claude-sonnet-5-6", "hour": 0, "costEq": 4000 },
  { "model": "claude-fable-5-2", "hour": 0, "costEq": 3750 },
  { "model": "us.anthropic.claude-fable-5-2-v1:0", "hour": 0, "costEq": 3750 },
  { "model": "claude-fable-5", "hour": 0, "costEq": 4500 },
  { "model": "claude-haiku-5-5", "hour": 0, "costEq": 4500 },
  { "model": "claude-haiku-4-5-20251001", "hour": 0, "costEq": 4500 },
  { "model": "claude-opus-5@20260101", "hour": 0, "costEq": 4500 },
  { "model": "claude-opus-5.6", "hour": 0, "costEq": 4000 },
  { "model": "anthropic/claude-opus-5.6", "hour": 0, "costEq": 4000 },
  { "model": "claude-opus-5.6-20260101", "hour": 0, "costEq": 4000 },
  { "model": "claude-opus-5_6", "hour": 0, "costEq": 4500 },
  { "model": "claude-opus-5-66", "hour": 0, "costEq": 4500 },
  { "model": "claude-opus-9", "hour": 2000, "costEq": 6000 },
  { "model": "some-other-model", "hour": 0, "costEq": 4500 },
  { "model": "", "hour": 0, "costEq": 4500 }
]
