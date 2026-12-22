// The move by drag and drop, in a real browser against a real 'jaira web' and
// a board of its own in a temporary HOME. Lanes are asserted with 'jaira show'.
//
//   JAIRA_BIN=/path/to/jaira npm run e2e     (JAIRA_E2E_BROWSER=firefox)
import { after, before, beforeEach, test, type TestContext } from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync, spawn, type ChildProcess } from 'node:child_process';
import { cpSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { chromium, firefox, type Browser, type Locator, type Page, type Route } from 'playwright';

const bin = resolve(process.env.JAIRA_BIN ?? assert.fail('JAIRA_BIN names the jaira binary under test'));
const root = mkdtempSync(join(tmpdir(), 'jaira-e2e-'));
const repo = join(root, 'repo');
const env: NodeJS.ProcessEnv = { ...process.env, HOME: join(root, 'home'), JAIRA_HOME: join(root, 'home', '.jaira') };
delete env.JAIRA_SESSION;

const run = (cmd: string, ...args: string[]) => execFileSync(cmd, args, { cwd: repo, env, encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'] });
const jaira = (...args: string[]) => run(bin, ...args);
const show = (id: string) => JSON.parse(jaira('show', id, '--json'));
const file = (id: string) => {
  const dir = join(repo, '.jaira', 'tickets');
  return join(dir, readdirSync(dir).find((f) => f.startsWith(id))!);
};

const milestoneId = (name: string) =>
  (JSON.parse(jaira('milestone', 'ls', '--json')).milestones as { id: string; name: string }[]).find((m) => m.name === name)!.id;

// A ticket in the given lane. Fixtures may force; the page under test may not.
function ticket(title: string, lane = 'todo'): string {
  const { id } = JSON.parse(jaira('create', title, '--goal', 'g', '--context', 'c', '--dod', 'd', '--assignee', 'e2e', '--json'));
  if (lane === 'signoff') {
    jaira('move', id, '--to', 'in-progress');
    jaira('dod', id, '1', '--done', '--proof', 'x');
    writeFileSync(join(repo, id), 'x');
    run('git', 'add', id);
    run('git', 'commit', '-qm', `feat(${show(id).handle}): x`);
    jaira('move', id, '--to', 'signoff', '--what', 'w', '--why', 'y', '--resolves', 'r');
  } else if (lane !== 'backlog') jaira('move', id, '--to', lane);
  return id;
}

// A second board, 'two', for one test.
function boardTwo(t: TestContext) {
  cpSync(join(repo, '.jaira', 'lanes'), join(repo, '.jaira', 'boards', 'two', 'lanes'), { recursive: true });
  t.after(() => rmSync(join(repo, '.jaira', 'boards'), { recursive: true, force: true }));
}

let server: ChildProcess;
let browser: Browser;
let page: Page;
let url = '';
let sent: { ids: string[]; to: string; [k: string]: unknown }[] = [];
const errors: string[] = [];

// 'jaira web' on the board, and the address it prints.
async function serve(): Promise<[ChildProcess, string]> {
  const child = spawn(bin, ['web', '--port', '0', '--no-open'], { cwd: repo, env, stdio: ['ignore', 'pipe', 'pipe'] });
  return [child, await new Promise<string>((done, fail) => {
    const read = (chunk: Buffer) => {
      const m = /http:\/\/127\.0\.0\.1:\d+\//.exec(String(chunk));
      if (m) done(m[0]);
    };
    child.stdout!.on('data', read);
    child.stderr!.on('data', read);
    child.on('exit', (code) => fail(new Error(`jaira web ended with ${code}`)));
  })];
}

before(async () => {
  mkdirSync(repo, { recursive: true });
  mkdirSync(env.HOME!, { recursive: true });
  run('git', 'init', '-q');
  run('git', 'config', 'user.name', 'e2e');
  run('git', 'config', 'user.email', 'e2e@example.invalid');
  run('git', 'commit', '-q', '--allow-empty', '-m', 'init');
  jaira('init');
  [server, url] = await serve();
  browser = await (process.env.JAIRA_E2E_BROWSER === 'firefox' ? firefox : chromium).launch();
  // Wide enough for every lane, so no drag has to scroll.
  page = await browser.newPage({ viewport: { width: 4200, height: 1000 } });
  page.setDefaultTimeout(8000);
  page.on('request', (r) => {
    if (r.url().endsWith('/tickets/move')) sent.push(r.postDataJSON());
  });
  page.on('pageerror', (e) => errors.push(e.message));
});

after(async () => {
  await browser?.close();
  server?.kill();
  rmSync(root, { recursive: true, force: true });
});

beforeEach(async () => {
  await page.mouse.up(); // a failed test may have left the button down
  await page.unrouteAll();
  await page.goto(url);
  await page.reload();
  await page.locator('section.lane').first().waitFor();
  sent = [];
});

// Not the inert twin a crossfade leaves behind for a moment.
const card = (id: string) => page.locator(`li[data-card="${id}"]:not([inert])`);
const lane = (id: string) => page.locator(`section[data-lane="${id}"]`);
const inLane = (id: string, l: string) => lane(l).locator(`li[data-card="${id}"]`).waitFor();
const dialog = () => page.getByRole('dialog', { name: /^Move to/ });
const picker = () => page.getByRole('dialog', { name: 'Move to lane' });
const picked = () => page.locator('li.picked:not([inert])');
const button = (name: string) => dialog().getByRole('button', { name, exact: true });

// The page answers before the disk is read, so the disk is asked until it agrees.
async function until(check: () => boolean | Promise<boolean>, what: string) {
  for (let i = 0; i < 100; i++) {
    if (await check()) return;
    await page.waitForTimeout(100);
  }
  assert.fail(`${what}; sent ${JSON.stringify(sent)}; dialog ${(await dialog().allInnerTexts()).join()}`);
}
const onDisk = (id: string, l: string) => until(() => show(id).status === l, `${id} never reached ${l}, is in ${show(id).status}`);

async function hold(id: string, over: string) {
  // A fixture walks a ticket through lanes: wait until the board shows where it ended.
  await inLane(id, show(id).status);
  await card(id).hover();
  await page.mouse.down();
  // Twice, or dragover is not sent in every browser.
  await lane(over).hover();
  await lane(over).hover();
}
async function drag(id: string, to: string) {
  await hold(id, to);
  await page.mouse.up();
}
const pick = async (id: string) => {
  await inLane(id, show(id).status);
  await card(id).click({ modifiers: ['Control'] });
};

// Moves wait at the network until the returned function lets them through.
async function stall(): Promise<() => void> {
  let release = () => {};
  const gate = new Promise<void>((r) => (release = r));
  await page.route('**/tickets/move', async (r) => {
    await gate;
    await r.continue();
  });
  return release;
}

test('a drag to another lane moves the ticket on disk, without a dialog', async () => {
  const id = ticket('drag me');
  await drag(id, 'backlog');
  await onDisk(id, 'backlog');
  await inLane(id, 'backlog');
  assert.equal(await dialog().count(), 0);
  assert.equal(sent.length, 1);
});

test('a thin empty strip takes a drop and lights up', async () => {
  const id = ticket('to the strip');
  await hold(id, 'in-progress');
  assert.match((await lane('in-progress').getAttribute('class'))!, /thin.*over|over.*thin/);
  await page.mouse.up();
  await onDisk(id, 'in-progress');
});

test('a drop on the own lane sends nothing', async () => {
  const id = ticket('stay');
  await drag(id, 'todo');
  await page.waitForTimeout(500);
  assert.equal(sent.length, 0);
});

test('Esc cancels a drag', async () => {
  const id = ticket('cancelled');
  await hold(id, 'backlog');
  await page.keyboard.press('Escape');
  await page.mouse.up();
  await page.waitForTimeout(500);
  assert.equal(sent.length, 0);
  assert.equal(show(id).status, 'todo');
});

test('a refused drop snaps back with the reasons; force asks again and moves', async () => {
  const id = ticket('<img src=x onerror="window.pwned=1">', 'in-progress');
  await drag(id, 'signoff');
  await dialog().getByText('outcome-what, which is still empty').waitFor();
  await inLane(id, 'in-progress');
  assert.equal(show(id).status, 'in-progress');
  assert.equal(await dialog().locator('img').count(), 0);
  assert.equal(await page.evaluate(() => (window as { pwned?: number }).pwned), undefined);
  assert.ok(await button('Retry').isDisabled());
  await button('Force (f)').focus();
  await page.keyboard.press('f');
  await dialog().getByText(/This overrides \d+ refusal/).waitFor();
  assert.equal(show(id).status, 'in-progress', 'nothing moves before the second confirm');
  await button('Yes, force').click();
  await onDisk(id, 'signoff');
  await inLane(id, 'signoff');
  await dialog().waitFor({ state: 'detached' });
});

for (const [to, label, field] of [['human', 'Question', 'question'], ['blocked', 'Reason', 'blocked_reason']]) {
  test(`a drop into ${to} asks for the ${label.toLowerCase()}, and a blank one is none`, async () => {
    const id = ticket(`into ${to}`);
    await drag(id, to);
    const input = dialog().getByLabel(label);
    await input.fill('  \n ');
    assert.ok(await button('Retry').isDisabled());
    await input.fill('which one?');
    await button('Retry').click();
    await onDisk(id, to);
    assert.equal(show(id)[field], 'which one?');
    await dialog().waitFor({ state: 'detached' });
  });
}

test('out of signoff asks what is still open and stores it as a note', async () => {
  const id = ticket('send back', 'signoff');
  await drag(id, 'in-progress');
  await dialog().getByLabel('What is still open').fill('the edge case');
  await button('Retry').click();
  await onDisk(id, 'in-progress');
  assert.match(readFileSync(file(id), 'utf8'), /the edge case/);
});

// The server answers these with 400: the text stays, to be rephrased.
test('a retried note the server rejects keeps its field and text', async () => {
  const id = ticket('bad note', 'signoff');
  await drag(id, 'in-progress');
  const note = dialog().getByLabel('What is still open');
  for (const bad of ['still open:\n- [ ] the empty case', 'still open:\n# the empty case']) {
    await note.fill(bad);
    await button('Retry').click();
    await dialog().getByText('rephrase it').waitFor();
    assert.equal(await note.inputValue(), bad);
    assert.equal(show(id).status, 'signoff');
  }
  await note.fill('still open:\nthe empty case');
  await button('Retry').click();
  await onDisk(id, 'in-progress');
  assert.match(readFileSync(file(id), 'utf8'), /the empty case/);
  await dialog().waitFor({ state: 'detached' });
});

test('a forced text the server rejects keeps its field, text, Retry and Force', async () => {
  const id = ticket('bad force', 'in-progress');
  await drag(id, 'signoff');
  const what = dialog().getByLabel('What was done');
  // Set, not typed: Firefox leaves the control character out of fill().
  await what.evaluate((t: HTMLTextAreaElement) => {
    t.value = 'a\u0007b';
    t.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await button('Force (f)').click();
  await button('Yes, force').click();
  await dialog().getByText('U+0007').waitFor();
  assert.equal(await what.inputValue(), 'a\u0007b');
  assert.equal(await button('Retry').count(), 1);
  await what.fill('ab');
  await button('Force (f)').click();
  await button('Yes, force').click();
  await onDisk(id, 'signoff');
  assert.equal(show(id).outcome.what, 'ab');
});

// A 409 that is not "moved meanwhile": the first Retry stored the outcome, so a
// corrected one is not the person's to write. The correction stays in the field.
for (const press of ['Retry', 'Force']) {
  test(`a corrected outcome refused on ${press} keeps the field, its text, Retry and Force`, async () => {
    const id = ticket(`corrected ${press}`);
    await drag(id, 'done');
    for (const label of ['What was done', 'Why', 'How it resolves the ticket']) await dialog().getByLabel(label).fill('first');
    await button('Retry').click();
    // Refused again by the gates, and the text is on the ticket now.
    await until(() => show(id).outcome?.what === 'first', 'the first retry never stored the outcome');
    const what = dialog().getByLabel('What was done');
    await what.fill('corrected');
    if (press === 'Force') {
      await button('Force (f)').click();
      await button('Yes, force').click();
    } else await button('Retry').click();
    await dialog().getByText('already holds').waitFor();
    assert.equal(await what.inputValue(), 'corrected');
    assert.equal(await button('Retry').count(), 1);
    assert.equal(await button('Force (f)').count(), 1);
    assert.equal(show(id).status, 'todo');
  });
}

// The answers that carry no result per ticket: the request refused as a whole,
// broken off, or never answered.
test('a retry whose request fails as a whole keeps the field, its text, Retry and Force', async () => {
  const id = ticket('whole request', 'in-progress');
  await drag(id, 'signoff');
  const what = dialog().getByLabel('What was done');
  await what.fill('typed');
  await dialog().getByLabel('Why').fill('y');
  await dialog().getByLabel('How it resolves the ticket').fill('r');
  const answers: [string, (r: Route) => Promise<void>][] = [
    ...[400, 404, 409, 500].map((status): [string, (r: Route) => Promise<void>] =>
      [`whole ${status}`, (r) => r.fulfill({ status, json: { error: `whole ${status}` } })]),
    ['broke off', (r) => r.fulfill({ status: 200, body: '{"results":[' })],
    ['Failed to fetch|NetworkError', (r) => r.abort()],
  ];
  for (const [says, answered] of answers) {
    await page.unrouteAll();
    await page.route('**/tickets/move', answered);
    await button('Retry').click();
    await dialog().getByText(new RegExp(says)).waitFor();
    assert.equal(await what.inputValue(), 'typed', says);
    assert.equal(await button('Retry').count(), 1, says);
    assert.equal(await button('Force (f)').count(), 1, says);
  }
});

// A teammate wrote the ticket and this clone fetched: the file is older than
// its ref. The note is nowhere but in the dialog.
test('a retry on a file older than its ref keeps the note until the pull', async (t) => {
  const bare = join(root, 'origin.git');
  run('git', 'init', '-q', '--bare', bare);
  run('git', 'remote', 'add', 'origin', bare);
  t.after(() => run('git', 'remote', 'remove', 'origin'));
  const { id } = JSON.parse(jaira('create', 'stale file', '--goal', 'g', '--context', 'c', '--dod', 'd', '--assignee', 'e2e', '--json'));
  jaira('pull', id);
  jaira('move', id, '--to', 'human', '--question', 'q');
  // A server of its own: it has the remote from the start.
  const [own, at] = await serve();
  t.after(() => own.kill());
  await page.goto(at);
  await drag(id, 'todo');
  const note = dialog().getByLabel('What is still open');
  await note.fill('a long note');
  const current = readFileSync(file(id), 'utf8');
  writeFileSync(file(id), current.replace(/^updated-at: .*$/m, 'updated-at: 2000-01-01T00:00:00Z'));
  await button('Retry').click();
  await dialog().getByText('jaira pull').waitFor();
  assert.equal(await note.inputValue(), 'a long note');
  jaira('pull', id);
  await button('Retry').click();
  await onDisk(id, 'todo');
  assert.match(readFileSync(file(id), 'utf8'), /a long note/);
});

test('in a bulk retry one ticket is rejected for its text while the other moves', async () => {
  // Only the one out of signoff is sent the note.
  const ids = [ticket('bulk note', 'signoff'), ticket('bulk plain')];
  await page.reload();
  for (const id of ids) await pick(id);
  await drag(ids[0], 'human');
  const note = dialog().getByLabel('What is still open');
  await note.fill('open:\n# heading');
  await dialog().getByLabel('Question').fill('which?');
  await button('Retry').click();
  await onDisk(ids[1], 'human');
  await dialog().getByText('rephrase it').waitFor();
  assert.equal(await note.inputValue(), 'open:\n# heading');
  assert.equal(show(ids[0]).status, 'signoff');
  await note.fill('open');
  await button('Retry').click();
  // Now the gate asks it for the question, which is still there from before.
  await dialog().getByLabel('Question').waitFor();
  assert.equal(await dialog().getByLabel('Question').inputValue(), 'which?');
  await button('Retry').click();
  await onDisk(ids[0], 'human');
});

test('a note asked first survives a later gate refusal and the force', async () => {
  const id = ticket('note then gate', 'signoff');
  await drag(id, 'human');
  await dialog().getByLabel('What is still open').fill('kept across refusals');
  const release = await stall();
  const inDialog = () => page.evaluate(() => !!document.activeElement?.closest('dialog'));
  await button('Retry').click();
  await page.waitForTimeout(200); // the disabled button has dropped its focus
  assert.ok(await inDialog(), 'focus stays in the dialog while the retry is under way');
  release();
  await dialog().getByLabel('Question').waitFor();
  assert.equal(await dialog().getByLabel('What is still open').inputValue(), 'kept across refusals');
  assert.ok(await inDialog(), 'and after it');
  await page.keyboard.press('m');
  assert.equal(await page.getByRole('dialog').count(), 1, 'no picker over the dialog');
  await page.keyboard.press('f');
  await dialog().getByText(/This overrides/).waitFor();
  assert.ok(await inDialog(), 'in the confirm step');
  await button('No').click();
  assert.ok(await inDialog(), 'and back out of it');
  await page.keyboard.press('f');
  await button('Yes, force').click();
  await onDisk(id, 'human');
  assert.match(readFileSync(file(id), 'utf8'), /kept across refusals/);
});

test('a board switched during a retry of two groups still sends the second', async (t) => {
  boardTwo(t);
  // Out of signoff is asked for a note and a question, out of todo for the question only.
  const ids = [ticket('group note', 'signoff'), ticket('group plain')];
  await page.reload();
  for (const id of ids) await pick(id);
  await drag(ids[0], 'human');
  await dialog().getByLabel('What is still open').fill('open');
  await dialog().getByLabel('Question').fill('for both groups');
  const release = await stall();
  sent = [];
  await button('Retry').click();
  const onTwo = page.waitForResponse((r) => r.url().includes('/board?board=two'));
  await page.evaluate(() => (location.hash += '?board=two'));
  assert.equal((await onTwo).status(), 200, 'the second board is there');
  await dialog().waitFor({ state: 'detached' });
  assert.match(page.url(), /board=two/, 'and stays selected');
  release();
  // The first group is refused once more, for its question; the second lands.
  await onDisk(ids[1], 'human');
  assert.deepEqual(sent.map((m) => m.ids), [[ids[0]], [ids[1]]]);
  await dialog().getByText('group note').waitFor();
  assert.equal(await button('Retry').count(), 0);
});

test('signoff to done is accept', async () => {
  const id = ticket('accept me', 'signoff');
  await drag(id, 'done');
  await onDisk(id, 'done');
  await inLane(id, 'done');
  assert.equal(await dialog().count(), 0);
});

const actions = () => page.getByRole('region', { name: 'Actions' });
const act = (name: string) => actions().getByRole('button', { name, exact: true });

// The ticket's panel, open on its Accept button.
async function onAccept(title: string) {
  const id = ticket(title, 'signoff');
  await inLane(id, 'signoff');
  await card(id).locator('.handle').click();
  const accept = act('Accept');
  await accept.waitFor();
  return { id, accept };
}

test('Accept in the panel moves a ticket still in signoff to done', async () => {
  const { id, accept } = await onAccept('accept in the panel');
  await accept.click();
  await onDisk(id, 'done');
  await inLane(id, 'done');
});

test('Accept after another session sent the ticket back is refused beside the button', async () => {
  const { id, accept } = await onAccept('sent back under Accept');
  // The request is on its way while the panel shows signoff; the CLI is first.
  await page.route('**/tickets/*/move', async (r) => {
    jaira('move', id, '--to', 'in-progress');
    await r.continue();
  });
  await accept.click();
  await actions().getByRole('alert').getByText('it is in in-progress now, not signoff').waitFor();
  assert.equal(show(id).status, 'in-progress');
});

const refused = (n: number) => until(async () => (await actions().getByRole('alert').filter({ hasText: 'you have unsaved text' }).count()) === n, `${n} refusals for unsaved text`);
const onBoard = (id: string) => readdirSync(join(repo, '.jaira', 'tickets')).some((f) => f.startsWith(id));

test('with unsent text Accept, Reject, File away and Archive stop; without it they go through', async () => {
  const { id, accept } = await onAccept('unsent note');
  const note = panel().getByLabel('New note');
  const reason = panel().getByLabel('Reason to reject');
  await note.fill('not sent yet');
  await accept.click();
  await refused(1);
  await act('Archive').click();
  await refused(2);
  await reason.fill('duplicate');
  await act('Reject').click();
  await refused(3);
  assert.equal(show(id).status, 'signoff');
  assert.ok(onBoard(id));
  await reason.fill('');
  await note.fill('');
  await accept.click();
  await onDisk(id, 'done');
  await note.fill('still not sent');
  await act('File away').click();
  await refused(2); // Archive's, from before, and now this one
  assert.ok(onBoard(id));
  await note.fill('');
  await act('File away').click();
  await until(() => !onBoard(id), 'not filed away');
});

test('Reject and Archive go through when the only text is the reason Reject sends', async () => {
  for (const [title, press] of [['rejected', 'Reject'], ['archived', 'Archive']]) {
    const id = ticket(title);
    await inLane(id, 'todo');
    await card(id).locator('.handle').click();
    await panel().getByRole('article', { name: title }).waitFor();
    if (press === 'Reject') await panel().getByLabel('Reason to reject').fill('duplicate');
    await act(press).click();
    await until(() => !onBoard(id), `${press} did not take it off the board`);
  }
});

test('the save a press starts is waited for: it lands and Accept goes on, or it is refused and Accept stops', async () => {
  const bad = await onAccept('save refused');
  await page.route('**/tickets/*', (r) =>
    r.request().method() === 'PATCH' ? r.fulfill({ status: 500, json: { error: 'disk full' } }) : r.continue());
  await panel().getByLabel('Goal', { exact: true }).fill('lost if accepted');
  // From inside the box: the press is what saves it.
  await bad.accept.click();
  await refused(1);
  assert.equal(show(bad.id).status, 'signoff');
  assert.equal(await panel().getByLabel('Goal', { exact: true }).inputValue(), 'lost if accepted');
  await page.unrouteAll();
  const good = await onAccept('save lands');
  await panel().getByLabel('Goal', { exact: true }).fill('kept');
  await good.accept.click();
  await onDisk(good.id, 'done');
  assert.equal(show(good.id).goal, 'kept');
});

test('Ctrl-clicked cards move together with a count; one refusal does not block the rest', async () => {
  const ids = [ticket('bulk one'), ticket('bulk two'), ticket('bulk three')];
  jaira('set', ids[2], 'question=already asked');
  for (const id of ids) await pick(id);
  assert.equal(await picked().count(), 3);
  await page.evaluate(() => {
    new MutationObserver((list) => {
      for (const n of list.flatMap((m) => [...m.addedNodes])) {
        if ((n as Element).className === 'drag-image') (window as { badge?: string }).badge = (n as Element).querySelector('b')?.textContent ?? '';
      }
    }).observe(document.body, { childList: true });
  });
  await drag(ids[0], 'human');
  await onDisk(ids[2], 'human');
  assert.equal(await page.evaluate(() => (window as { badge?: string }).badge), '3');
  await dialog().getByText('bulk one').waitFor();
  assert.equal(await dialog().getByText('refused', { exact: true }).count(), 2);
  assert.equal(await dialog().getByText('moved', { exact: true }).count(), 1);
  assert.equal(show(ids[0]).status, 'todo');
  await inLane(ids[0], 'todo');
  await dialog().getByLabel('Question').fill('for both');
  await button('Retry').click();
  await onDisk(ids[0], 'human');
  await onDisk(ids[1], 'human');
  assert.equal(show(ids[2]).question, 'already asked');
});

test('Shift picks a range, Esc clears, and a card gone from the board is not moved', async () => {
  const gone = ticket('will be archived', 'in-progress');
  const stays = ticket('stays picked', 'in-progress');
  await pick(gone);
  await card(stays).click({ modifiers: ['Shift'] });
  assert.equal(await picked().count(), 2);
  await page.keyboard.press('Escape');
  assert.equal(await picked().count(), 0);
  await pick(gone);
  await pick(stays);
  jaira('archive', gone);
  await card(gone).waitFor({ state: 'detached' });
  await drag(stays, 'backlog');
  await onDisk(stays, 'backlog');
  assert.deepEqual(sent.map((s) => s.ids), [[stays]]);
});

test('m opens the lane picker and moves the focused card', async () => {
  const id = ticket('by keyboard');
  await inLane(id, 'todo');
  await card(id).getByRole('button').focus();
  await page.keyboard.press('m');
  await picker().waitFor();
  assert.equal(await picker().evaluate((d) => getComputedStyle(d).borderTopLeftRadius), '10px', 'the shared dialog frame');
  assert.equal(await page.evaluate(() => document.activeElement?.getAttribute('aria-current')), 'true');
  await page.keyboard.press('k'); // todo is preselected; two up is backlog
  await page.keyboard.press('ArrowUp');
  await page.keyboard.press('Enter');
  await onDisk(id, 'backlog');
  await picker().waitFor({ state: 'detached' });
});

test('a link with a filter and no repository opens the first one with that filter', async () => {
  const [tagged, plain] = [ticket('linked tag'), ticket('linked plain')];
  jaira('tag', tagged, 'linked');
  await page.goto(`${url}#/?q=tag:linked`);
  await page.reload();
  await until(() => /#\/[^/?]+\/board/.test(page.url()), 'no repository was picked');
  await card(tagged).waitFor();
  assert.match(decodeURIComponent(page.url()), /q=tag:linked/);
  assert.equal(await card(plain).count(), 0);
});

test('a click anywhere on a card opens it, and so does Enter on its title', async () => {
  const id = ticket('open me');
  await inLane(id, 'todo');
  await card(id).locator('.handle').click();
  await until(() => page.url().includes(id), 'a click did not open the card');
  await page.goto(url);
  await page.reload();
  await card(id).getByRole('button').press('Enter');
  await until(() => page.url().includes(id), 'Enter did not open the card');
});

const panel = () => page.locator('aside.panel');

test('with the panel open: a picking click does not open, a plain click does, Esc closes before it clears', async () => {
  const ids = [ticket('beside one'), ticket('beside two'), ticket('beside three')];
  for (const id of ids) await inLane(id, 'todo');
  await pick(ids[0]);
  // Meta first: the lane's order among these three varies, and Shift only adds.
  await card(ids[1]).click({ modifiers: ['Meta'] });
  // The range takes whatever lies between: by the second a ticket was written, another may.
  const order = await lane('todo').locator('li[data-card]:not([inert])').evaluateAll((l) => l.map((li) => li.getAttribute('data-card')!));
  const [from, to] = [order.indexOf(ids[1]), order.indexOf(ids[2])].sort((x, y) => x - y);
  await card(ids[2]).click({ modifiers: ['Shift'] });
  assert.equal(await panel().count(), 0, 'a picking click opens no panel');
  const all = new Set([...ids, ...order.slice(from, to + 1)]).size;
  assert.equal(await picked().count(), all);
  await card(ids[0]).locator('.handle').click();
  await panel().waitFor();
  // Loaded with the ticket in the address, the panel is on the page before the board.
  await page.reload();
  for (const id of ids) await inLane(id, 'todo');
  await pick(ids[1]);
  await page.keyboard.press('Escape');
  await panel().waitFor({ state: 'detached' });
  assert.equal(await picked().count(), 1, 'the first Esc only closes');
  await page.keyboard.press('Escape');
  assert.equal(await picked().count(), 0);
});

test('m with the panel open moves the picked cards, else the open ticket', async () => {
  const ids = [ticket('focused one'), ticket('open one'), ticket('picked one')];
  for (const id of ids) await inLane(id, 'todo');
  const toBacklog = async () => {
    await page.keyboard.press('m');
    await picker().getByRole('button', { name: 'Backlog', exact: true }).click();
    await picker().waitFor({ state: 'detached' });
  };
  await card(ids[1]).locator('.handle').click();
  await panel().waitFor();
  await card(ids[0]).getByRole('button').focus(); // left behind, as after j or k
  await toBacklog();
  await onDisk(ids[1], 'backlog');
  assert.equal(show(ids[0]).status, 'todo');
  await pick(ids[2]);
  await toBacklog();
  await onDisk(ids[2], 'backlog');
  assert.equal(show(ids[0]).status, 'todo');
});

test('the wide panel covers the board, yet m, the picker and the refusal dialog work over it', async () => {
  const id = ticket('under the wide panel');
  await inLane(id, 'todo');
  await card(id).locator('.handle').click();
  await panel().waitFor();
  const wide = panel().getByRole('button', { name: 'Wide panel' });
  await wide.click();
  await page.locator('.main.covered').waitFor({ state: 'attached' });
  // The covered board takes no click and no focus and adds no scrollbar.
  assert.deepEqual(await page.evaluate(() => {
    const main = document.querySelector<HTMLElement>('.main.covered')!;
    const stray = [...main.querySelectorAll<HTMLElement>('button, input, [tabindex]')].filter((el) => {
      el.focus();
      const box = el.getBoundingClientRect();
      const hit = document.elementFromPoint(box.x + box.width / 2, box.y + box.height / 2);
      return document.activeElement === el || (!!hit && main.contains(hit));
    });
    const d = document.documentElement;
    return { stray: stray.length, scrolls: d.scrollWidth > d.clientWidth || d.scrollHeight > d.clientHeight };
  }), { stray: 0, scrolls: false });
  const full = (await panel().boundingBox())!.width;
  await page.keyboard.press('m');
  await picker().waitFor();
  await picker().getByRole('button', { name: 'Done', exact: true }).click();
  const refusal = page.getByRole('dialog', { name: 'Move to done' });
  await refusal.waitFor();
  await page.keyboard.press('Escape');
  await refusal.waitFor({ state: 'detached' });
  assert.equal((await panel().boundingBox())!.width, full, 'the panel is still wide');
  await wide.click(); // the next test gets the narrow panel back
});

test('text, a file or an epic-page ticket is no drop; an unknown lane is no target', async () => {
  const id = ticket('foreign drops');
  const odd = ticket('in a lane nobody has');
  writeFileSync(file(odd), readFileSync(file(odd), 'utf8').replace(/^status: .*$/m, 'status: nowhere'));
  await lane('nowhere').waitFor();
  const taken = await page.evaluate(() => {
    const kinds = [
      (d: DataTransfer) => d.setData('text/plain', 'x'),
      (d: DataTransfer) => d.items.add(new File(['x'], 'x.txt')),
      (d: DataTransfer) => d.setData('application/x-jaira-ticket', '{"id":"x"}'),
    ];
    return kinds.map((fill) => {
      const dataTransfer = new DataTransfer();
      fill(dataTransfer);
      const target = document.querySelector('section[data-lane="backlog"]')!;
      const init = { bubbles: true, cancelable: true, dataTransfer };
      const over = !target.dispatchEvent(new DragEvent('dragover', init));
      const drop = !target.dispatchEvent(new DragEvent('drop', init));
      return over || drop;
    });
  });
  assert.deepEqual(taken, [false, false, false]);
  await drag(id, 'nowhere');
  await page.waitForTimeout(500);
  assert.equal(sent.length, 0);
});

test('a filed card cannot be dragged or picked', async () => {
  const id = ticket('filed away', 'signoff');
  await drag(id, 'done');
  await onDisk(id, 'done');
  jaira('logbook', id);
  const filed = lane('done').locator('li', { hasText: 'filed away' });
  await card(id).waitFor({ state: 'detached' });
  assert.equal(await filed.getAttribute('draggable'), 'false');
  await filed.click({ modifiers: ['Control'] });
  assert.equal(await picked().count(), 0);
});

test('a write during a drag shows only after it, and the refresh resumes', async () => {
  const id = ticket('held');
  const other = ticket('written meanwhile');
  await inLane(other, 'todo');
  await hold(id, 'backlog');
  jaira('move', other, '--to', 'backlog');
  await page.waitForTimeout(2500);
  assert.equal(await lane('todo').locator(`li[data-card="${other}"]`).count(), 1, 'refresh is held');
  await page.keyboard.press('Escape');
  await page.mouse.up();
  await inLane(other, 'backlog');
});

test('the board leaving the page mid-drag does not leave the refresh held', async () => {
  const id = ticket('leaves');
  const other = ticket('seen after');
  await inLane(other, 'todo');
  await hold(id, 'backlog');
  await page.evaluate(() => (location.hash = location.hash.replace('/board', '/settings')));
  await page.locator('section.lane').first().waitFor({ state: 'detached' });
  await page.mouse.up();
  jaira('move', other, '--to', 'backlog');
  await page.evaluate(() => (location.hash = location.hash.replace('/settings', '/board')));
  await inLane(other, 'backlog');
});

const answer = (body: unknown) => page.route('**/tickets/move', (r) => r.fulfill({ json: body }));

test('a network error puts the card back and says why', async () => {
  const id = ticket('offline');
  await page.route('**/tickets/move', (r) => r.abort());
  await drag(id, 'backlog');
  await dialog().getByRole('alert').first().waitFor();
  await inLane(id, 'todo');
});

for (const status of [404, 409]) {
  test(`a ${status} for one ticket puts it back with the message`, async () => {
    const id = ticket(`answers ${status}`);
    await answer({ results: [{ id, moved: false, status, error: `no go ${status}` }] });
    await drag(id, 'backlog');
    await dialog().getByText(`no go ${status}`).waitFor();
    await inLane(id, 'todo');
  });
}

test('trim_error and push_error of a landed move are shown', async () => {
  const id = ticket('landed with remarks');
  await answer({ results: [{ id, moved: true, trim_error: 'could not trim' }], push_error: 'remote is away' });
  await drag(id, 'backlog');
  await dialog().getByText('could not trim').waitFor();
  await dialog().getByText('remote is away', { exact: false }).waitFor();
});

test('a milestone write that was not queued stays in the panel until dismissed', async () => {
  const id = ticket('unqueued');
  jaira('milestone', 'create', 'round');
  await page.reload();
  const round = milestoneId('round');
  await page.route('**/tickets/*/milestones', async (r) => {
    const response = await r.fetch();
    const text = 'could not be queued';
    await r.fulfill({ response, json: { ...(await response.json()), push_error: text, not_queued: text, unqueued: { [round]: text } } });
  });
  await card(id).locator('.handle').click();
  await panel().getByRole('button', { name: 'Change milestones' }).click();
  await panel().getByRole('checkbox', { name: 'round' }).click();
  const warning = panel().getByRole('status').filter({ hasText: 'could not be queued' });
  await warning.waitFor();
  await page.keyboard.press('Escape'); // closes the picker
  await panel().getByRole('textbox', { name: 'New note' }).fill('another write');
  await panel().getByRole('button', { name: 'Add note' }).click();
  await panel().getByRole('listitem').filter({ hasText: 'another write' }).waitFor();
  assert.equal(await warning.count(), 1, 'once, and still there');
  assert.equal(await panel().getByText('not pushed yet').count(), 0);
  await warning.getByRole('button', { name: 'Dismiss' }).click();
  await warning.waitFor({ state: 'detached' });
});

// The board here has no remote, so no answer of it names a queued ticket. This
// adds what a board with a remote answers for a write that was queued.
const remote = (id: string) =>
  page.route('**/tickets/**', async (r) => {
    if (r.request().method() === 'GET') return r.fallback();
    const response = await r.fetch();
    await r.fulfill({ response, json: { ...(await response.json()), queued: [id] } });
  });
// A ticket write that is saved and could not be queued, as the panel shows it.
const unqueued = () => panel().getByRole('status').filter({ hasText: 'could not be queued' });
const open = async (id: string) => {
  await page.reload();
  await card(id).locator('.handle').click();
};
const titled = (title: string) => (JSON.parse(jaira('list', '--json')).tickets as { title: string }[]).filter((t) => t.title === title).length;

test('a note that was saved but not queued is written once and warned about until queued or dismissed', async () => {
  const id = ticket('held note');
  // Epics live on a remote's refs and this board has none: its answers are made up.
  await open(id);
  await page.route(/\/epics(\/held-epic\/tickets)?$/, (r) =>
    r.fulfill({ json: r.request().method() === 'GET' ? [{ name: 'held-epic', title: '', description: '', tickets: [], closed: false }] : {} }));
  await unqueue('note', /\/notes$/, '', 'POST');
  const box = panel().getByRole('textbox', { name: 'New note' });
  const add = panel().getByRole('button', { name: 'Add note' });
  const note = async (text: string) => {
    await box.fill(text);
    await add.click();
    await panel().getByRole('listitem').filter({ hasText: text }).waitFor();
  };
  await box.fill('only once');
  await add.dblclick();
  await unqueued().waitFor();
  await page.waitForTimeout(500);
  assert.equal(await box.inputValue(), '');
  assert.equal(readFileSync(file(id), 'utf8').split('only once').length, 2);
  assert.equal(await unqueued().count(), 1);
  assert.equal(await panel().getByText('not pushed yet').count(), 0);
  const joined = page.waitForResponse((r) => r.url().endsWith('/epics/held-epic/tickets'));
  await panel().getByRole('button', { name: 'Change epics' }).click();
  await panel().getByRole('checkbox', { name: 'held-epic' }).click();
  await joined;
  await page.waitForTimeout(500);
  await page.keyboard.press('Escape'); // closes the picker
  assert.equal(await unqueued().count(), 1, 'an epic write is not the ticket\'s');
  await page.unrouteAll();
  jaira('archive', id);
  await panel().getByRole('button', { name: 'Restore' }).click();
  await until(() => onBoard(id), 'not restored');
  await page.waitForTimeout(500);
  assert.equal(await unqueued().count(), 1, 'a restore queues nothing');
  // An answer that names no queued ticket queued nothing: the warning stays.
  await note('nothing queued');
  assert.equal(await unqueued().count(), 1);
  await remote(id);
  await note('queued after all');
  await unqueued().waitFor({ state: 'detached' });
  await unqueue('note', /\/notes$/, '', 'POST');
  await note('lost again');
  await unqueued().getByRole('button', { name: 'Dismiss' }).click();
  await unqueued().waitFor({ state: 'detached' });
});

test('a delete that could not be queued leaves the panel open with the warning', async () => {
  const id = ticket('held delete');
  await open(id);
  // Not sent on: with the queueing failed the ticket is still on its ref, and shown.
  const text = 'delete could not be queued';
  await page.route('**/tickets/*', (r) =>
    r.request().method() === 'DELETE' ? r.fulfill({ json: { unqueued: { [id]: text }, not_queued: text, push_error: text } }) : r.fallback());
  await panel().getByRole('button', { name: 'Delete…' }).click();
  await panel().getByRole('textbox', { name: /to delete$/ }).fill(show(id).handle);
  await panel().getByRole('button', { name: 'Delete for good' }).click();
  await unqueued().waitFor();
  await page.waitForTimeout(500);
  assert.equal(await panel().getByRole('article', { name: 'held delete' }).count(), 1);
  await page.unrouteAll();
  await remote(id);
  await panel().getByRole('button', { name: 'Delete for good' }).click();
  await panel().waitFor({ state: 'detached' });
  assert.equal(onBoard(id), false);
});

test('the new ticket form and the panel after Save show a write that was not queued', async () => {
  await unqueue('form', /\/tickets\/[^/]+$/, '', 'PATCH');
  await lane('backlog').getByRole('button', { name: /^New ticket in/ }).click();
  await page.getByLabel('Title of the new ticket').fill('held form');
  await page.keyboard.press('Enter');
  await panel().getByLabel('Goal').fill('kept');
  await panel().getByRole('button', { name: 'Save', exact: true }).click();
  await panel().getByRole('article', { name: 'held form' }).waitFor();
  assert.equal(await unqueued().count(), 1);
});

test('a new ticket that could not be queued is made once, and its form says so', async () => {
  await unqueue('create', /\/tickets$/, '', 'POST');
  await lane('backlog').getByRole('button', { name: /^New ticket in/ }).click();
  await page.getByLabel('Title of the new ticket').fill('held create');
  await page.keyboard.press('Enter');
  await panel().getByRole('button', { name: 'Save', exact: true }).waitFor();
  await unqueued().waitFor();
  await page.waitForTimeout(500);
  assert.equal(await page.getByLabel('Title of the new ticket').count(), 0);
  assert.equal(titled('held create'), 1);
});

// The + of a lane, a title, Enter: the new ticket's form is open. Answers its id.
async function newTicket(title: string): Promise<string> {
  await lane('todo').getByRole('button', { name: /^New ticket in/ }).click();
  await page.getByLabel('Title of the new ticket').fill(title);
  const made = page.waitForResponse((r) => r.request().method() === 'POST' && r.url().endsWith('/tickets'));
  await page.keyboard.press('Enter');
  const { id } = await (await made).json();
  await panel().getByLabel('Goal').waitFor();
  return id;
}
const formButton = (name: string) => panel().getByRole('button', { name, exact: true });

test('a deleted new ticket: the form says so and keeps the text, Discard frees the next one', async (t) => {
  const id = await newTicket('deleted elsewhere');
  const goal = panel().getByLabel('Goal');
  await goal.fill('mine');
  jaira('set', id, 'goal=theirs');
  await formButton('Save').click();
  await panel().getByText('changed elsewhere').waitFor();
  assert.equal(await formButton('Discard').count(), 0);
  jaira('delete', id, '--force');
  await page.waitForTimeout(1100); // a press sooner than the conflict can be read is ignored
  await formButton('Save').click();
  await panel().getByText('the ticket was deleted elsewhere').waitFor();
  assert.equal(await goal.inputValue(), 'mine');

  await lane('todo').getByRole('button', { name: /^New ticket in/ }).click();
  const box = page.getByLabel('Title of the new ticket');
  await box.fill('the next one');
  await box.press('Enter');
  await page.getByRole('alert').filter({ hasText: 'The ticket before this one is not saved yet' }).filter({ hasText: 'deleted elsewhere' }).first().waitFor();

  const after: string[] = [];
  const note = (r: { url(): string }) => void (r.url().includes(id) && after.push(r.url()));
  t.after(() => void page.off('request', note));
  page.on('request', note);
  await formButton('Discard').click();
  await panel().waitFor({ state: 'detached' });
  await box.press('Enter');
  await panel().getByRole('heading', { name: 'the next one' }).waitFor();
  assert.equal(titled('the next one'), 1);
  await card(id).waitFor({ state: 'detached' });
  assert.equal(await page.getByRole('button', { name: 'Undo' }).count(), 0);
  assert.deepEqual(after, []);
});

const offBoard: [string, (id: string) => void][] = [
  ['archived', (id) => jaira('archive', id)],
  ['filed in the logbook', (id) => (jaira('move', id, '--to', 'done', '--force'), jaira('logbook', id))],
  ['rejected', (id) => jaira('reject', id, '--why', 'no', '--force')],
];
for (const [how, off] of offBoard)
  test(`a new ticket ${how} elsewhere: off the board, Discard; restored, Save saves`, async () => {
    for (const restored of [true, false]) {
      const id = await newTicket(`${how} ${restored}`);
      await panel().getByLabel('Goal').fill('mine');
      off(id);
      await formButton('Save').click();
      await panel().getByText('the ticket is off the board').waitFor();
      assert.equal(await panel().getByText('deleted elsewhere').count(), 0);
      assert.equal(await panel().getByLabel('Goal').inputValue(), 'mine');
      if (restored) {
        jaira('restore', show(id).filed_away);
        await formButton('Save').click();
        await panel().getByRole('article').waitFor();
        assert.equal(show(id).goal, 'mine');
      } else {
        await formButton('Discard').click();
        await panel().waitFor({ state: 'detached' });
        await newTicket(`after ${how}`);
      }
    }
  });

// The rejection lands on the ticket's ref: the file here stays where it is, and
// the read says filed_away "" and names the rejection.
test('a new ticket a teammate rejected in another clone: off the board, nothing is written', async (t) => {
  const bare = join(root, 'team.git');
  const clone = join(root, 'teammate');
  run('git', 'init', '-q', '--bare', bare);
  run('git', 'remote', 'add', 'origin', bare);
  t.after(() => run('git', 'remote', 'remove', 'origin'));
  run('git', 'push', '-q', 'origin', 'HEAD');
  run('git', 'clone', '-q', bare, clone);
  // Their own HOME: a shared one would put the clone on the page's project list.
  const home = join(root, 'teammate-home');
  mkdirSync(home);
  const theirs = { ...env, HOME: home, JAIRA_HOME: join(home, '.jaira') };
  const there = (cmd: string, ...args: string[]) => execFileSync(cmd, args, { cwd: clone, env: theirs, stdio: ['ignore', 'pipe', 'pipe'] });
  there('git', 'config', 'user.name', 'mate');
  there('git', 'config', 'user.email', 'mate@example.invalid');
  there(bin, 'init');
  // A server of its own: it has the remote from the start.
  const [own, at] = await serve();
  t.after(() => own.kill());
  await page.goto(at);
  const id = await newTicket('rejected by a teammate');
  t.after(() => rmSync(file(id), { force: true }));
  await panel().getByLabel('Goal').fill('mine');
  there(bin, 'reject', id, '--why', 'no', '--force');
  jaira('fetch');
  const written: string[] = [];
  const note = (r: { url(): string; method(): string }) => void (r.url().includes(id) && r.method() !== 'GET' && written.push(r.url()));
  t.after(() => void page.off('request', note));
  page.on('request', note);
  for (const pulled of [false, true]) {
    if (pulled) jaira('pull', id);
    await formButton('Save').click();
    await panel().getByText('the ticket is off the board').waitFor();
    assert.equal(await panel().getByLabel('Goal').inputValue(), 'mine');
  }
  assert.deepEqual(written, []);
  await formButton('Discard').click();
  await panel().waitFor({ state: 'detached' });
  await newTicket('after the rejection');
});

// The file is there and cannot be read: the server answers 404 for it too.
test('a new ticket whose file cannot be read: not deleted, no Discard, saves once repaired', async () => {
  for (const [how, broken] of [
    ['conflict markers', (text: string) => text.replace(/^---\n/, '---\n<<<<<<< HEAD\nstatus: todo\n=======\nstatus: done\n>>>>>>> theirs\n')],
    ['emptied', () => ''],
  ] as const) {
    const id = await newTicket(`unreadable ${how}`);
    await panel().getByLabel('Goal').fill('mine');
    const path = file(id);
    const text = readFileSync(path, 'utf8');
    writeFileSync(path, broken(text));
    await formButton('Save').click();
    await panel().getByRole('alert').filter({ hasText: `${id}-` }).waitFor();
    assert.equal(await panel().getByText('deleted elsewhere').count(), 0, how);
    assert.equal(await formButton('Discard').count(), 0, how);
    assert.equal(await panel().getByLabel('Goal').inputValue(), 'mine', how);
    writeFileSync(path, text);
    await formButton('Save').click();
    await panel().getByRole('article').waitFor();
    assert.equal(show(id).goal, 'mine', how);
  }
});

test('a 500, a lost connection or an unknown repository: no Discard, the text stays and saves later', async () => {
  const id = await newTicket('flaky server');
  const goal = panel().getByLabel('Goal');
  await goal.fill('mine');
  const reads = (answer: (r: Route) => Promise<void>) =>
    page.route(/\/tickets\/[^/]+$/, (r) => (r.request().method() === 'GET' ? answer(r) : r.fallback()));
  const fails: [string, () => Promise<unknown>][] = [
    ['boom', () => reads((r) => r.fulfill({ status: 500, json: { error: 'boom' } }))],
    ['Failed to fetch|NetworkError', () => reads((r) => r.abort())],
    ['no repository here', async () => {
      await reads((r) => r.fulfill({ status: 404, json: { error: 'no repository here' } }));
      await page.route(/\/api\/repos\/[^/]+\/board/, (r) => r.fulfill({ status: 404, json: { error: 'no repository here' } }));
    }],
  ];
  for (const [says, fail] of fails) {
    await page.unrouteAll();
    await fail();
    await formButton('Save').click();
    await panel().getByText(new RegExp(says)).waitFor();
    assert.equal(await goal.inputValue(), 'mine', says);
    assert.equal(await formButton('Discard').count(), 0, says);
  }
  await page.unrouteAll();
  await formButton('Save').click();
  await panel().getByRole('article').waitFor();
  assert.equal(show(id).goal, 'mine');
});

test('a follow-up that could not be queued is made once and opens with the warning', async () => {
  const id = ticket('held source', 'signoff');
  await open(id);
  await unqueue('follow', /\/tickets$/, '', 'POST');
  await panel().getByRole('button', { name: 'Raise follow-up' }).click();
  const title = await panel().getByRole('form', { name: 'Follow-up' }).getByRole('textbox').first().inputValue();
  await panel().getByRole('button', { name: 'Save follow-up' }).click();
  await panel().getByRole('article', { name: title }).waitFor();
  await unqueued().waitFor();
  assert.equal(titled(title), 1);
});

test('a move that could not be queued says moved and the warning in the dialog', async () => {
  const id = ticket('held move');
  await page.route('**/tickets/move', async (r) => {
    const response = await r.fetch();
    const json = await response.json();
    const text = 'move could not be queued';
    json.results[0] = lost(json.results[0], text);
    await r.fulfill({ response, json: { ...json, queued: [], unqueued: { [id]: text }, not_queued: text, push_error: text } });
  });
  await inLane(id, 'todo');
  await drag(id, 'backlog');
  await dialog().getByRole('status').filter({ hasText: 'move could not be queued' }).waitFor();
  assert.equal(await dialog().getByText('moved', { exact: true }).count(), 1);
  assert.equal(await dialog().getByText('Not pushed yet').count(), 0);
});

test('a card in flight stays put, cannot be dragged, and no older answer moves it back', async () => {
  const id = ticket('slow');
  const other = ticket('noise');
  await inLane(other, 'todo'); // arriving mid-drag, it pushes 'slow' from under the mouse
  const release = await stall();
  await drag(id, 'backlog');
  await inLane(id, 'backlog');
  assert.equal(await card(id).getAttribute('draggable'), 'false');
  // A board answer from before the move: the card must stay where it was put.
  jaira('move', other, '--to', 'backlog');
  await inLane(other, 'backlog');
  assert.equal(await lane('backlog').locator(`li[data-card="${id}"]`).count(), 1);
  release();
  await onDisk(id, 'backlog');
  await inLane(id, 'backlog');
  assert.equal(await card(id).getAttribute('draggable'), 'true');
});

test('a landed card does not jump back when the board answers late', async () => {
  const id = ticket('late board');
  await inLane(id, 'todo');
  await page.route('**/board?**', async (r) => {
    const response = await r.fetch();
    await new Promise((done) => setTimeout(done, 700));
    await r.fulfill({ response }).catch(() => {}); // the page may be gone
  });
  await drag(id, 'backlog');
  await inLane(id, 'backlog');
  const seen: (string | null)[] = [];
  for (let i = 0; i < 60; i++) {
    seen.push(await card(id).evaluate((li) => li.closest('section')!.getAttribute('data-lane')));
    await page.waitForTimeout(50);
  }
  assert.deepEqual([...new Set(seen)], ['backlog']);
});

const elsewhere = (id: string, l: string) => dialog().getByText(`it is in ${l} now`).waitFor().then(() => assert.equal(show(id).status, l));

test('a drag of a card another session moved meanwhile is refused, and the new lane shown', async () => {
  const ids = [ticket('taken away'), ticket('still mine')];
  for (const id of ids) await pick(id);
  await hold(ids[0], 'backlog');
  jaira('move', ids[0], '--to', 'in-progress');
  await page.mouse.up();
  await elsewhere(ids[0], 'in-progress');
  await inLane(ids[0], 'in-progress');
  await onDisk(ids[1], 'backlog');
  assert.equal(await button('Force (f)').count(), 0);
});

test('the lane picker moves from the lane shown when m was pressed', async () => {
  const id = ticket('moved under the picker');
  await inLane(id, 'todo');
  await card(id).getByRole('button').focus();
  await page.keyboard.press('m');
  await picker().waitFor();
  jaira('move', id, '--to', 'in-progress');
  await inLane(id, 'in-progress');
  await picker().getByRole('button', { name: 'Backlog', exact: true }).click();
  await elsewhere(id, 'in-progress');
});

test('Retry after another session moved the ticket writes nothing', async () => {
  const id = ticket('retried late');
  await drag(id, 'human');
  await dialog().getByLabel('Question').fill('too late?');
  jaira('move', id, '--to', 'in-progress');
  await button('Retry').click();
  await elsewhere(id, 'in-progress');
  assert.equal(show(id).question, '');
});

test('Force after another session moved the ticket does not undo that move', async () => {
  const id = ticket('forced late', 'in-progress');
  await drag(id, 'signoff');
  await button('Force (f)').click();
  jaira('move', id, '--to', 'backlog');
  await button('Yes, force').click();
  await elsewhere(id, 'backlog');
});

test('a second drag before the board has caught up is not refused by the first', async () => {
  const id = ticket('twice');
  await inLane(id, 'todo');
  let let_go = () => {};
  const gate = new Promise<void>((r) => (let_go = r));
  await page.route('**/board?**', async (r) => {
    await gate;
    await r.continue().catch(() => {});
  });
  await drag(id, 'backlog');
  await onDisk(id, 'backlog');
  await until(() => sent.length === 1, 'the first move');
  await page.locator(`section[data-lane="backlog"] li[data-card="${id}"][draggable="true"]`).waitFor();
  await card(id).hover();
  await page.mouse.down();
  await lane('todo').hover();
  await lane('todo').hover();
  await page.mouse.up();
  await onDisk(id, 'todo');
  let_go();
  assert.equal(await dialog().count(), 0);
});

test('a refusal that arrives after a board switch is still shown, with nothing to act on', async (t) => {
  boardTwo(t);
  const id = ticket('answered elsewhere');
  await page.reload();
  const release = await stall();
  await drag(id, 'human');
  const onTwo = page.waitForResponse((r) => r.url().includes('/board?board=two'));
  await page.evaluate(() => (location.hash += '?board=two'));
  assert.equal((await onTwo).status(), 200);
  release();
  await dialog().getByText('answered elsewhere').waitFor();
  await dialog().getByText('refused', { exact: true }).waitFor();
  assert.equal(await button('Retry').count() + (await button('Force (f)').count()), 0);
  assert.equal(await dialog().locator('textarea').count(), 0);
  await page.keyboard.press('f');
  assert.equal(await dialog().getByText(/This overrides/).count(), 0);
  await button('Close').click();
  await dialog().waitFor({ state: 'detached' });
  assert.equal(sent.length, 1);
});

test('a refusal left open across a board switch is not shown twice', async (t) => {
  boardTwo(t);
  const id = ticket('seen already');
  await page.reload();
  await drag(id, 'human');
  await dialog().getByLabel('Question').waitFor();
  await page.evaluate(() => (location.hash += '?board=two'));
  await dialog().waitFor({ state: 'detached' });
  await page.waitForTimeout(500);
  assert.equal(await dialog().count(), 0);
});

test('the Shift range starts at the last card picked, and only at a picked one', async () => {
  const ids = [ticket('range 1'), ticket('range 2'), ticket('range 3'), ticket('range 4')];
  for (const id of ids) await inLane(id, 'todo');
  const order = await lane('todo').locator('li[data-card]:not([inert])').evaluateAll((l) => l.map((li) => li.getAttribute('data-card')!));
  const shift = (id: string) => card(id).click({ modifiers: ['Shift'] });
  await shift(order[0]);
  await shift(order[3]);
  assert.equal(await picked().count(), 4);
  await page.keyboard.press('Escape');
  await pick(order[0]);
  await page.keyboard.press('Escape');
  await shift(order[3]);
  assert.equal(await picked().count(), 1);
});

test('typing in the panel fires no board key, and a move of that ticket keeps the text without saving over a newer one', async () => {
  const id = ticket('typed while moved');
  await inLane(id, 'todo');
  await card(id).locator('.handle').click();
  const goal = panel().getByLabel('Goal', { exact: true });
  await goal.click();
  await page.keyboard.press('End');
  await page.keyboard.type(' mf');
  assert.equal(await goal.inputValue(), 'g mf');
  assert.equal(await page.getByRole('dialog').count(), 0, 'm in a field opens no picker');
  await page.keyboard.press('Escape'); // the field's own: the old text back
  assert.equal(await goal.inputValue(), 'g');
  assert.equal(await panel().count(), 1, 'Esc in a field leaves the panel open');
  await goal.click();
  await page.keyboard.press('End');
  await page.keyboard.type(' typed');
  jaira('set', id, 'goal=newer');
  await drag(id, 'backlog'); // the mouse down leaves the field, which saves
  await onDisk(id, 'backlog');
  await inLane(id, 'backlog');
  await panel().getByRole('alert').getByText('Goal was changed elsewhere').waitFor();
  assert.equal(await goal.inputValue(), 'g typed');
  assert.equal(show(id).goal, 'newer');
  await panel().getByRole('button', { name: 'Write mine' }).click();
  await until(() => show(id).goal === 'g typed', 'the picked text was not written');
  assert.equal(show(id).status, 'backlog', 'the save keeps the move');
});

// With the filter, the title box and the key map beside the drag.
const filterBox = () => page.getByLabel('Filter tickets');
const filtered = async (q: string, gone: string) => {
  await filterBox().fill(q);
  await card(gone).waitFor({ state: 'detached' });
};
const current = () => page.evaluate(() => document.activeElement?.closest('li')?.getAttribute('data-card'));
const look = (id: string) => card(id).locator('.card').evaluate((c) => `${getComputedStyle(c).backgroundColor} ${getComputedStyle(c).outlineStyle}`);

test('m moves the current card: the one clicked or stepped to, not one picked before', async () => {
  const ids = [ticket('cursor one', 'in-progress'), ticket('cursor two', 'in-progress')];
  for (const id of ids) await inLane(id, 'in-progress');
  await card(ids[0]).locator('.handle').click();
  await panel().waitFor();
  await page.keyboard.press('Escape');
  await panel().waitFor({ state: 'detached' });
  assert.equal(await current(), ids[0]);
  await page.keyboard.press('j');
  if ((await current()) === ids[0]) await page.keyboard.press('k'); // it was the last one
  const at = (await current())!;
  assert.notEqual(at, ids[0]);
  const other = ids[0];
  await pick(other);
  assert.equal(await panel().count(), 0);
  assert.notEqual(await look(other), await look(at));
  await page.keyboard.press('Escape');
  assert.equal(await picked().count(), 0);
  await page.keyboard.press('m'); // the focus left the card, the cursor did not
  assert.equal(await picker().locator('h2').innerText(), `Move ${show(at).handle} ${show(at).title}`);
  await picker().getByRole('button', { name: 'Backlog', exact: true }).click();
  await onDisk(at, 'backlog');
  assert.equal(show(other).status, 'in-progress');
  await pick(at);
  await pick(other);
  await page.keyboard.press('m');
  const heading = picker().locator('h2');
  assert.equal(await heading.innerText(), 'Move 2 cards');
  assert.equal(await picker().getAttribute('aria-describedby'), await heading.getAttribute('id'));
});

test('Esc takes the picker, then the selection, then the filter; a card the filter hid is not moved', async () => {
  const hidden = ticket('zebra hidden');
  const seen = ticket('quokka seen');
  await inLane(hidden, 'todo');
  await pick(hidden);
  await pick(seen);
  await filtered('quokka', hidden);
  await filterBox().blur();
  await page.keyboard.press('m');
  await picker().waitFor();
  await page.keyboard.press('Escape');
  await picker().waitFor({ state: 'detached' });
  assert.equal(await picked().count(), 1);
  await drag(seen, 'backlog'); // lands under the filter
  await onDisk(seen, 'backlog');
  await inLane(seen, 'backlog');
  assert.deepEqual(sent.map((s) => s.ids), [[seen]]);
  await pick(seen);
  await page.keyboard.press('Escape');
  assert.equal(await picked().count(), 0);
  assert.equal(await filterBox().inputValue(), 'quokka');
  await drag(seen, 'human'); // snaps back under the filter
  await dialog().getByLabel('Question').waitFor();
  await inLane(seen, 'backlog');
  // Over the move dialog: no search, no picker, no filter.
  for (const key of ['Control+k', 'm', '/', 'j']) await page.keyboard.press(key);
  assert.equal(await page.getByRole('dialog').count(), 1);
  await page.keyboard.press('Escape');
  await dialog().waitFor({ state: 'detached' });
  assert.equal(await filterBox().inputValue(), 'quokka');
  await page.keyboard.press('Escape');
  await until(() => !page.url().includes('quokka'), 'Esc did not clear the filter');
  await card(hidden).waitFor();
  assert.equal(show(hidden).status, 'todo');
});

test('the + and the title box of a lane take a drop, and a card just created drags', async () => {
  const id = ticket('onto the box');
  await inLane(id, 'todo');
  const add = (l: string) => lane(l).getByRole('button', { name: /^New ticket in/ });
  const box = page.getByLabel('Title of the new ticket');
  const onto = async (over: ReturnType<typeof add>, to: string) => {
    await card(id).hover();
    await page.mouse.down();
    await over.hover();
    await over.hover();
    await page.mouse.up();
    await onDisk(id, to);
    await inLane(id, to);
  };
  await onto(add('backlog'), 'backlog');
  await add('in-progress').click();
  await onto(box, 'in-progress');
  await add('backlog').click();
  await box.fill('born just now');
  await page.keyboard.press('Enter');
  await panel().waitFor();
  const born = lane('backlog').locator('li[data-card]:not([inert])', { hasText: 'born just now' });
  const made = (await born.getAttribute('data-card'))!;
  await drag(made, 'todo'); // nothing but a title: the gate says so, force moves it
  await button('Force (f)').click();
  await button('Yes, force').click();
  await onDisk(made, 'todo');
  await inLane(made, 'todo');
  await panel().getByRole('button', { name: 'Close panel' }).click(); // leaves the form: a moved ticket is kept
  await panel().waitFor({ state: 'detached' });
  await page.waitForTimeout(500);
  assert.equal(show(made).status, 'todo');
});

const selected = (id: string) => card(id).locator('.card.selected').waitFor();
const address = (ref: string) => page.evaluate((r) => (location.hash = `${location.hash.split('?')[0]}?ticket=${r}`), ref);

test('a lowercase handle or an id prefix in the address highlights the card, and j steps from it', async () => {
  const ids = [ticket('addressed one', 'in-progress'), ticket('addressed two', 'in-progress')];
  for (const id of ids) await inLane(id, 'in-progress');
  const [from, next] = await lane('in-progress').locator('li[data-card]:not([inert])').evaluateAll((l) => l.map((li) => li.getAttribute('data-card')!));
  for (const ref of [show(from).handle.toLowerCase(), from.slice(0, -1)]) {
    await address(ref);
    await selected(from);
    await page.keyboard.press('j');
    await selected(next);
  }
  await address('01'); // every id starts so: ambiguous
  await panel().waitFor();
  await page.waitForTimeout(1000);
  assert.equal(await page.locator('.card.selected').count(), 0);
});

test('z and c are quiet with focus in the panel, and work from the board beside it', async () => {
  const id = ticket('keys beside the panel');
  await inLane(id, 'todo');
  await card(id).locator('.handle').click();
  await panel().waitFor();
  const view = () => page.evaluate(() => `${document.querySelectorAll('section.lane.thin').length} ${JSON.stringify(localStorage)}`);
  const before = await view();
  await panel().getByRole('button', { name: 'Wide panel' }).focus();
  for (const k of ['z', 'c']) await page.keyboard.press(k);
  await page.waitForTimeout(300);
  assert.equal(await view(), before);
  await card(id).getByRole('button').focus();
  for (const k of ['z', 'c']) {
    const was = await view();
    await page.keyboard.press(k);
    await until(async () => (await view()) !== was, `${k} changed nothing`);
    await page.keyboard.press(k); // back, for the tests after
  }
});

// A second repository, served beside the first and told apart by its chat
// model, and the first one's settings page to leave it from.
async function repoTwo() {
  const two = join(root, 'two');
  mkdirSync(join(two, '.jaira'), { recursive: true });
  for (const [cmd, ...args] of [['git', 'init', '-q'], [bin, 'init']]) execFileSync(cmd, args, { cwd: two, env, stdio: 'ignore' });
  writeFileSync(join(two, '.jaira', 'chat-model'), 'model-of-two\n');
  const key = await page.evaluate(async (root) => {
    const res = await fetch('/api/repos', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ root }) });
    return (await res.json()).key as string;
  }, two);
  // Not read off the address: after an earlier test the app comes back on repo two.
  const one = await page.evaluate(async (two) => ((await (await fetch('/api/repos')).json()) as { key: string }[]).find((r) => r.key !== two)!.key, key);
  const open = (k: string) => page.evaluate((k) => (location.hash = `#/${k}/settings`), k);
  await open(one);
  await page.locator('#set-days').waitFor();
  return { toTwo: () => open(key), toOne: () => open(one), one, two: key };
}

// Holds the next request of this kind until let go, and lets it through or refuses it.
async function holdBack(method: string, path: RegExp, refuse = false) {
  let open = () => {};
  const gate = new Promise<void>((r) => (open = r));
  await page.route((u) => path.test(u.pathname), async (r) => {
    if (r.request().method() !== method) return r.fallback();
    await gate;
    await (refuse ? r.fulfill({ status: 409, json: { error: 'refused' } }) : r.continue());
  });
  return async () => {
    const answered = page.waitForResponse((r) => r.request().method() === method && path.test(new URL(r.url()).pathname));
    open();
    await answered;
    await page.waitForTimeout(500);
  };
}

const settingsOf = (key: string) => page.evaluate(async (k) => (await fetch(`/api/repos/${k}/settings`)).json(), key);

// A settings write from another tab or the terminal. A default board names the
// version that is current then.
const patchElsewhere = (key: string, p: object) =>
  page.evaluate(async ([k, p]) => {
    const body = JSON.parse(p);
    if (body.default_board) body.default_board.version = (await (await fetch(`/api/repos/${k}/settings`)).json()).default_board.version;
    const res = await fetch(`/api/repos/${k}/settings`, { method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
    if (!res.ok) throw new Error(await res.text());
    return res.json();
  }, [key, JSON.stringify(p)]);

// The default board of a settings answer as a write sends it, the first lane flipped or not.
type Ticked = { id: string; name: string; on: boolean }[];
const boardOf = (db: { lanes: Ticked; options: Ticked }, flip = false) => ({
  lanes: db.lanes.filter((l, i) => l.on !== (flip && !i)).map((l) => l.id),
  options: db.options.filter((o) => o.on).map((o) => o.name),
});

// Saves the dispatch row, after which the page reads the settings again.
const flipDispatch = async () => {
  const dispatch = page.locator('#set-dispatch');
  await dispatch.selectOption((await dispatch.inputValue()) === 'worker' ? 'lanes' : 'worker');
};

test('a settings answer of a repo left behind is dropped, and the switch empties the page', async () => {
  const { toTwo, toOne } = await repoTwo();
  const days = page.locator('#set-days');
  const model = page.locator('#set-model');
  const box = page.locator('.boxes input').first();
  const saved = page.locator('p.saved');
  const before = [await days.inputValue(), await box.isChecked()] as const;

  const release = await holdBack('PATCH', /\/settings$/);
  await days.fill('7');
  await box.click();
  const reads = await holdBack('GET', /\/settings$/);
  await page.locator('#set-model').selectOption({ index: 1 });
  await toTwo();
  await days.waitFor({ state: 'detached' });
  assert.equal(await page.locator('.boxes input').count(), 0);
  await reads();
  await days.waitFor();
  await release();
  assert.deepEqual([await model.inputValue(), await saved.innerText()], ['model-of-two', '']);
  assert.deepEqual([await days.inputValue(), await box.isChecked()], before);

  // 'Saved' and a refusal of one repo are gone in the other.
  await toOne();
  await days.waitFor();
  await page.locator('#set-dispatch').selectOption('worker');
  await saved.getByText('Saved').waitFor();
  await days.fill('x');
  await days.press('Enter');
  await page.locator('#err-days').waitFor();
  await toTwo();
  await until(async () => (await days.count()) === 1 && (await model.inputValue()) === 'model-of-two', 'repo two never shown');
  assert.deepEqual([await saved.innerText(), await page.locator('#err-days').count(), await days.inputValue()], ['', 0, before[0]]);
});

test('a save, landed or refused, keeps typed days and unsaved ticks', async () => {
  await repoTwo();
  const days = page.locator('#set-days');
  const box = page.locator('.boxes input').first();
  const dispatch = page.locator('#set-dispatch');
  await days.fill('7');
  await box.click();
  const ticked = await box.isChecked();
  const kept = async () => assert.deepEqual([await days.inputValue(), await box.isChecked()], ['7', ticked]);

  await dispatch.selectOption((await dispatch.inputValue()) === 'worker' ? 'lanes' : 'worker');
  await page.locator('p.saved').getByText('Saved').waitFor();
  await page.waitForTimeout(500); // the read after the save
  await kept();

  await page.route('**/settings', (r) => (r.request().method() === 'PATCH' ? r.fulfill({ status: 400, json: { error: 'refused' } }) : r.continue()));
  await dispatch.selectOption((await dispatch.inputValue()) === 'worker' ? 'lanes' : 'worker');
  await page.getByRole('alert').getByText('refused').waitFor();
  await kept();
  await days.press('Enter'); // its own row refused
  await until(async () => (await page.getByRole('alert').getByText('refused').count()) === 2, 'days refusal not shown');
  await kept();
});

test('days and a box put back show what is saved elsewhere since', async () => {
  const { one } = await repoTwo();
  const days = page.locator('#set-days');
  const box = page.locator('.boxes input').first();
  const patch = (p: object) => patchElsewhere(one, p);
  const was = await patch({ logbook_days: 28 });
  await page.reload();
  await days.waitFor();
  const on = await box.isChecked();
  await days.fill('5');
  await days.fill('28');
  await box.click();
  await box.click();

  await patch({ logbook_days: 99, default_board: boardOf(was.default_board, true) });
  await flipDispatch();
  await until(async () => (await days.inputValue()) === '99', 'the days saved elsewhere are hidden');
  assert.equal(await box.isChecked(), !on);
  await patch({ default_board: boardOf(was.default_board) });
});

test('a valid number of days ends the error under it', async () => {
  const { one } = await repoTwo();
  await page.reload();
  const days = page.locator('#set-days');
  await days.waitFor();
  const saved = String((await settingsOf(one)).logbook_days);
  const error = page.locator('#err-days');
  const state = async () => [await error.count(), await days.getAttribute('aria-invalid')];
  const refuse = async () => {
    await days.fill('abc');
    await days.press('Enter');
    await error.waitFor();
    assert.deepEqual(await state(), [1, 'true']);
  };
  await refuse();
  for (const v of ['ab', '', '-1', '1.5', '10000']) {
    await days.fill(v);
    assert.deepEqual(await state(), [1, 'true'], `'${v}' ended the error`);
  }
  for (const v of [saved, '0', '9999', ' 7 ']) {
    await refuse();
    await days.fill(v);
    assert.deepEqual(await state(), [0, 'false'], `'${v}' kept the error`);
    assert.equal(await page.getByRole('button', { name: 'Save', exact: true }).first().isDisabled(), v === saved);
  }
});

test('a save whose answer is lost keeps the value and the tick put back meanwhile', async () => {
  const { one } = await repoTwo();
  const days = page.locator('#set-days');
  const box = page.locator('.boxes input').first();
  const was = await patchElsewhere(one, { logbook_days: 28 });
  await page.reload();
  await days.waitFor();
  const on = await box.isChecked();

  // The write lands; the answer breaks off once the value is typed back.
  const lose = async (save: () => Promise<void>, back: () => Promise<void>) => {
    let open = () => {};
    const gate = new Promise<void>((r) => (open = r));
    await page.route('**/settings', async (r) => {
      if (r.request().method() !== 'PATCH') return r.continue();
      await r.fetch();
      await gate;
      await r.abort();
    });
    await save();
    await back();
    open();
    await page.getByRole('alert').waitFor();
    await page.waitForTimeout(500); // the read after the save
    await page.unrouteAll();
  };

  await days.fill('5');
  await lose(() => days.press('Enter'), () => days.fill('28'));
  assert.equal(await days.inputValue(), '28');
  await box.click();
  await lose(() => press('Save default board'), () => box.click());
  assert.equal(await box.isChecked(), on);
  await patchElsewhere(one, { logbook_days: was.logbook_days, default_board: boardOf(was.default_board) });
});

test('a typed value and a tick the server comes to hold hide nothing saved later', async () => {
  const { one } = await repoTwo();
  const days = page.locator('#set-days');
  const box = page.locator('.boxes input').first();
  const was = await patchElsewhere(one, { logbook_days: 28 });
  await page.reload();
  await days.waitFor();
  const on = await box.isChecked();
  await days.fill('99');
  await box.click();

  await patchElsewhere(one, { logbook_days: 99, default_board: boardOf(was.default_board, true) });
  await flipDispatch();
  await page.locator('p.saved').getByText('Saved').waitFor();
  await page.waitForTimeout(500);
  await patchElsewhere(one, { logbook_days: 14, default_board: boardOf(was.default_board) });
  await flipDispatch();
  await until(async () => (await days.inputValue()) === '14', 'the days saved later are hidden');
  assert.equal(await box.isChecked(), on);
  await patchElsewhere(one, { logbook_days: was.logbook_days });
});

test('a value typed back while a save of a left repo is out hides nothing saved later', async () => {
  const { one, toTwo } = await repoTwo();
  const days = page.locator('#set-days');
  const was = await patchElsewhere(one, { logbook_days: 28 });
  await page.reload();
  await days.waitFor();

  const release = await holdBack('PATCH', /\/settings$/, true);
  await days.fill('5');
  await days.press('Enter');
  await toTwo();
  await until(async () => (await page.locator('#set-model').inputValue()) === 'model-of-two', 'repo two never shown');
  await days.fill('6');
  await days.fill('28');
  await release();
  await page.unrouteAll();
  await patchElsewhere(one, { logbook_days: 77 });
  await flipDispatch();
  await until(async () => (await days.inputValue()) === '77', 'the days saved later are hidden');
  await patchElsewhere(one, { logbook_days: was.logbook_days });
});

test('a default board changed elsewhere is not undone by a save here', async () => {
  const { one } = await repoTwo();
  await page.reload();
  await page.locator('#set-days').waitFor();
  const [first, second] = [page.locator('.boxes input').nth(0), page.locator('.boxes input').nth(1)];
  const was = await settingsOf(one);
  const lanesOn = async () => ((await settingsOf(one)).default_board.lanes as Ticked).slice(0, 2).map((l) => l.on);
  const [a, b] = await lanesOn();
  assert.deepEqual([await first.isChecked(), await second.isChecked()], [a, b]);

  await second.click();
  await patchElsewhere(one, { default_board: boardOf(was.default_board, true) });
  await press('Save default board');
  await page.getByRole('alert').getByText('changed since this page read it').waitFor();
  assert.deepEqual(await lanesOn(), [!a, b], 'the refused save wrote something');
  await until(async () => (await first.isChecked()) === !a, 'the change made elsewhere is not shown');
  assert.equal(await second.isChecked(), !b, 'the tick is gone');

  await press('Save default board');
  await page.locator('p.saved').getByText('Saved').waitFor();
  assert.deepEqual(await lanesOn(), [!a, !b]);
  await patchElsewhere(one, { default_board: boardOf(was.default_board) });
});

test('Save default board waits for its own answer', async () => {
  const { one } = await repoTwo();
  await page.reload();
  await page.locator('#set-days').waitFor();
  const was = await settingsOf(one);
  const save = page.getByRole('button', { name: 'Save default board' });

  const release = await holdBack('PATCH', /\/settings$/);
  await page.locator('.boxes input').nth(0).click();
  await save.click();
  await until(() => save.isDisabled(), 'the button takes a second press');
  await release();
  await page.unrouteAll();
  await page.locator('.boxes input').nth(1).click();
  await save.click();
  await page.locator('p.saved').getByText('Saved').waitFor();
  assert.equal(await page.getByRole('alert').count(), 0);
  await patchElsewhere(one, { default_board: boardOf(was.default_board) });
});

// A value of the select other than the ones named.
const otherValue = async (select: Locator, ...not: string[]) =>
  (await select.locator('option').evaluateAll((os) => os.map((o) => (o as HTMLOptionElement).value))).find((v) => !not.includes(v))!;

for (const [row, id] of [['agents per ticket', '#set-dispatch'], ['chat model', '#set-model'], ['notes language', '#set-lang']]) {
  test(`a refused ${row} goes back to the saved value`, async () => {
    await repoTwo();
    await page.reload();
    const select = page.locator(id);
    const alert = page.locator('.row', { has: select }).getByRole('alert');
    const was = await select.inputValue();
    await page.route('**/settings', (r) => (r.request().method() === 'PATCH' ? r.fulfill({ status: 409, json: { error: 'refused' } }) : r.continue()));
    await select.selectOption(await otherValue(select, was));
    await alert.getByText('refused').waitFor();
    await until(async () => (await select.inputValue()) === was, 'the refused value stays selected');
    await page.waitForTimeout(500); // the read after the save
    assert.deepEqual([await select.inputValue(), await alert.innerText()], [was, 'refused']);
  });
}

test('an older refusal does not take away a newer pick', async () => {
  const { one } = await repoTwo();
  await page.reload();
  const select = page.locator('#set-lang');
  const was = await select.inputValue();
  const first = await otherValue(select, was);
  const second = await otherValue(select, was, first);
  // Each PATCH waits for its own answer: the first is refused while the second is out.
  const held: Route[] = [];
  await page.route('**/settings', (r) => (r.request().method() === 'PATCH' ? void held.push(r) : r.continue()));
  await select.selectOption(first);
  await select.selectOption(second);
  await until(() => held.length === 2, 'two saves never sent');
  await held[0].fulfill({ status: 409, json: { error: 'refused' } });
  await page.getByRole('alert').getByText('refused').waitFor();
  await page.waitForTimeout(500);
  assert.equal(await select.inputValue(), second, 'the newer pick is taken away');
  await held[1].continue();
  await page.locator('p.saved').getByText('Saved').waitFor();
  await page.waitForTimeout(500);
  assert.deepEqual([await select.inputValue(), (await settingsOf(one)).language], [second, second]);
  await page.unrouteAll();
  await patchElsewhere(one, { language: was });
});

// Two picks of one row, both held; then answered one by one, in the order given.
for (const [name, order, stands] of [
  ['the first refused, then the second lands', [[0, 'first'], [1, '']], ''],
  ['the second lands, then the first is refused', [[1, ''], [0, 'first']], ''],
  ['the second refused, then the first lands', [[1, 'second'], [0, '']], 'second'],
  ['both refused, the second first', [[1, 'second'], [0, 'first']], 'second'],
] as const) {
  test(`the newest answered save speaks for its row: ${name}`, async () => {
    const { one } = await repoTwo();
    await page.reload();
    const select = page.locator('#set-lang');
    const was = await select.inputValue();
    const first = await otherValue(select, was);
    const second = await otherValue(select, was, first);
    const held: Route[] = [];
    await page.route('**/settings', (r) => (r.request().method() === 'PATCH' ? void held.push(r) : r.continue()));
    await select.selectOption(first);
    await select.selectOption(second);
    await until(() => held.length === 2, 'two saves never sent');
    for (const [i, error] of order) {
      const answered = page.waitForResponse((r) => r.request().method() === 'PATCH');
      await (error ? held[i].fulfill({ status: 409, json: { error } }) : held[i].continue());
      await answered;
      await page.waitForTimeout(500);
    }
    assert.deepEqual(
      [await page.getByRole('alert').allInnerTexts(), await page.locator('p.saved').innerText()],
      stands ? [[stands], ''] : [[], 'Saved'],
    );
    await page.unrouteAll();
    await patchElsewhere(one, { language: was });
  });
}

test('a save that lands late keeps the refusal of a days value typed since', async () => {
  const { one } = await repoTwo();
  const was = (await patchElsewhere(one, { logbook_days: 28 })).logbook_days;
  await page.reload();
  const days = page.locator('#set-days');
  await days.waitFor();
  const release = await holdBack('PATCH', /\/settings$/);
  await days.fill('5');
  await days.press('Enter');
  await days.fill('abc');
  await days.press('Enter');
  await page.locator('#err-days').waitFor();
  await release();
  assert.deepEqual([await page.locator('#err-days').count(), await page.locator('p.saved').innerText()], [1, '']);
  await page.unrouteAll();
  await patchElsewhere(one, { logbook_days: was });
});

test('a refusal is told after the same row was answered in another repository', async () => {
  const { one, toOne, toTwo } = await repoTwo();
  const was = (await patchElsewhere(one, { logbook_days: 28 })).logbook_days;
  await page.reload();
  const days = page.locator('#set-days');
  const error = page.locator('#err-days');
  await days.waitFor();
  const release = await holdBack('PATCH', new RegExp(`/repos/${one}/settings$`), true);
  await days.fill('5');
  await days.press('Enter');
  await toTwo();
  await until(async () => (await page.locator('#set-model').inputValue()) === 'model-of-two', 'repo two never shown');
  await days.fill('abc');
  await days.press('Enter');
  await error.waitFor();
  await toOne();
  await until(async () => (await days.count()) === 1 && (await error.count()) === 0, 'repo one never shown');
  await release();
  assert.deepEqual(await error.allInnerTexts(), ['refused']);
  await page.unrouteAll();
  await patchElsewhere(one, { logbook_days: was });
});

test('a save answered while another repository is shown keeps an older refusal out', async () => {
  const { one, toOne, toTwo } = await repoTwo();
  await page.reload();
  const select = page.locator('#set-lang');
  const was = await select.inputValue();
  const first = await otherValue(select, was);
  const second = await otherValue(select, was, first);
  const held: Route[] = [];
  await page.route((u) => u.pathname.endsWith(`/repos/${one}/settings`), (r) => (r.request().method() === 'PATCH' ? void held.push(r) : r.fallback()));
  await select.selectOption(first);
  await select.selectOption(second);
  await until(() => held.length === 2, 'two saves never sent');
  const answer = async (send: Promise<void>) => {
    const answered = page.waitForResponse((r) => r.request().method() === 'PATCH');
    await send;
    await answered;
    await page.waitForTimeout(500);
  };
  const modelShown = () => page.locator('#set-model').inputValue();
  await toTwo();
  await until(async () => (await modelShown()) === 'model-of-two', 'repo two never shown');
  await answer(held[1].continue());
  await toOne();
  await until(async () => (await select.count()) === 1 && (await modelShown()) !== 'model-of-two', 'repo one never shown');
  await answer(held[0].fulfill({ status: 409, json: { error: 'refused' } }));
  assert.deepEqual([await page.getByRole('alert').allInnerTexts(), await select.inputValue()], [[], second]);
  await page.unrouteAll();
  await patchElsewhere(one, { language: was });
});

test('a pick whose answer is lost shows what was saved', async () => {
  const { one } = await repoTwo();
  await page.reload();
  const select = page.locator('#set-lang');
  const was = await select.inputValue();
  const picked = await otherValue(select, was);
  await page.route('**/settings', async (r) => {
    if (r.request().method() !== 'PATCH') return r.continue();
    await r.fetch();
    await r.abort();
  });
  await select.selectOption(picked);
  await page.getByRole('alert').waitFor();
  await page.waitForTimeout(500); // the read after the save
  assert.deepEqual([await select.inputValue(), (await settingsOf(one)).language], [picked, picked]);
  await page.unrouteAll();
  await patchElsewhere(one, { language: was });
});

const editor = () => page.locator('section[aria-label="Lanes"]');
const laneRow = (i: number) => editor().locator('ol li').nth(i);
const textarea = () => page.getByRole('textbox', { name: 'Lane file' });
const lanesOf = (key: string) =>
  page.evaluate(async (k) => ((await (await fetch(`/api/repos/${k}/lane-editor`)).json()) as { lanes: { id: string }[] }).lanes.map((l) => l.id), key);
const moveElsewhere = (key: string, id: string, delta: number) =>
  page.evaluate(async ([k, id, delta]) => {
    const res = await fetch(`/api/repos/${k}/lane-editor/lanes/${id}/move`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ delta }) });
    if (!res.ok) throw new Error(await res.text());
  }, [key, id, delta] as const);

// Switches to repo two and waits for its own editor.
async function lanesOfTwo(toTwo: () => Promise<unknown>) {
  await toTwo();
  await until(async () => (await page.locator('#set-model').inputValue()) === 'model-of-two' && (await laneRow(0).count()) === 1, 'repo two never shown');
}

for (const [what, method, path, refuse] of [
  ['move answer', 'POST', 'lanes/[^/]+/move', false],
  ['move refusal', 'POST', 'lanes/[^/]+/move', true],
  ['Edit answer', 'GET', 'lanes/[^/]+/file', false],
  ['Edit refusal', 'GET', 'lanes/[^/]+/file', true],
  ['Save answer', 'PUT', 'lanes/[^/]+/file', false],
  ['Save refusal', 'PUT', 'lanes/[^/]+/file', true],
  ['Reload answer', 'GET', 'lanes/[^/]+/file', false],
] as const) {
  test(`a late ${what} of a repo left behind changes nothing in the lane editor`, async () => {
    const { one, toTwo } = await repoTwo();
    const [id] = await lanesOf(one);
    await laneRow(0).waitFor();
    // Only repo one's requests are held.
    const held = new RegExp(`/repos/${one}/lane-editor/${path}$`);
    const move = what.startsWith('move');
    if (what.startsWith('Save') || what === 'Reload answer') {
      await laneRow(0).getByRole('button', { name: 'Edit' }).click();
      await textarea().waitFor();
    }
    if (what === 'Reload answer') {
      await page.route((u) => held.test(u.pathname), (r) => (r.request().method() === 'PUT' ? r.fulfill({ status: 409, json: { error: 'changed', stale: true } }) : r.fallback()));
      await editor().getByRole('button', { name: 'Save', exact: true }).click();
      await editor().getByRole('button', { name: 'Reload from disk' }).waitFor();
    }
    const release = await holdBack(method, held, refuse);
    if (move) await page.getByRole('button', { name: `Move ${id} right` }).click();
    else if (what.startsWith('Edit')) await laneRow(0).getByRole('button', { name: 'Edit' }).click();
    else if (what.startsWith('Save')) await editor().getByRole('button', { name: 'Save', exact: true }).click();
    else await editor().getByRole('button', { name: 'Reload from disk' }).click();

    await lanesOfTwo(toTwo);
    assert.ok(await laneRow(0).getByRole('button', { name: /^Move .* right$/ }).isEnabled(), 'Move right waits for repo one');
    assert.ok(await laneRow(0).getByRole('button', { name: 'Edit' }).isEnabled(), 'Edit waits for repo one');
    if (what === 'Edit answer') {
      await laneRow(1).getByRole('button', { name: 'Edit' }).click();
      await textarea().waitFor();
      await until(() => textarea().evaluate((t) => t === document.activeElement), 'the file of repo two never focused');
      const own = await textarea().inputValue();
      await release();
      assert.equal(await textarea().inputValue(), own);
      assert.ok(await textarea().evaluate((t) => t === document.activeElement), 'the focus left the file');
    } else {
      const before = await editor().innerText();
      await release();
      assert.equal(await editor().innerText(), before);
      assert.equal(await page.locator('#lane-file').count(), 0);
    }
    await page.unrouteAll();
    if (what === 'move answer') await moveElsewhere(one, id, -1);
  });
}

test('a repo switch closes the lane file and its questions', async (t) => {
  const { one, toOne, toTwo } = await repoTwo();
  const lane = '---\nid: mate-check\nname: Mate check\ndescription: d\nagentic: false\n---\n\n# Prompt\n\np\n';
  const files = [join(repo, '.jaira', 'shared', 'mate'), join(root, 'two', '.jaira', 'shared', 'mate'), join(env.JAIRA_HOME!, 'lanes')].map((dir) => {
    mkdirSync(dir, { recursive: true });
    return join(dir, 'mate-check.md');
  });
  t.after(() => files.forEach((f) => rmSync(f, { force: true })));
  const [id] = await lanesOf(one);
  const switched = async () => {
    await lanesOfTwo(toTwo);
    assert.deepEqual(
      [await page.locator('#lane-file').count(), await editor().getByRole('button', { name: 'Keep' }).count(), await editor().getByRole('button', { name: 'Overwrite' }).count()],
      [0, 0, 0],
    );
    await toOne();
    await laneRow(0).waitFor();
  };

  await laneRow(0).getByRole('button', { name: 'Remove' }).click();
  await editor().getByRole('button', { name: 'New lane…' }).click();
  await textarea().fill('typed for repo one');
  assert.equal(await editor().getByRole('button', { name: 'Keep' }).count(), 1, id);
  await switched();

  for (const f of files) writeFileSync(f, lane);
  await page.reload();
  await editor().getByRole('button', { name: 'Adopt…' }).click();
  await editor().getByRole('button', { name: 'Overwrite' }).waitFor();
  await switched();
});

test('a move still out when the repo is left is shown on coming back', async () => {
  const { one, toOne, toTwo } = await repoTwo();
  const [id, next] = await lanesOf(one);
  await laneRow(0).waitFor();
  const release = await holdBack('POST', new RegExp(`/repos/${one}/lane-editor/lanes/[^/]+/move$`));
  await page.getByRole('button', { name: `Move ${id} right` }).click();
  await lanesOfTwo(toTwo);
  await toOne();
  await laneRow(0).locator('code', { hasText: id }).waitFor();
  await release();
  await until(async () => (await laneRow(0).locator('code').first().innerText()) === next, 'the order from before the move is shown');
  await page.unrouteAll();
  await moveElsewhere(one, id, -1);
});

// The first lane's file of repo one, put back after the test: all tests share
// one repository.
async function firstFile(t: TestContext) {
  const repos = await repoTwo();
  const [id] = await lanesOf(repos.one);
  const fileOf = () => page.evaluate(async ([k, id]) => (await fetch(`/api/repos/${k}/lane-editor/lanes/${id}/file`)).json() as Promise<{ content: string; version: string; path: string }>, [repos.one, id]);
  const { content, path } = await fileOf();
  t.after(() => writeFileSync(path, content));
  await laneRow(0).waitFor();
  return { ...repos, id, content, fileOf };
}
// The settings above the editor have a Save of their own.
const inEditor = (name: string) => editor().getByRole('button', { name, exact: true }).click();
const laneFile = () => page.locator('#lane-file');
const alerts = () => editor().getByRole('alert');
const reload = () => editor().getByRole('button', { name: 'Reload from disk' });
const openAgain = () => editor().getByRole('button', { name: 'Open again' });
const alertSays = (what: string | RegExp) => alerts().filter({ hasText: what }).waitFor();
const openFirst = async () => {
  await laneRow(0).getByRole('button', { name: 'Edit' }).click();
  await textarea().waitFor();
};

test('Reload from disk stands only beside a file that changed on disk', async (t) => {
  const { one, id, content, fileOf } = await firstFile(t);
  await openFirst();
  const moved = content.replace(/^id: .*$/m, 'id: something-else');
  await textarea().fill(moved);
  await inEditor('Save');
  await alertSays('keeps its id');
  assert.equal(await reload().count(), 0);
  assert.equal(await textarea().inputValue(), moved);

  await textarea().fill(`${content}\nmine\n`);
  const { version } = await fileOf();
  await page.evaluate(async ([k, id, content, version]) => {
    const res = await fetch(`/api/repos/${k}/lane-editor/lanes/${id}/file`, { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ content, version }) });
    if (!res.ok) throw new Error(await res.text());
  }, [one, id, `${content}\ntheirs\n`, version]);
  await inEditor('Save');
  await alertSays('changed since you opened it');
  await reload().waitFor();
});

