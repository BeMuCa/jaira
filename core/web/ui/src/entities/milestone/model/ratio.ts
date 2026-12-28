// How full a milestone's meter is, 0 to 1. Work in between never looks
// untouched or finished: one of 400 shows, 399 of 400 leaves a gap.
export function ratio(done: number, total: number): number {
  if (done <= 0) return 0;
  if (done >= total) return 1;
  return Math.min(Math.max(done / total, 0.04), 0.96);
}
