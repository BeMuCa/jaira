import { test } from 'node:test';
import assert from 'node:assert/strict';
import { shortName } from './name.ts';

// What tag.Normalize (core/tag) lets through unchanged.
const SERVER = /^[a-z0-9]+(-[a-z0-9]+)*$/;

test('the short name the dialog derives', () => {
  const cases: [string, string][] = [
    ['Pay later', 'pay-later'],
    ['  PAY   Later  ', 'pay-later'],
    ['pay_later\tnow', 'pay-later-now'],
    ['R&D / Q4.1: the "big" one', 'r-d-q4-1-the-big-one'],
    ['--pay--later--', 'pay-later'],
    ['2027', '2027'],
    ['Überfällige Größe', 'ueberfaellige-groesse'],
    ['U\u0308ber', 'ueber'], // decomposed, as macOS types it
    ['STRAẞE', 'strasse'],
    ['Café à la crème, İstanbul', 'cafe-a-la-creme-istanbul'],
    ['ship it 🚀', 'ship-it'],
    ['a'.repeat(300), 'a'.repeat(48)],
    ['a'.repeat(47) + ' tail', 'a'.repeat(47)],
    // A letter that would be dropped, or nothing left: the person types it.
    ['Søren', ''],
    ['Łódź', ''],
    ['Оплата later', ''],
    ['支払い', ''],
    ['x²', ''],
    ['', ''],
    ['  & / . ', ''],
    ['🚀', ''],
  ];
  for (const [name, want] of cases) {
    const got = shortName(name);
    assert.equal(got, want, JSON.stringify(name));
    if (got) assert.match(got, SERVER, JSON.stringify(name));
  }
});