test('a new lane with an id the board has keeps its text', async (t) => {
  const { id } = await firstFile(t);
  const text = `---\nid: ${id}\nname: Taken\ndescription: d\nagentic: false\n---\n\n# Prompt\n\np\n`;
  await editor().getByRole('button', { name: 'New lane…' }).click();
  await textarea().fill(text);
  await inEditor('Create');
  await alertSays('already part of this board');
  assert.equal(await reload().count(), 0);
  assert.equal(await textarea().inputValue(), text);
});

for (const refuse of [false, true]) {
  test(`Close while a save is out keeps the file closed, ${refuse ? 'and a refusal is told with the text' : 'when it lands'}`, async (t) => {
    const { one, id, content } = await firstFile(t);
    await openFirst();
    const typed = `${content}\ntyped ${refuse}\n`;
    await textarea().fill(typed);
    const release = await holdBack('PUT', new RegExp(`/repos/${one}/lane-editor/lanes/[^/]+/file$`), refuse);
    await inEditor('Save');
    await inEditor('Close');
    await release();
    assert.equal(await laneFile().count(), 0);
    if (!refuse) {
      await editor().getByText(`saved ${id}`).waitFor();
      return;
    }
    await alertSays(`Save ${id} failed: refused`);
    await openAgain().click();
    assert.equal(await textarea().inputValue(), typed);
    await alertSays('refused');
    assert.equal(await openAgain().count(), 0);
    await page.unrouteAll();
    await inEditor('Save');
    await editor().getByText(`saved ${id}`).waitFor();
    assert.equal(await alerts().count(), 0);
  });
}

