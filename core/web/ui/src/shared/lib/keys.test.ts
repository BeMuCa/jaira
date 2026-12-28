import { test } from 'node:test';
import assert from 'node:assert/strict';
import { boardKey, closesPanel, globalKey, panelKey, searchKey, heldPress } from './keys.ts';

const inside = (sel: string) => ({ closest: (s: string) => (s.includes(sel) ? {} : null) });
const key = (over: object = {}) => ({
  key: 'Escape', defaultPrevented: false, ctrlKey: false, metaKey: false, altKey: false, target: inside('none'), ...over,
});

test('plain Escape closes', () => assert.equal(closesPanel(key()), true));
test('other keys do not', () => assert.equal(closesPanel(key({ key: 'Enter' })), false));
test('an already handled Escape does not', () => assert.equal(closesPanel(key({ defaultPrevented: true })), false));
for (const where of ['input', 'textarea', 'select', 'dialog', '[role="dialog"]', '[contenteditable]'])
  test(`Escape inside ${where} does not`, () => assert.equal(closesPanel(key({ target: inside(where) })), false));

test('panel keys: the letters that step and copy, nothing else', () => {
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

const press = (k: string, over: object = {}) => key({ key: k, ...over });

test('z, c and b are the board keys', () => {
  assert.deepEqual(['z', 'c', 'b', 'x', 'Z'].map((k) => boardKey(press(k))), ['widen', 'band', 'board', null, null]);
});
test('a board key with a modifier, while typing or already handled is not one', () => {
  assert.equal(boardKey(press('c', { ctrlKey: true })), null);
  assert.equal(boardKey(press('c', { metaKey: true })), null);
  assert.equal(boardKey(press('z', { defaultPrevented: true })), null);
  for (const where of ['input', 'textarea', 'select', '[contenteditable]'])
    assert.equal(boardKey(press('b', { target: inside(where) })), null, where);
  assert.equal(boardKey(press('b', { target: null })), 'board');
});

test('L and S are the roadmap and settings keys everywhere, but not while typing or with a modifier', async () => {
  const { globalKey } = await import('./keys.ts');
  assert.equal(globalKey(press('L')), 'roadmap');
  // n creates an epic on every page, also with the focus in a ticket panel.
  assert.equal(globalKey(press('n')), 'new');
  assert.equal(globalKey(press('n', { target: inside('[data-ticket-panel]') })), 'new');
  for (const where of ['input', 'textarea', 'dialog']) assert.equal(globalKey(press('n', { target: inside(where) })), null, where);
  assert.equal(globalKey(press('l')), null);
  assert.equal(globalKey(press('S')), 'settings');
  assert.equal(globalKey(press('s')), null);
  assert.equal(globalKey(press('S', { ctrlKey: true })), null);
  assert.equal(globalKey(press('L', { ctrlKey: true })), null);
  assert.equal(globalKey(press('L', { defaultPrevented: true })), null);
  for (const where of ['input', 'textarea', 'select', '[contenteditable]', 'dialog', '[role="dialog"]']) {
    assert.equal(globalKey(press('L', { target: inside(where) })), null, where);
    assert.equal(globalKey(press('S', { target: inside(where) })), null, where);
  }
});

test('keyTaken: a modifier, a handled key or a field takes the key', async () => {
  const { keyTaken } = await import('./keys.ts');
  assert.equal(keyTaken(press('e')), false);
  assert.equal(keyTaken(press('e', { altKey: true })), true);
  assert.equal(keyTaken(press('e', { defaultPrevented: true })), true);
  assert.equal(keyTaken(press('e', { target: inside('dialog') })), true);
});

test('controlOwns: Enter on a button or link and arrows in a list stay with the control', async () => {
  const { controlOwns } = await import('./keys.ts');
  for (const where of ['button', 'a[href]', '[role="button"]'])
    assert.equal(controlOwns(press('Enter', { target: inside(where) })), true, where);
  for (const where of ['ul', 'ol', 'select', '[data-scroll]'])
    assert.equal(controlOwns(press('ArrowDown', { target: inside(where) })), true, where);
  assert.equal(controlOwns(press('Enter')), false);
  assert.equal(controlOwns(press('ArrowDown')), false);
  assert.equal(controlOwns(press('e', { target: inside('button') })), false);
  assert.equal(controlOwns(press('Enter', { target: inside('ul') })), false);
});

test('m is the move key, M the milestone picker', () => {
  assert.equal(boardKey(press('m')), 'move');
  assert.equal(boardKey(press('M')), 'milestone');
});

test('no key is listed twice in one scope', async () => {
  const { KEYS } = await import('./keys.ts');
  const seen = KEYS.map((r) => `${r.scope} ${r.key}`);
  assert.equal(new Set(seen).size, seen.length);
});

test('every listed key is the one its handler looks up', async () => {
  const { KEYS, globalKey } = await import('./keys.ts');
  const look = { board: boardKey, panel: panelKey, global: globalKey };
  for (const r of KEYS)
    if (r.key !== 'Ctrl/Cmd-K') assert.equal(look[r.scope](press(r.key)), r.name, `${r.scope} ${r.key}`);
});

test('the new board and global keys stay out of fields, dialogs and modifiers', async () => {
  const { KEYS, globalKey } = await import('./keys.ts');
  for (const r of KEYS.filter((r) => r.scope !== 'panel')) {
    const look = r.scope === 'board' ? boardKey : globalKey;
    for (const where of ['input', 'textarea', 'select', '[contenteditable]', 'dialog', '[role="dialog"]'])
      assert.equal(look(press(r.key, { target: inside(where) })), null, `${r.key} in ${where}`);
    assert.equal(look(press(r.key, { ctrlKey: true })), null, r.key);
    assert.equal(look(press(r.key, { defaultPrevented: true })), null, r.key);
  }
});

test('Ctrl-K and Cmd-K search, also from a field, never over a dialog', async () => {
  const { searchKey } = await import('./keys.ts');
  assert.equal(searchKey(press('k', { ctrlKey: true })), true);
  assert.equal(searchKey(press('K', { metaKey: true })), true);
  assert.equal(searchKey(press('k', { ctrlKey: true, target: inside('input') })), true);
  assert.equal(searchKey(press('k')), false);
  assert.equal(searchKey(press('k', { ctrlKey: true, altKey: true })), false);
  assert.equal(searchKey(press('k', { ctrlKey: true, shiftKey: true })), false);
  assert.equal(searchKey(press('k', { ctrlKey: true, defaultPrevented: true })), false);
  for (const where of ['dialog', '[role="dialog"]'])
    assert.equal(searchKey(press('k', { ctrlKey: true, target: inside(where) })), false, where);
});

test('z, c and b are quiet with focus inside the ticket panel; m is not, and outside all work', () => {
  const panel = inside('[data-ticket-panel]');
  for (const k of ['z', 'c', 'b']) assert.equal(boardKey(press(k, { target: panel })), null, k);
  assert.equal(boardKey(press('m', { target: panel })), 'move');
  assert.deepEqual(['z', 'c', 'b', 'm'].map((k) => boardKey(press(k))), ['widen', 'band', 'board', 'move']);
});

test('E and B go to Epics and Board; lowercase b stays the next board', () => {
  assert.equal(globalKey(press('E')), 'epics');
  assert.equal(globalKey(press('B')), 'board');
  assert.equal(globalKey(press('b')), null);
  assert.equal(boardKey(press('b')), 'board');
  for (const k of ['E', 'B']) {
    for (const where of ['input', 'textarea', '[contenteditable]', 'dialog']) assert.equal(globalKey(press(k, { target: inside(where) })), null, k);
    for (const mod of ['ctrlKey', 'metaKey', 'altKey']) assert.equal(globalKey(press(k, { [mod]: true })), null, k);
  }
  assert.equal(searchKey(press('e')), false);
});

test('a, R and X accept, reject and delete: not while typing, held, modified or in a dialog; r still reloads', () => {
  assert.deepEqual(['a', 'R', 'X'].map((k) => panelKey(press(k))), ['accept', 'reject', 'delete']);
  for (const k of ['A', 'r', 'x']) assert.equal(panelKey(press(k)), null, k);
  assert.equal(globalKey(press('r')), 'refresh');
  assert.equal(globalKey(press('R')), null);
  for (const k of ['a', 'R', 'X']) {
    for (const over of [{ ctrlKey: true }, { metaKey: true }, { altKey: true }, { repeat: true }, { defaultPrevented: true }])
      assert.equal(panelKey(press(k, over)), null, `${k} ${JSON.stringify(over)}`);
    for (const where of ['input', 'textarea', 'select', '[contenteditable]', 'dialog', '[role="dialog"]'])
      assert.equal(panelKey(press(k, { target: inside(where) })), null, `${k} in ${where}`);
  }
  assert.equal(panelKey(press('j', { repeat: true })), 'j', 'stepping may repeat');
});

// A disabled box drops the focus to the page, so the target alone does not say
// that a dialog stands over it.
test('no page key is taken while a modal dialog is open, wherever the focus is', () => {
  Object.assign(globalThis, { document: { querySelector: (s: string) => (s === 'dialog:modal' ? {} : null) } });
  try {
    assert.equal(closesPanel(press('Escape')), false);
    for (const k of ['y', 'j', 'k', 'b', 'l', 'a', 'R', 'X']) assert.equal(panelKey(press(k)), null, k);
    for (const k of ['z', 'm', 'j']) assert.equal(boardKey(press(k)), null, k);
    for (const k of ['r', '?', 'S', 'L', 'E', 'B']) assert.equal(globalKey(press(k)), null, k);
    assert.equal(searchKey(press('k', { ctrlKey: true })), false);
  } finally {
    Reflect.deleteProperty(globalThis, 'document');
  }
});

test('a held Enter presses nothing in a dialog', () => {
  const enter = (over: object) => key({ key: 'Enter', repeat: true, target: inside('dialog'), ...over });
  assert.equal(heldPress(enter({})), true);
  assert.equal(heldPress(enter({ repeat: false })), false);
  assert.equal(heldPress(enter({ key: 'ArrowDown' })), false); // arrows may repeat
  assert.equal(heldPress(enter({ target: inside('none') })), false); // the page and a textarea's new line
});
