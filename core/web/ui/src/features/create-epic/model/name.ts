const UMLAUT: Record<string, string> = { ä: 'ae', ö: 'oe', ü: 'ue', ß: 'ss' };

// The short name a person types into 'jaira epic ...', derived from the name:
// what tag.Normalize (core/tag) takes unchanged. '' when a letter or digit
// would be dropped, or nothing is left: asking is the lesser mistake.
export function shortName(name: string): string {
  const plain = name
    .toLowerCase()
    .normalize('NFC')
    .replace(/[äöüß]/g, (c) => UMLAUT[c])
    .normalize('NFD')
    .replace(/\p{M}/gu, '');
  if (/(?![a-z0-9])[\p{L}\p{N}]/u.test(plain)) return '';
  return plain.replace(/[^a-z0-9]+/g, '-').replace(/^-/, '').slice(0, 48).replace(/-$/, '');
}