for (const what of ['move', 'save']) {
  test(`a ${what} refused after a switch away and back is named on the page`, async (t) => {
    const { one, toOne, toTwo, id, content } = await firstFile(t);
    if (what === 'save') {
      await openFirst();
      await textarea().fill(`${content}\naway\n`);
    }
    const release = await holdBack(what === 'move' ? 'POST' : 'PUT', new RegExp(`/repos/${one}/lane-editor/lanes/[^/]+/(move|file)$`), true);
    if (what === 'move') await page.getByRole('button', { name: `Move ${id} right` }).click();
    else await inEditor('Save');
    await lanesOfTwo(toTwo);
    await toOne();
    await laneRow(0).locator('code', { hasText: id }).waitFor();
    await release();
    await alertSays(what === 'move' ? `Move ${id} right failed: refused` : `Save ${id} failed: refused`);
    if (what === 'save') {
      await openAgain().click();
      assert.equal(await textarea().inputValue(), `${content}\naway\n`);
    } else {
      await editor().getByRole('button', { name: 'Dismiss' }).click();
    }
    assert.equal(await alerts().filter({ hasText: `failed:` }).count(), 0);
  });
}

// The roadmap of two repositories, a milestone of its own in each. Every call
// makes new names: the second repository keeps them in the running server.
let round = 0;
async function roadmaps() {
  const { one, two } = await repoTwo();
  const n = ++round;
  const add = (k: string, name: string) =>
    page.evaluate(async ([k, name]) => {
      const res = await fetch(`/api/repos/${k}/milestones`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name, goal: '', after: [] }) });
      if (!res.ok) throw new Error(await res.text());
    }, [k, name]);
  // Earlier rounds come off the roadmap: a wide graph puts targets out of Firefox's reach.
  await page.evaluate(async (keys) => {
    for (const k of keys) {
      const { milestones } = (await (await fetch(`/api/repos/${k}/roadmap`)).json()) as { milestones: { id: string; placed: boolean }[] };
      for (const m of milestones.filter((m) => m.placed)) await fetch(`/api/repos/${k}/milestones/${m.id}/unplace`, { method: 'POST', headers: { 'Content-Type': 'application/json' } });
    }
  }, [one, two]);
  await add(one, `one-a${n}`);
  await add(one, `one-b${n}`);
  await add(two, `two-${n}`);
  const bubble = (name: string) => page.getByRole('button', { name: new RegExp(`^${name},`) });
  const go = async (k: string, name: string) => {
    await page.evaluate((k) => (location.hash = `#/${k}/roadmap`), k);
    await bubble(name).waitFor();
  };
  await go(two, `two-${n}`);
  await go(one, `one-a${n}`); // back now leads to repo two
  return {
    a: `one-a${n}`,
    b: `one-b${n}`,
    bubble,
    toTwo: () => go(two, `two-${n}`),
    // Repo two's graph stands, with nothing of repo one, no dialog, drawer or notice.
    async untouched() {
      await page.waitForTimeout(500);
      assert.deepEqual(
        [await bubble(`two-${n}`).count(), await bubble(`one-a${n}`).count(), await modal().count(), await page.locator('aside.detail').count(), await page.locator('.mark').allInnerTexts()],
        [1, 0, 0, 0, []],
      );
    },
    async back() {
      await page.goBack();
      await bubble(`two-${n}`).waitFor();
    },
    async forward() {
      await page.goForward();
      await bubble(`one-a${n}`).waitFor();
    },
  };
}
const modal = () => page.locator('dialog[open]');
const press = (name: string) => page.getByRole('button', { name, exact: true }).click();
const refusals = () => page.locator('.mark.error');

