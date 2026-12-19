import { test } from 'node:test';
import assert from 'node:assert/strict';
import { closesPanel, panelKey } from './keys.ts';

const inside = (sel: string) => ({ closest: (s: string) => (s.includes(sel) ? {} : null) });
const key = (over: object = {}) => ({ key: 'Escape', defaultPrevented: false, target: inside('none'), ...over });

test('plain Escape closes', () => assert.equal(closesPanel(key()), true));
test('other keys do not', () => assert.equal(closesPanel(key({ key: 'Enter' })), false));
test('an already handled Escape does not', () => assert.equal(closesPanel(key({ defaultPrevented: true })), false));
for (const where of ['input', 'textarea', 'select', 'dialog', '[role="dialog"]', '[contenteditable]'])
  test(`Escape inside ${where} does not`, () => assert.equal(closesPanel(key({ target: inside(where) })), false));

test('panel keys: the five letters, nothing else', () => {
  for (const k of ['y', 'j', 'k', 'b', 'l']) assert.equal(panelKey(key({ key: k })), k);
  assert.equal(panelKey(key({ key: 'x' })), null);
  assert.equal(panelKey(key({ key: 'Y' })), null);
});
test('panel keys stay out of fields, modifiers and handled keys', () => {
  for (const where of ['input', 'textarea', '[contenteditable]', 'dialog'])
    assert.equal(panelKey(key({ key: 'j', target: inside(where) })), null, where);
  assert.equal(panelKey(key({ key: 'y', ctrlKey: true })), null);
  assert.equal(panelKey(key({ key: 'y', metaKey: true })), null);
  assert.equal(panelKey(key({ key: 'y', defaultPrevented: true })), null);
});
