// The predecessors typed into the form: a comma-separated list of names (or
// <name>-<ID> for twins). The server judges each one; this only cuts the text.
export const afterTokens = (text: string): string[] =>
  text.split(',').map((s) => s.trim()).filter((s) => s !== '');