// Sends the write, closes its dialog while the request is out, then has it refused.
async function refusedUnseen(method: string, path: RegExp, send: () => Promise<void>) {
  const release = await holdBack(method, path, true);
  await send();
  await page.keyboard.press('Escape');
  await until(async () => (await modal().count()) === 0, 'Escape left the dialog open');
  await release();
}

type Road = Awaited<ReturnType<typeof roadmaps>>;
const plusButton = () => page.locator('svg .plus').first().click();
const edit = async (m: Road) => {
  await m.bubble(m.a).click();
  await press('Edit');
};
const askRemove = async (m: Road) => {
  await m.bubble(m.a).click();
  await press('Remove from roadmap');
};
// Every write that is sent from a dialog.
const WRITES: [string, string, RegExp, (m: Road) => Promise<void>][] = [
  ['create', 'POST', /\/milestones$/, async (m) => {
    await plusButton();
    await press('New milestone');
    await page.getByLabel('Name').fill(`new-${m.a}`);
    await press('Create');
  }],
  ['edit', 'PATCH', /\/milestones\/[^/]+$/, async (m) => {
    await edit(m);
    await press('Save');
  }],
  ['connect', 'POST', /\/connect$/, async (m) => {
    await m.bubble(m.a).click(); // the far [+] offers no swimlane: the one after a does
    await press(`Add a milestone after ${m.a}`);
    await press('Connect an existing one');
    await modal().getByRole('button', { name: m.b }).click();
  }],
  ['remove', 'POST', /\/unplace$/, async (m) => {
    await askRemove(m);
    await press('Remove');
  }],
];

for (const refuse of [false, true]) {
  const how = refuse ? 'refusal' : 'answer';

  test(`a late colour ${how} of a repo left behind changes nothing on the roadmap`, async () => {
    const m = await roadmaps();
    const release = await holdBack('POST', /\/colour$/, refuse);
    await m.bubble(m.a).click();
    await press('Next colour');
    await m.toTwo();
    await release();
    await m.untouched();
  });

  test(`a late [+] ${how} of a repo left behind opens nothing`, async () => {
    const m = await roadmaps();
    const release = await holdBack('GET', /\/roadmap\/connectable$/, refuse);
    await plusButton();
    await m.toTwo();
    await release();
    await m.untouched();
  });

  for (const [name, method, path, send] of WRITES) {
    test(`a repo switch closes the ${name} dialog, and its late ${how} changes nothing`, async () => {
      const m = await roadmaps();
      const release = await holdBack(method, path, refuse);
      await send(m);
      await m.back();
      await until(async () => (await modal().count()) === 0, 'the dialog stayed over the other repo');
      await release();
      await m.untouched();
    });
  }
}

// Repo one, two, one: the answer is for the shown repo, its dialog is gone.
for (const [how, refuse, again] of [
  ['answer', false, async (m: Road) => {
    await plusButton();
    await press('New milestone');
    await page.getByLabel('Name').fill('typed since');
  }],
  ['refusal', true, askRemove],
] as const) {
  test(`a late ${how} leaves the dialog opened after coming back as it is`, async () => {
    const m = await roadmaps();
    const release = await holdBack('POST', /\/unplace$/, refuse);
    await askRemove(m);
    await press('Remove');
    await m.back();
    await m.forward();
    await again(m);
    await release();
    assert.deepEqual([await modal().count(), await modal().getByRole('alert').count()], [1, 0]);
    assert.equal(await refusals().count(), refuse ? 1 : 0);
    if (!refuse) assert.equal(await page.getByLabel('Name').inputValue(), 'typed since');
  });
}

for (const [name, method, path, send] of WRITES) {
  // What the page calls the change: the milestone it is about, and the place.
  const about = (m: Road) => ({ create: `new-${m.a} after ${m.a}`, connect: `${m.b} after ${m.a}` })[name] ?? m.a;

  test(`a ${name} refused after its dialog was closed is told on the page`, async () => {
    const m = await roadmaps();
    await refusedUnseen(method, path, () => send(m));
    const [text, ...more] = await refusals().allInnerTexts();
    assert.equal(more.length, 0);
    assert.ok(text?.includes(`${about(m)} failed: refused`), `the page says: ${text}`);
    await press('Dismiss');
    assert.equal(await refusals().count(), 0);
  });

  test(`a ${name} refused with its dialog open is told in the dialog only`, async () => {
    const m = await roadmaps();
    const release = await holdBack(method, path, true);
    await send(m);
    await release();
    assert.equal(await modal().getByRole('alert').innerText(), 'refused');
    assert.equal(await refusals().count(), 0);
  });
}

test('a refusal on the page outlives another write and goes when the change is sent again', async () => {
  const m = await roadmaps();
  await refusedUnseen('POST', /\/unplace$/, async () => {
    await askRemove(m);
    await press('Remove');
  });
  const coloured = page.waitForResponse((r) => r.url().endsWith('/colour'));
  await press('Next colour');
  await coloured;
  await page.waitForTimeout(500);
  assert.equal(await refusals().count(), 1);
  await page.unrouteAll();
  await press('Remove from roadmap');
  await press('Remove');
  await until(async () => (await modal().count()) === 0, 'the second Remove left its dialog open');
  assert.equal(await refusals().count(), 0);
});

// An answer as the server gives it when what the write was of could not be queued.
const lost = (json: { id?: string; queued?: string[] }, not_queued: string) => ({
  ...json, not_queued, queued: json.queued?.filter((id) => id !== json.id),
  ...(json.id ? { unqueued: { [json.id]: not_queued } } : {}),
});
// Answers the writes on path as the server does when the ref could not be queued.
const unqueue = (name: string, path: RegExp, push = '', method = '') =>
  page.route((u) => path.test(u.pathname), async (r) => {
    if (method && r.request().method() !== method) return r.fallback();
    const response = await r.fetch();
    const not_queued = `${name} could not be queued`;
    await r.fulfill({ response, json: { ...lost(await response.json(), not_queued), push_error: push ? `${not_queued}; ${push}` : not_queued } });
  });
const warnings = () => page.locator('div.mark[role=status]');
const warned = async () => (await warnings().allInnerTexts()).map((t) => t.replace(/\s*Dismiss$/, ''));
// The board here has no remote: this adds to each roadmap write's answer what a
// board with one says it queued. A route set after it answers first.
const queuing = () =>
  page.route((u) => /\/milestones(\/|$)/.test(u.pathname), async (r) => {
    if (r.request().method() === 'GET') return r.fallback();
    const response = await r.fetch();
    const json = await response.json();
    await r.fulfill({ response, json: { ...json, queued: [json.id] } });
  });
// Presses Next colour on this milestone and waits for the answer to show.
async function recolour(m: Road, name: string) {
  await m.bubble(name).click();
  const answered = page.waitForResponse((r) => r.url().endsWith('/colour'));
  await press('Next colour');
  await answered;
  await page.waitForTimeout(500);
}

test('a roadmap warning of a change not queued stays until dismissed or its milestone is queued', async () => {
  const m = await roadmaps();
  await unqueue('first', /\/colour$/);
  await recolour(m, m.a);
  assert.deepEqual(await warned(), ['first could not be queued']);
  await unqueue('second', /\/colour$/);
  await recolour(m, m.b);
  assert.deepEqual((await warned()).sort(), ['first could not be queued', 'second could not be queued']);
  await page.unrouteAll();
  await queuing();
  await recolour(m, m.b);
  assert.deepEqual(await warned(), ['first could not be queued']);
  // A Save that changes nothing queues nothing: the warning stays.
  await page.unrouteAll();
  const same = page.waitForResponse((r) => r.request().method() === 'PATCH');
  await m.bubble(m.a).click();
  await press('Edit');
  await press('Save');
  assert.equal((await (await same).json()).queued, undefined);
  await page.waitForTimeout(500);
  assert.deepEqual(await warned(), ['first could not be queued']);
  await queuing();
  await m.bubble(m.b).click();
  const saved = page.waitForResponse((r) => r.request().method() === 'PATCH');
  await press('Edit');
  await press('Save');
  await saved;
  await page.waitForTimeout(500);
  assert.deepEqual(await warned(), ['first could not be queued'], 'a write of another milestone');
  await recolour(m, m.a);
  assert.deepEqual(await warned(), []);
  await unqueue('third', /\/colour$/);
  await recolour(m, m.a);
  await press('Dismiss');
  assert.deepEqual(await warned(), []);
});

test('a push failure beside a change not queued is told once each', async () => {
  const m = await roadmaps();
  await unqueue('it', /\/colour$/, 'remote is away');
  await recolour(m, m.a);
  assert.deepEqual(await page.locator('p.mark').allInnerTexts(), ['Saved here, but not pushed: remote is away']);
  assert.deepEqual(await warned(), ['it could not be queued']);
  assert.equal(await page.getByText('it could not be queued').count(), 1);
  await page.unrouteAll();
  await recolour(m, m.b);
  assert.equal(await page.locator('p.mark').count(), 0);
  assert.deepEqual(await warned(), ['it could not be queued']);
  await press('Dismiss');
  await page.route('**/colour', async (r) => {
    const response = await r.fetch();
    await r.fulfill({ response, json: { ...(await response.json()), push_error: 'remote is away' } });
  });
  await recolour(m, m.b);
  assert.deepEqual(await page.locator('p.mark').allInnerTexts(), ['Saved here, but not pushed: remote is away']);
  assert.deepEqual(await warned(), []);
});

test('a roadmap warning belongs to its repo', async () => {
  const m = await roadmaps();
  await unqueue('late', /\/colour$/);
  let open = () => {};
  const gate = new Promise<void>((r) => (open = r));
  await page.route('**/colour', async (r) => {
    await gate;
    await r.fallback(); // on to unqueue; holdBack would go past it
  });
  await m.bubble(m.a).click();
  await press('Next colour');
  await m.toTwo();
  const answered = page.waitForResponse((r) => r.url().endsWith('/colour'));
  open();
  await answered;
  await m.untouched();
  await page.goBack();
  await m.bubble(m.a).waitFor();
  assert.deepEqual(await warned(), ['late could not be queued']);
  await page.evaluate(() => (location.hash = location.hash.replace('/roadmap', '/board')));
  await page.locator('section.lane').first().waitFor();
  await page.goBack();
  await m.bubble(m.a).waitFor();
  assert.deepEqual(await warned(), ['late could not be queued']);
});

for (const firstUnqueued of [false, true]) {
  test(`a late answer of an older write ${firstUnqueued ? 'does not restore' : 'does not clear'} a newer warning`, async () => {
    const m = await roadmaps();
    let asked = 0;
    let open = () => {};
    const gate = new Promise<void>((r) => (open = r));
    await page.route('**/colour', async (r) => {
      const mine = ++asked;
      const response = await r.fetch();
      if (mine === 1) await gate;
      const json = await response.json();
      const outcome = (mine === 1) === firstUnqueued ? { not_queued: 'lost', push_error: 'lost', unqueued: { [json.id]: 'lost' } } : { queued: [json.id] };
      await r.fulfill({ response, json: { ...json, ...outcome } });
    });
    const want = firstUnqueued ? [] : ['lost'];
    await m.bubble(m.a).click();
    await press('Next colour');
    await until(() => asked === 1, 'the first write was not sent');
    const second = page.waitForResponse((r) => r.url().endsWith('/colour'));
    await press('Next colour');
    await second;
    await page.waitForTimeout(500);
    assert.deepEqual(await warned(), want);
    const first = page.waitForResponse((r) => r.url().endsWith('/colour'));
    open();
    await first;
    await page.waitForTimeout(500);
    assert.deepEqual(await warned(), want);
  });
}

test('an older answer of the panel does not clear a newer roadmap warning', async () => {
  const id = ticket('slow panel');
  const m = await roadmaps();
  let open = () => {};
  const gate = new Promise<void>((r) => (open = r));
  await page.route('**/tickets/*/milestones', async (r) => {
    const response = await r.fetch();
    await gate;
    const json = await response.json();
    await r.fulfill({ response, json: { ...json, queued: [milestoneId(m.a)] } });
  });
  await unqueue('newer', /\/colour$/);
  await address(id);
  await panel().getByRole('button', { name: 'Change milestones' }).click();
  const sent = page.waitForRequest((r) => r.url().endsWith('/milestones') && r.method() === 'POST');
  await panel().getByRole('checkbox', { name: m.a, exact: true }).click();
  await sent;
  await panel().getByRole('button', { name: 'Close panel' }).click();
  await recolour(m, m.a);
  assert.deepEqual(await warned(), ['newer could not be queued']);
  const answered = page.waitForResponse((r) => r.url().endsWith('/milestones') && r.request().method() === 'POST');
  open();
  await answered;
  await page.waitForTimeout(500);
  assert.deepEqual(await warned(), ['newer could not be queued']);
});

test('a milestone queued from the ticket panel ends its roadmap warning', async () => {
  const id = ticket('roadmap member');
  const m = await roadmaps();
  await unqueue('panel', /\/colour$/);
  await recolour(m, m.a);
  assert.deepEqual(await warned(), ['panel could not be queued']);
  await page.route('**/tickets/*/milestones', async (r) => {
    const response = await r.fetch();
    await r.fulfill({ response, json: { ...(await response.json()), queued: [milestoneId(m.a)] } });
  });
  await address(id);
  await panel().getByRole('button', { name: 'Change milestones' }).click();
  await panel().getByRole('checkbox', { name: m.a, exact: true }).click();
  await until(async () => (await warnings().count()) === 0, 'the roadmap warning stayed');
});

test('a refused change sent again after a rename ends its line', async () => {
  const m = await roadmaps();
  await refusedUnseen('POST', /\/unplace$/, async () => {
    await askRemove(m);
    await press('Remove');
  });
  await page.unrouteAll();
  await edit(m);
  await page.getByLabel('Name', { exact: true }).fill(`${m.a}-renamed`);
  await press('Save');
  await m.bubble(`${m.a}-renamed`).click();
  assert.equal(await refusals().count(), 1);
  await press('Remove from roadmap');
  await press('Remove');
  await until(async () => (await modal().count()) === 0, 'the second Remove left its dialog open');
  assert.equal(await refusals().count(), 0);
});

// Holds the writes to these paths; answer(i, refuse) lets the ith one go.
async function heldWrites(method: string, path: RegExp) {
  const held: ((refuse: boolean) => void)[] = [];
  await page.route((u) => path.test(u.pathname), async (r) => {
    if (r.request().method() !== method) return r.fallback();
    const refuse = await new Promise<boolean>((open) => held.push(open));
    await (refuse ? r.fulfill({ status: 409, json: { error: 'refused' } }) : r.continue());
  });
  return async (i: number, refuse: boolean) => {
    await until(async () => held.length > i, 'the write was not sent');
    const answered = page.waitForResponse((r) => r.request().method() === method && path.test(new URL(r.url()).pathname));
    held[i](refuse);
    await answered;
    await page.waitForTimeout(500);
  };
}
const escape = async () => {
  await page.keyboard.press('Escape');
  await until(async () => (await modal().count()) === 0, 'Escape left the dialog open');
};
const saveEdit = async (m: Road, shownAs: string, name: string, goal = '') => {
  await m.bubble(shownAs).click();
  await press('Edit');
  await page.getByLabel('Name', { exact: true }).fill(name);
  await page.getByLabel('Goal').fill(goal);
  await press('Save');
};
const EDIT = /\/milestones\/[^/]+$/;

for (const [end, lines] of [['lands', 0], ['is refused too', 1]] as const) {
  test(`a refusal of an older send of the same change is dropped, and the newer one ${end}`, async () => {
    const m = await roadmaps();
    const answer = await heldWrites('PATCH', EDIT);
    for (let i = 0; i < 2; i++) {
      await saveEdit(m, m.a, `${m.a}-one`);
      await escape();
    }
    await answer(0, true);
    assert.equal(await refusals().count(), 0);
    await answer(1, end !== 'lands');
    assert.equal(await refusals().count(), lines);
  });
}

for (const [other, name, goal] of [['another name', 'two', ''], ['only a new goal', '', 'ship it']] as const) {
  test(`a refused rename stays when ${other} is saved, and goes when it is sent again`, async () => {
    const m = await roadmaps();
    const answer = await heldWrites('PATCH', EDIT);
    await saveEdit(m, m.a, `${m.a}-one`);
    await escape();
    const second = name ? `${m.a}-${name}` : m.a;
    await saveEdit(m, m.a, second, goal);
    await escape();
    await answer(0, true);
    assert.equal(await refusals().count(), 1);
    await answer(1, false);
    assert.equal(await refusals().count(), 1);
    assert.match(await refusals().innerText(), new RegExp(`name ${m.a}-one`));
    await page.unrouteAll();
    await saveEdit(m, second, `${m.a}-one`);
    await until(async () => (await modal().count()) === 0, 'the rename sent again left its dialog open');
    assert.equal(await refusals().count(), 0);
  });
}

test('a refused connect stays when another place is connected, and goes when it is sent again', async () => {
  const m = await roadmaps();
  const c = `${m.a}-c`;
  await page.evaluate(async (name) => {
    const key = location.hash.split('/')[1];
    await fetch(`/api/repos/${key}/milestones`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name, goal: '', after: [] }) });
  }, c);
  await m.bubble(c).waitFor();
  const connectAt = async (at: string) => {
    await m.bubble(at).click();
    await press(`Add a milestone after ${at}`);
    await press('Connect an existing one');
    await modal().getByRole('button', { name: m.b, exact: true }).click();
  };
  const answer = await heldWrites('POST', /\/connect$/);
  await connectAt(m.a);
  await escape();
  await connectAt(c);
  await escape();
  await answer(0, true);
  await answer(1, false);
  assert.equal(await refusals().count(), 1);
  assert.match(await refusals().innerText(), new RegExp(`Connect ${m.b} after ${m.a} failed`));
  await page.unrouteAll();
  await connectAt(m.a);
  await until(async () => (await modal().count()) === 0, 'the connect sent again left its dialog open');
  assert.equal(await refusals().count(), 0);
});

test('a repo switch clears the roadmap notice', async () => {
  const m = await roadmaps();
  const release = await holdBack('POST', /\/colour$/, true);
  await m.bubble(m.a).click();
  await press('Next colour');
  await release();
  assert.deepEqual(await page.locator('p.mark').allInnerTexts(), ['refused']);
  await m.toTwo();
  await m.untouched();
});

test('a late [+] answer does not replace a form opened meanwhile', async () => {
  const m = await roadmaps();
  const release = await holdBack('GET', /\/roadmap\/connectable$/);
  await plusButton();
  await edit(m);
  await page.getByLabel('Goal').fill('typed since');
  await release();
  assert.equal(await page.getByLabel('Goal').inputValue(), 'typed since');
});

test('no page error in any of it', () => assert.deepEqual(errors, []));
