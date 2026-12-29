// The move by drag and drop, in a real browser against a real 'jaira web' and
// a board of its own in a temporary HOME. Lanes are asserted with 'jaira show'.
//
//   JAIRA_BIN=/path/to/jaira npm run e2e     (JAIRA_E2E_BROWSER=firefox)
import { after, before, beforeEach, test, type TestContext } from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync, spawn, type ChildProcess } from 'node:child_process';
import { cpSync, existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { createServer } from 'node:net';
import { request } from 'node:http';
import { generateKeyPairSync, randomBytes } from 'node:crypto';
import { basename, dirname, join, resolve } from 'node:path';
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
// Every host the page asked anything of, over the whole suite.
const hosts = new Set<string>();

// 'jaira web' on the board, and the address it prints.
async function serve(port = 0, ...more: string[]): Promise<[ChildProcess, string]> {
  const child = spawn(bin, ['web', '--port', String(port), '--no-open', ...more], { cwd: repo, env, stdio: ['ignore', 'pipe', 'pipe'] });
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
  mkdirSync(env.JAIRA_HOME!, { recursive: true });
  // Answered beforehand, or every page asks for the name.
  writeFileSync(join(env.JAIRA_HOME!, 'name'), 'e2e\n');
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
    if (r.url().startsWith('http')) hosts.add(new URL(r.url()).hostname);
    if (r.url().endsWith('/tickets/move')) sent.push(r.postDataJSON());
  });
  page.on('pageerror', (e) => errors.push(e.message));
});

after(async () => {
  await browser?.close();
  server?.kill();
  rmSync(root, { recursive: true, force: true, maxRetries: 10, retryDelay: 200 });
});

beforeEach(async () => {
  await page.mouse.up(); // a failed test may have left the button down
  await page.unrouteAll({ behavior: 'ignoreErrors' }); // one may still be answering
  await page.goto(url);
  // A form left by one test is not another's.
  await page.evaluate(() => Object.keys(localStorage).filter((k) => k.startsWith('jaira.new-ticket:')).forEach((k) => localStorage.removeItem(k)));
  await page.reload();
  await page.locator('section.lane').first().waitFor();
  sent = [];
});

// Not the inert twin a crossfade leaves behind for a moment.
const card = (id: string) => page.locator(`li[data-card="${id}"]:not([inert])`);
const lane = (id: string) => page.locator(`section[data-lane="${id}"]`);
const stage = (id: string) => page.locator(`button[data-stage="${id}"]`);
const inLane = (id: string, l: string) => lane(l).locator(`li[data-card="${id}"]`).waitFor();
const dialog = () => page.getByRole('dialog', { name: /^Move to/ });
const picker = () => page.getByRole('dialog', { name: 'Move to lane' });
const picked = () => page.locator('li.picked:not([inert])');
const button = (name: string) => dialog().getByRole('button', { name, exact: true });
const override = () => dialog().getByRole('button', { name: /^Yes, override (the rule|these rules)$/ });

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
  assert.ok(await button('Move it').isDisabled());
  await button('Move anyway').focus();
  await page.keyboard.press('f');
  await dialog().getByText(/This overrides \d+ refusal/).waitFor();
  assert.equal(show(id).status, 'in-progress', 'nothing moves before the second confirm');
  await override().click();
  await onDisk(id, 'signoff');
  await inLane(id, 'signoff');
  await dialog().waitFor({ state: 'detached' });
});

for (const [to, label, field] of [['human', 'Question for the person', 'question'], ['blocked', 'What it waits on', 'blocked_reason']]) {
  test(`a drop into ${to} asks for the ${label.toLowerCase()}, and a blank one is none`, async () => {
    const id = ticket(`into ${to}`);
    await drag(id, to);
    const input = dialog().getByLabel(label);
    await input.fill('  \n ');
    assert.ok(await button('Move it').isDisabled());
    await input.fill('which one?');
    await button('Move it').click();
    await onDisk(id, to);
    assert.equal(show(id)[field], 'which one?');
    await dialog().waitFor({ state: 'detached' });
  });
}

test('out of signoff asks what is still open and stores it as a note', async () => {
  const id = ticket('send back', 'signoff');
  await drag(id, 'in-progress');
  await dialog().getByLabel('What is still open').fill('the edge case');
  await button('Move it').click();
  await onDisk(id, 'in-progress');
  assert.match(readFileSync(file(id), 'utf8'), /the edge case/);
});

// The server answers a control character with 400: the text stays, to be put right.
test('a retried note the server rejects keeps its field and text', async () => {
  const id = ticket('bad note', 'signoff');
  await drag(id, 'in-progress');
  const note = dialog().getByLabel('What is still open');
  for (const bad of ['still open:\u0007 the empty case', 'still open:\nthe empty\u001b case']) {
    await note.fill(bad);
    await beside();
    assert.equal(await note.inputValue(), bad, 'a click beside the move dialog lost the text');
    await button('Move it').click();
    await dialog().getByText('which a ticket file cannot hold').waitFor();
    assert.equal(await note.inputValue(), bad);
    assert.equal(show(id).status, 'signoff');
  }
  await note.fill('still open:\nthe empty case');
  await button('Move it').click();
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
  await button('Move anyway').click();
  await override().click();
  await dialog().getByText('U+0007').waitFor();
  assert.equal(await what.inputValue(), 'a\u0007b');
  assert.equal(await button('Move it').count(), 1);
  await what.fill('ab');
  await button('Move anyway').click();
  await override().click();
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
    await button('Move it').click();
    // Refused again by the gates, and the text is on the ticket now.
    await until(() => show(id).outcome?.what === 'first', 'the first retry never stored the outcome');
    const what = dialog().getByLabel('What was done');
    await what.fill('corrected');
    if (press === 'Force') {
      await button('Move anyway').click();
      await override().click();
    } else await button('Move it').click();
    await dialog().getByText('already holds').waitFor();
    assert.equal(await what.inputValue(), 'corrected');
    assert.equal(await button('Move it').count(), 1);
    assert.equal(await button('Move anyway').count(), 1);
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
    await button('Move it').click();
    await dialog().getByText(new RegExp(says)).waitFor();
    assert.equal(await what.inputValue(), 'typed', says);
    assert.equal(await button('Move it').count(), 1, says);
    assert.equal(await button('Move anyway').count(), 1, says);
  }
});

// A teammate wrote the ticket and this clone fetched: the file is older than
// its ref. The note is nowhere but in the dialog. The drag saw a current file
// and named no version, so the first retry is refused and the next one lands.
test('a move of a ticket written meanwhile keeps the note and lands on the next press', async (t) => {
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
  jaira('note', id, 'from another session');
  await button('Move it').click();
  await dialog().getByText('read it again').waitFor();
  assert.equal(await note.inputValue(), 'a long note');
  await button('Move it').click();
  await onDisk(id, 'todo');
  await until(() => /a long note/.test(run('git', '-C', bare, 'show', `refs/jaira/tickets/${id}:${id}.md`)), 'the note never reached the ref');
  assertSettled(id, 'behind');
});

test('in a bulk retry one ticket is rejected for its text while the other moves', async () => {
  // Only the one out of signoff is sent the note.
  const ids = [ticket('bulk note', 'signoff'), ticket('bulk plain')];
  await page.reload();
  for (const id of ids) await pick(id);
  await drag(ids[0], 'human');
  const note = dialog().getByLabel('What is still open');
  await note.fill('open:\u0007 heading');
  await dialog().getByLabel('Question for the person').fill('which?');
  await button('Move it').click();
  await onDisk(ids[1], 'human');
  await dialog().getByText('which a ticket file cannot hold').waitFor();
  assert.equal(await note.inputValue(), 'open:\u0007 heading');
  assert.equal(show(ids[0]).status, 'signoff');
  await note.fill('open');
  await button('Move it').click();
  // Now the gate asks it for the question, which is still there from before.
  await dialog().getByLabel('Question for the person').waitFor();
  assert.equal(await dialog().getByLabel('Question for the person').inputValue(), 'which?');
  await button('Move it').click();
  await onDisk(ids[0], 'human');
});

test('a note asked first survives a later gate refusal and the force', async () => {
  const id = ticket('note then gate', 'signoff');
  await drag(id, 'human');
  await dialog().getByLabel('What is still open').fill('kept across refusals');
  const release = await stall();
  const inDialog = () => page.evaluate(() => !!document.activeElement?.closest('dialog'));
  await button('Move it').click();
  await page.waitForTimeout(200); // the disabled button has dropped its focus
  assert.ok(await inDialog(), 'focus stays in the dialog while the retry is under way');
  release();
  await dialog().getByLabel('Question for the person').waitFor();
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
  await override().click();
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
  await dialog().getByLabel('Question for the person').fill('for both groups');
  const release = await stall();
  sent = [];
  await button('Move it').click();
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
  assert.equal(await button('Move it').count(), 0);
});

test('signoff to done is accept', async () => {
  const id = ticket('accept me', 'signoff');
  await drag(id, 'done');
  await onDisk(id, 'done');
  await inLane(id, 'done');
  assert.equal(await dialog().count(), 0);
});

// The panel's tabs, its "..." menu and the dialogs that menu opens.
const tab = (name: string) => panel().getByRole('tab', { name: new RegExp(`^${name}`) }).click();
async function more(name: string) {
  await panel().getByRole('button', { name: 'More actions' }).click();
  await panel().getByRole('button', { name, exact: true }).click();
}
const asked = (name: string) => page.getByRole('dialog', { name: new RegExp(`^${name}`) });
const closeAsked = (name: string) => asked(name).getByRole('button', { name: 'Cancel' }).click();
async function rejectWith(why: string) {
  await more('Reject…');
  await asked('Reject').getByLabel('Reason to reject').fill(why);
  await asked('Reject').getByRole('button', { name: 'Reject', exact: true }).click();
}
const signoffBox = () => panel().getByRole('region', { name: 'Sign-off' });

// The ticket's panel, open on its Accept button.
async function onAccept(title: string) {
  const id = ticket(title, 'signoff');
  await inLane(id, 'signoff');
  await card(id).locator('.handle').click();
  const accept = signoffBox().getByRole('button', { name: 'Accept', exact: true });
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
  await panel().getByRole('alert').getByText('it is in in-progress now, not signoff').waitFor();
  assert.equal(show(id).status, 'in-progress');
});

const refused = (n: number) => until(async () => (await panel().getByRole('alert').filter({ hasText: 'you have unsaved text' }).count()) === n, `${n} refusals for unsaved text`);
const onBoard = (id: string) => readdirSync(join(repo, '.jaira', 'tickets')).some((f) => f.startsWith(id));

test('with unsent text Accept, Reject, File away and Archive stop; without it they go through', async () => {
  const { id, accept } = await onAccept('unsent note');
  const note = panel().getByLabel('New note');
  await tab('Notes');
  await note.fill('not sent yet');
  await accept.click();
  await refused(1);
  await more('Archive');
  await refused(2);
  await rejectWith('duplicate');
  await refused(3);
  assert.equal(show(id).status, 'signoff');
  assert.ok(onBoard(id));
  await asked('Reject').getByLabel('Reason to reject').fill('');
  await closeAsked('Reject');
  await note.fill('');
  await accept.click();
  await onDisk(id, 'done');
  await note.fill('still not sent');
  await more('File away');
  await refused(2); // Archive's, from before, and now this one
  assert.ok(onBoard(id));
  await note.fill('');
  await more('File away');
  await until(() => !onBoard(id), 'not filed away');
});

test('Reject and Archive go through when the only text is the reason Reject sends', async () => {
  for (const [title, press] of [['rejected', 'Reject'], ['archived', 'Archive']]) {
    const id = ticket(title);
    await inLane(id, 'todo');
    await card(id).locator('.handle').click();
    await panel().getByRole('article', { name: title }).waitFor();
    if (press === 'Reject') await rejectWith('duplicate');
    else await more(press);
    await until(() => !onBoard(id), `${press} did not take it off the board`);
  }
});

test('the save a press starts is waited for: it lands and Accept goes on, or it is refused and Accept stops', async () => {
  const bad = await onAccept('save refused');
  await page.route('**/tickets/*', (r) =>
    r.request().method() === 'PATCH' ? r.fulfill({ status: 500, json: { error: 'disk full' } }) : r.continue());
  await tab('Overview');
  await panel().getByLabel('Goal', { exact: true }).fill('lost if accepted');
  // From inside the box: the press is what saves it.
  await bad.accept.click();
  await refused(1);
  assert.equal(show(bad.id).status, 'signoff');
  assert.equal(await panel().getByLabel('Goal', { exact: true }).inputValue(), 'lost if accepted');
  await page.unrouteAll();
  const good = await onAccept('save lands');
  await tab('Overview');
  await panel().getByLabel('Goal', { exact: true }).fill('kept');
  await good.accept.click();
  await onDisk(good.id, 'done');
  assert.equal(show(good.id).goal, 'kept');
});

// The box under the title, the tabs and the dialogs of the panel.
const openPanel = async (id: string) => {
  await inLane(id, show(id).status);
  await card(id).locator('.handle').click();
  await panel().getByRole('article').waitFor();
};
const questionBox = () => panel().getByRole('region', { name: 'Question' });
const answerField = () => questionBox().getByRole('textbox', { name: 'Your answer' });
const laneChoice = () => questionBox().getByRole('combobox', { name: 'Move to' });
const answerButton = () => questionBox().getByRole('button', { name: /^(Answer and resume|Save answer)$/ });
const selectedTab = () => panel().getByRole('tab', { selected: true }).innerText();
const written = (id: string, text: string) => readFileSync(file(id), 'utf8').split(text).length - 1;

function asking(title: string, question = 'Blue or green?') {
  const id = ticket(title);
  jaira('move', id, '--to', 'human', '--question', question);
  return id;
}

test('tabs: a sign-off opens on Review, arrows, Home and End choose, and a live update keeps the choice', async () => {
  const id = ticket('tabbed', 'signoff');
  await openPanel(id);
  assert.match(await selectedTab(), /^Review/);
  await panel().getByRole('tab', { selected: true }).focus();
  for (const [key, name] of [['ArrowRight', 'Notes'], ['End', 'Links'], ['ArrowRight', 'Overview'], ['ArrowLeft', 'Links'], ['Home', 'Overview']]) {
    await page.keyboard.press(key);
    await until(async () => (await selectedTab()).startsWith(name), `${key} did not choose ${name}`);
  }
  jaira('note', id, 'from elsewhere');
  await panel().getByRole('tab', { name: /^Notes\s*1/ }).waitFor();
  assert.match(await selectedTab(), /^Overview/);
  await page.keyboard.press('l');
  await until(async () => (await selectedTab()).startsWith('Links'), 'l did not open Links');
});

test('an answer is saved as a note, moves the ticket to in-progress and empties the question', async () => {
  const id = asking('answered');
  await openPanel(id);
  assert.match(await selectedTab(), /^Overview/);
  assert.equal(await laneChoice().inputValue(), 'in-progress');
  assert.equal(await answerButton().isDisabled(), true, 'nothing typed yet');
  await answerField().fill('green, once');
  await answerButton().dblclick();
  await onDisk(id, 'in-progress');
  await until(() => !show(id).question, 'the question stayed');
  await page.waitForTimeout(500);
  assert.equal(written(id, 'green, once'), 1);
  assert.equal(written(id, 'Question was: Blue or green?'), 1);
});

test('a lost answer keeps the text and the lane; one for a ticket moved meanwhile is refused and not moved', async () => {
  const id = asking('lost answer');
  await openPanel(id);
  await answerField().fill('keep me');
  await laneChoice().selectOption('todo');
  await page.route('**/tickets/*/move', (r) => r.abort());
  await answerButton().click();
  await questionBox().getByRole('alert').waitFor();
  assert.equal(await answerField().inputValue(), 'keep me');
  assert.equal(await laneChoice().inputValue(), 'todo');
  // A tab change and closing the panel keep the text.
  await tab('Notes');
  await panel().getByRole('button', { name: 'Close panel' }).click();
  await openPanel(id);
  assert.equal(await answerField().inputValue(), 'keep me');
  await page.unrouteAll();
  await page.route('**/tickets/*/move', async (r) => {
    jaira('move', id, '--to', 'backlog');
    await r.continue();
  });
  await answerButton().click();
  await panel().getByText('it is in backlog now, not human').first().waitFor();
  assert.equal(show(id).status, 'backlog');
  assert.equal(written(id, 'keep me'), 0);
});

test('a question asked while the answer was on its way stays', async () => {
  const id = asking('asked again');
  await openPanel(id);
  await page.route('**/tickets/*/move', async (r) => {
    const response = await r.fetch();
    jaira('set', id, 'question=and now?');
    await r.fulfill({ response });
  });
  await answerField().fill('green');
  await answerButton().click();
  await onDisk(id, 'in-progress');
  await questionBox().getByText('and now?').waitFor();
  assert.equal(show(id).question, 'and now?');
});

test('a waiting ticket with no box still says what it waits for', async () => {
  const id = asking('question gone');
  jaira('set', id, 'question=');
  await openPanel(id);
  await panel().getByText('waiting on your answer').waitFor();
  assert.equal(await questionBox().count(), 0);
});

test('a board without in-progress asks for a lane, and offers its own lanes', async (t) => {
  boardTwo(t);
  rmSync(join(repo, '.jaira', 'boards', 'two', 'lanes', 'in-progress.md'));
  const id = ticket('other board');
  jaira('set', id, 'question=which lane?');
  jaira('set', id, 'board=two');
  await address(id);
  await answerField().fill('that one');
  assert.equal(await laneChoice().inputValue(), '');
  assert.equal(await answerButton().isDisabled(), true);
  assert.equal(await laneChoice().locator('option[value="in-progress"]').count(), 0);
  // The board on screen drops the ticket with its next answer.
  await until(() => panel().getByRole('button', { name: /^Move/ }).isDisabled(), 'Move stayed on for a ticket of another board');
  await laneChoice().selectOption('todo'); // the lane it is in: a note, no move
  await answerButton().click();
  await until(() => !show(id).question, 'the question stayed');
  assert.equal(show(id).status, 'todo');
  assert.equal(written(id, 'that one'), 1);
});

test('a ticket parked in a lane only its own board has still shows why', async (t) => {
  boardTwo(t);
  const lanes = join(repo, '.jaira', 'boards', 'two', 'lanes');
  const parked = readFileSync(join(lanes, 'blocked.md'), 'utf8').replace('id: blocked', 'id: on-hold').replace('name: Blocked', 'name: On hold');
  writeFileSync(join(lanes, 'on-hold.md'), parked);
  const id = ticket('parked elsewhere');
  jaira('set', id, 'board=two');
  jaira('move', id, '--to', 'on-hold', '--reason', 'no key yet');
  await address(id);
  await panel().getByText('blocked no key yet').waitFor();
});

test('the lane picked for an answer or a Give back stays with the text', async () => {
  const id = asking('picked lane');
  const other = ticket('picked lane, other', 'signoff');
  // Its walk through In Progress widens and thins that lane: a card clicked meanwhile slides from under the pointer.
  await inLane(other, 'signoff');
  await openPanel(id);
  await answerField().fill('later');
  await laneChoice().selectOption('todo');
  const giveBack = () => signoffBox().getByRole('button', { name: 'Give back' }).click();
  const choice = () => asked('Give back').getByRole('combobox');
  await openPanel(other);
  await giveBack();
  await choice().selectOption('todo');
  await closeAsked('Give back');
  await giveBack();
  assert.equal(await choice().inputValue(), 'todo');
  await closeAsked('Give back');
  await openPanel(id);
  assert.equal(await laneChoice().inputValue(), 'todo');
  await answerButton().click();
  await onDisk(id, 'todo');
  // An answer that landed leaves no choice behind for the next question.
  jaira('set', id, 'question=and now?');
  await questionBox().getByText('and now?').waitFor();
  assert.equal(await laneChoice().inputValue(), 'in-progress');
  // Another question in place of the old one starts afresh, the text stays.
  await answerField().fill('not yet');
  await laneChoice().selectOption('todo');
  jaira('set', id, 'question=or this?');
  await questionBox().getByText('or this?').waitFor();
  assert.equal(await laneChoice().inputValue(), 'in-progress');
  assert.equal(await answerField().inputValue(), 'not yet');
  // A discarded text takes its lane with it.
  await openPanel(other);
  await giveBack();
  await asked('Give back').getByRole('textbox', { name: 'What is still open' }).fill('dropped');
  await closeAsked('Give back');
  await panel().getByRole('region', { name: 'Unsaved text' }).getByRole('button', { name: 'Discard' }).click();
  await giveBack();
  assert.equal(await choice().inputValue(), 'in-progress');
  // So does one emptied by hand.
  await choice().selectOption('todo');
  const open = asked('Give back').getByRole('textbox', { name: 'What is still open' });
  await open.fill('dropped');
  await open.fill('');
  await closeAsked('Give back');
  await giveBack();
  assert.equal(await choice().inputValue(), 'in-progress');
  await closeAsked('Give back');
});

test('Give back keeps its text on Escape, shows a refusal in the dialog and moves with the note', async () => {
  const id = ticket('given back', 'signoff');
  await openPanel(id);
  const give = () => signoffBox().getByRole('button', { name: 'Give back' }).click();
  const open = () => asked('Give back').getByRole('textbox', { name: 'What is still open' });
  await give();
  assert.equal(await asked('Give back').getByRole('combobox').inputValue(), 'in-progress');
  await open().fill('the edge is missing');
  await page.keyboard.press('Escape');
  await asked('Give back').waitFor({ state: 'detached' });
  assert.equal(await panel().count(), 1);
  const unsaved = panel().getByRole('textbox', { name: 'Unsaved give back note' });
  assert.equal(await unsaved.inputValue(), 'the edge is missing');
  await give();
  assert.equal(await open().inputValue(), 'the edge is missing');
  await page.route('**/tickets/*/move', (r) => r.fulfill({ status: 409, json: { error: 'not today' } }));
  await asked('Give back').getByRole('button', { name: 'Give back' }).click();
  await asked('Give back').getByRole('alert').getByText('not today').waitFor();
  assert.equal(show(id).status, 'signoff');
  await page.unrouteAll();
  await asked('Give back').getByRole('button', { name: 'Give back' }).click();
  await onDisk(id, 'in-progress');
  assert.equal(written(id, 'the edge is missing'), 1);
});

test('Reject and Delete of a ticket moved while the dialog was open do nothing; typed text can be discarded', async () => {
  const id = ticket('moved under the dialog');
  await openPanel(id);
  await more('Reject…');
  await asked('Reject').getByLabel('Reason to reject').fill('duplicate');
  jaira('move', id, '--to', 'backlog');
  await inLane(id, 'backlog');
  await asked('Reject').getByRole('button', { name: 'Reject', exact: true }).click();
  await asked('Reject').getByRole('alert').getByText('it is in backlog now, not todo').waitFor();
  assert.ok(onBoard(id));
  await closeAsked('Reject');
  await panel().getByRole('region', { name: 'Unsaved text' }).getByRole('button', { name: 'Discard' }).click();
  await panel().getByRole('region', { name: 'Unsaved text' }).waitFor({ state: 'detached' });
});

test('a accepts, R and X open their dialogs, and none of them from a field or the open menu', async () => {
  const id = ticket('by keys', 'signoff');
  await openPanel(id);
  await tab('Notes');
  await panel().getByLabel('New note').click();
  for (const k of ['a', 'R', 'X']) await page.keyboard.press(k);
  assert.equal(await panel().getByLabel('New note').inputValue(), 'aRX');
  await panel().getByLabel('New note').fill('');
  await panel().getByRole('button', { name: 'More actions' }).click();
  await page.keyboard.press('a');
  await page.keyboard.press('Escape'); // the menu, not the panel
  assert.equal(await panel().count(), 1);
  assert.equal(await panel().getByRole('button', { name: 'Archive' }).count(), 0);
  assert.equal(show(id).status, 'signoff');
  for (const [k, name] of [['R', 'Reject'], ['X', 'Delete']]) {
    await page.keyboard.press(k);
    await asked(name).waitFor();
    await page.keyboard.press('Escape');
    await asked(name).waitFor({ state: 'detached' });
    assert.equal(await panel().count(), 1);
  }
  await page.keyboard.press('a');
  await onDisk(id, 'done');
});

test('a dialog asked for before the close event of the last one arrives still opens', async () => {
  const id = ticket('asked again', 'signoff');
  await openPanel(id);
  for (const [first, firstName, next, nextName] of [['R', 'Reject', 'X', 'Delete'], ['X', 'Delete', 'R', 'Reject'], ['R', 'Reject', 'R', 'Reject']]) {
    await page.keyboard.press(first);
    await asked(firstName).waitFor();
    // Close and the next key in one task: the close event is still on its way.
    await page.evaluate((key) => {
      document.querySelector<HTMLDialogElement>('dialog[open]')!.close();
      window.dispatchEvent(new KeyboardEvent('keydown', { key }));
    }, next);
    await asked(nextName).waitFor();
    await page.keyboard.press('Escape');
    await until(async () => (await modal().count()) === 0, 'Escape left the dialog open');
  }
});

test('a checklist box steps todo, doing, done; two fast presses end on done; superseded can be set', async () => {
  const id = ticket('boxes');
  await openPanel(id);
  const box = panel().getByRole('checkbox', { name: 'Done when item 1 state' });
  await box.click();
  await box.click();
  await until(() => show(id).dod_items[0].state === 'done', 'two presses did not end on done');
  await page.waitForTimeout(500);
  assert.equal(show(id).dod_items[0].state, 'done');
  assert.equal(await box.getAttribute('aria-checked'), 'true');
  await panel().getByRole('button', { name: 'Superseded: Done when item 1' }).click();
  await until(() => show(id).dod_items[0].state === 'superseded', 'not superseded');
});

test('a question left on a finished ticket is not asked; one on a parked ticket is, and answering does not unpark it', async () => {
  for (const lane of ['done', 'blocked']) {
    const id = asking(`answered elsewhere, ${lane}`);
    jaira('move', id, '--to', 'todo');
    assert.equal(show(id).question, '', 'the move out of human kept the question');
    jaira('set', id, `question=still ${lane}?`);
    jaira('move', id, '--to', lane, '--reason', 'r', '--force');
    await openPanel(id);
    if (lane === 'done') {
      assert.equal(await questionBox().count(), 0, lane);
      continue;
    }
    await card(id).getByText('Asks you', { exact: true }).waitFor();
    assert.equal(await laneChoice().inputValue(), 'blocked');
    await answerField().fill('yes, still');
    await answerButton().click();
    await until(() => !show(id).question, 'the question stayed');
    assert.equal(show(id).status, 'blocked');
    assert.equal(written(id, 'Question was: still blocked?'), 1);
  }
});

test('Superseded pressed twice before the save lands ends where it started', async () => {
  const id = ticket('boxes pressed back');
  await openPanel(id);
  const release = await holdBack('PATCH', /\/dod\/1$/);
  const over = panel().getByRole('button', { name: 'Superseded: Done when item 1' });
  await over.click();
  assert.equal(await over.getAttribute('aria-pressed'), 'true');
  await over.click();
  assert.equal(await over.getAttribute('aria-pressed'), 'false');
  await release();
  // The second save goes out only once the first is answered: wait for it to land.
  await until(() => show(id).dod_items[0].state === 'todo', 'the second press never reached the disk');
});

test('a dialog cannot be cancelled while it writes, and a delete never closes another ticket', async () => {
  const id = ticket('deleted slowly');
  const other = ticket('opened meanwhile');
  await openPanel(id);
  const release = await holdBack('DELETE', new RegExp(`/tickets/${id}$`));
  await more('Delete…');
  await asked('Delete').getByRole('textbox').fill(show(id).handle);
  await asked('Delete').getByRole('button', { name: 'Delete for good' }).click();
  assert.ok(await asked('Delete').getByRole('button', { name: 'Cancel' }).isDisabled());
  await page.keyboard.press('Escape');
  await page.keyboard.press('Escape');
  await beside();
  assert.equal(await asked('Delete').count(), 1);
  // The address moves on under the dialog, as the Back button does.
  await address(show(other).handle);
  await panel().getByRole('article', { name: 'opened meanwhile' }).waitFor();
  await release();
  assert.equal(await panel().count(), 1);
});

// Every key the page takes: none may act while a dialog stands or a write runs.
async function panelKeys(id: string, what: string, dialogs: number, extra = ['Control+k']) {
  const before = { status: show(id).status, tab: await selectedTab() };
  for (const key of ['a', 'R', 'X', 'j', 'k', 'b', 'l', 'r', '?', 'S', 'L', ...extra]) await page.keyboard.press(key);
  await page.waitForTimeout(300);
  assert.equal(await page.getByRole('dialog').count(), dialogs, what);
  assert.equal(await panel().getByRole('article', { name: show(id).title }).count(), 1, what);
  assert.deepEqual({ status: show(id).status, tab: await selectedTab() }, before, what);
}

for (const [name, method, path, send] of [
  ['Give back', 'POST', /\/move$/, async () => {
    await asked('Give back').getByRole('textbox').fill('not yet');
    await asked('Give back').getByRole('button', { name: 'Give back' }).click();
  }],
  ['Reject', 'POST', /\/reject$/, async () => {
    await asked('Reject').getByLabel('Reason to reject').fill('not this');
    await asked('Reject').getByRole('button', { name: 'Reject', exact: true }).click();
  }],
  ['Delete', 'DELETE', /\/tickets\/[^/]+$/, async (handle: string) => {
    await asked('Delete').getByRole('textbox').fill(handle);
    await asked('Delete').getByRole('button', { name: 'Delete for good' }).click();
  }],
] as const) {
  test(`no page key acts behind the ${name} dialog, while it writes or after a refusal`, async () => {
    const id = ticket(`keys behind ${name}`, 'signoff');
    await inLane(ticket(`beside ${name}`, 'signoff'), 'signoff'); // on screen before a card is clicked
    await openPanel(id);
    const release = await holdBack(method, path, true);
    if (name === 'Give back') await signoffBox().getByRole('button', { name }).click();
    else await more(`${name}…`);
    await send(show(id).handle);
    await panelKeys(id, 'while writing', 1);
    await page.keyboard.press('Escape');
    assert.equal(await asked(name).count(), 1);
    await release();
    await asked(name).getByRole('alert').waitFor();
    await panelKeys(id, 'after the refusal', 1);
    await page.keyboard.press('Escape');
    await asked(name).waitFor({ state: 'detached' });
    assert.equal(await panel().count(), 1);
  });
}

test('no page key acts while an answer is on its way or after it was refused', async () => {
  const id = asking('keys during the answer');
  asking('beside the answer');
  await openPanel(id);
  const release = await holdBack('POST', /\/move$/, true);
  await answerField().fill('green');
  await answerButton().click();
  // The focus stays in the field, where Ctrl-K opens search on purpose.
  await panelKeys(id, 'while writing', 0, []);
  await page.keyboard.press('Escape');
  assert.equal(await panel().count(), 1);
  await release();
  await questionBox().getByRole('alert').waitFor();
  await panelKeys(id, 'after the refusal', 0, []);
});

test('the m hint stands only where m moves', async () => {
  const id = ticket('hint');
  await openPanel(id);
  const move = panel().getByRole('button', { name: /^Move/ });
  assert.equal(await move.locator('.kbd').count(), 1);
  // Epics is another page, with the same panel beside it.
  await page.evaluate(() => (location.hash = location.hash.replace('/board?', '/epics?')));
  await move.waitFor();
  assert.equal(await move.locator('.kbd').count(), 0);
});

test('a typed note and a refused save survive a tab change, and the tab says so', async () => {
  const id = ticket('survives tabs');
  await openPanel(id);
  await page.route('**/tickets/*', (r) =>
    r.request().method() === 'PATCH' ? r.fulfill({ status: 500, json: { error: 'disk full' } }) : r.continue());
  await panel().getByLabel('Goal', { exact: true }).fill('not saved');
  await tab('Notes'); // the press leaves the box, which saves
  await panel().getByRole('tab', { name: /^Overview.*unsaved/ }).waitFor();
  await panel().getByLabel('New note').fill('half typed');
  await tab('Links');
  await panel().getByRole('tab', { name: /^Notes.*unsaved/ }).waitFor();
  await tab('Notes');
  assert.equal(await panel().getByLabel('New note').inputValue(), 'half typed');
  await tab('Overview');
  await panel().getByText('Not saved: disk full').waitFor();
  assert.equal(await panel().getByLabel('Goal', { exact: true }).inputValue(), 'not saved');
});

test('the decision is in view without scrolling, on a screen and a phone', async (t) => {
  t.after(() => page.setViewportSize({ width: 4200, height: 1000 }));
  const title = 'a long title '.repeat(23);
  const long = Array.from({ length: 60 }, (_, i) => `line ${i}`).join('\n');
  const sign = ticket(title, 'signoff');
  jaira('set', sign, `review-verdict=${long}`);
  const ask = asking(title, long);
  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await page.setViewportSize({ width, height });
    for (const [id, parts] of [
      [sign, () => [signoffBox().getByRole('button', { name: 'Accept' }), signoffBox().getByRole('button', { name: 'Give back' })]],
      [ask, () => [answerField(), answerButton()]],
    ] as const) {
      await address(id);
      for (const part of parts()) {
        await part.waitFor();
        const b = (await part.boundingBox())!;
        assert.ok(b.y >= 0 && b.y + b.height <= height, `${width}x${height}: out of view at ${b.y}`);
      }
    }
  }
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
  assert.equal(await dialog().locator('.refuse').count(), 2);
  assert.equal(await dialog().getByText('moved', { exact: true }).count(), 1);
  assert.equal(show(ids[0]).status, 'todo');
  await inLane(ids[0], 'todo');
  await dialog().getByLabel('Question for the person').fill('for both');
  await button('Move it').click();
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
  assert.equal(await picker().evaluate((d) => getComputedStyle(d).borderTopLeftRadius), '12px', 'the shared dialog frame');
  assert.equal(await page.evaluate(() => document.activeElement?.getAttribute('aria-current')), 'true');
  await page.keyboard.press('k'); // todo is preselected; two up is backlog
  await page.keyboard.press('ArrowUp');
  await page.keyboard.press('Enter');
  await onDisk(id, 'backlog');
  await picker().waitFor({ state: 'detached' });
});

test('a move of several cards names those it left out', async () => {
  const gone = ticket('left out', 'in-progress');
  const stays = ticket('goes along', 'in-progress');
  await pick(gone);
  await pick(stays);
  await page.keyboard.press('m');
  await picker().waitFor();
  jaira('archive', gone);
  await card(gone).waitFor({ state: 'detached' });
  await picker().getByRole('button', { name: 'Backlog' }).click();
  await onDisk(stays, 'backlog');
  await dialog().getByRole('listitem').filter({ hasText: gone.slice(-6) }).filter({ hasText: 'Not moved: the board changed meanwhile' }).waitFor();
  await dialog().getByRole('listitem').filter({ hasText: 'goes along' }).filter({ hasText: 'moved' }).waitFor();
});

test('a held Enter runs no search row and picks no lane', async () => {
  const id = ticket('not by a held key');
  await inLane(id, 'todo');
  await sidebar().getByRole('button', { name: 'Search', exact: true }).focus();
  await page.keyboard.down('Enter');
  await search().getByRole('heading', { name: 'Recently touched' }).waitFor();
  await page.keyboard.down('Enter'); // a repeat
  await page.keyboard.down('ArrowDown');
  await page.keyboard.down('ArrowDown'); // arrows may repeat
  await search().getByRole('option').nth(2).and(page.locator('[aria-selected="true"]')).waitFor();
  await search().getByRole('option').first().focus();
  await page.keyboard.down('Enter');
  await page.keyboard.up('Enter');
  await page.keyboard.up('ArrowDown');
  assert.equal(await search().count(), 1);
  assert.doesNotMatch(page.url(), /ticket=/);
  await page.keyboard.press('Escape');

  // Held on the panel's Move button: the picker opens and stays.
  await openPanel(id);
  await panel().getByRole('button', { name: 'Move', exact: true }).focus();
  await page.keyboard.down('Enter');
  await picker().waitFor();
  await page.keyboard.down('Enter');
  await page.keyboard.up('Enter');
  assert.equal(await picker().count(), 1);
  assert.deepEqual(sent, []);
});

// A click in the dimmed page beside a dialog, and one on its own padding.
const beside = () => page.mouse.click(5, 500);
async function inside(dlg: Locator) {
  const b = (await dlg.boundingBox())!;
  await page.mouse.click(b.x + 4, b.y + 4);
}

const clickSearch = () => sidebar().getByRole('button', { name: 'Search', exact: true }).click();

test('a click beside a popup that holds nothing typed closes it, a click inside does not', async () => {
  const id = ticket('light dismiss');
  jaira('tag', id, 'beside');
  await page.reload();
  await inLane(id, 'todo');
  const opened: [string, () => Promise<void>][] = [
    ['Search all repositories', clickSearch],
    ['Filters', () => page.getByRole('button', { name: /^Filters/ }).click()],
    ['Filters', () => page.keyboard.press('M')],
    ['Filters', () => page.keyboard.press('t')],
    ['Filters', () => page.keyboard.press('u')],
    ['Key map', () => page.keyboard.press('?')],
    ['Move to lane', async () => {
      await card(id).getByRole('button').focus();
      await page.keyboard.press('m');
    }],
  ];
  for (const [name, open] of opened) {
    const dlg = page.getByRole('dialog', { name, exact: true });
    await open();
    await dlg.waitFor();
    await inside(dlg);
    await page.waitForTimeout(100);
    assert.equal(await dlg.count(), 1, `a click inside closed ${name}`);
    await beside();
    // Off the page, not only closed: a key pressed between the two is undone by the close event.
    await until(async () => (await page.locator('dialog').count()) === 0, `a click beside left ${name} open`);
  }
  // A tick applies at once; a press beside then only closes.
  await page.keyboard.press('t');
  const menu = page.getByRole('dialog', { name: 'Filters' });
  await menu.getByRole('checkbox', { name: 'beside' }).click();
  await until(() => decodeURIComponent(page.url()).includes('tag:beside'), 'the tick did not reach the address');
  await beside();
  await menu.waitFor({ state: 'detached' });
  assert.match(decodeURIComponent(page.url()), /tag:beside/);
  assert.equal(show(id).status, 'todo');
});

test('a tap beside a popup closes it and presses nothing under it', async () => {
  const touch = await browser.newPage({ viewport: { width: 1200, height: 800 }, hasTouch: true });
  try {
    await touch.goto(url);
    const theme = touch.getByRole('button', { name: /^Theme/ });
    const before = await theme.innerText();
    const b = (await theme.boundingBox())!;
    for (const [name, key] of [['Search all repositories', 'Control+k'], ['Filters', 't'], ['Key map', '?']]) {
      await touch.locator('section.lane').first().waitFor();
      await touch.keyboard.press(key);
      const dlg = touch.getByRole('dialog', { name, exact: true });
      await dlg.waitFor();
      await touch.touchscreen.tap(b.x + b.width / 2, b.y + b.height / 2);
      await dlg.waitFor({ state: 'detached' });
      await touch.waitForTimeout(300);
      assert.equal(await theme.innerText(), before, `the tap beside ${name} pressed the button under it`);
    }
  } finally {
    await touch.close();
  }
});

test('a text selection dragged out of the search popup keeps it open', async () => {
  await clickSearch();
  const dlg = page.getByRole('dialog', { name: 'Search all repositories', exact: true });
  const box = dlg.getByRole('textbox');
  await box.fill('select me');
  const b = (await box.boundingBox())!;
  await page.mouse.move(b.x + 40, b.y + b.height / 2);
  await page.mouse.down();
  await page.mouse.move(5, 500, { steps: 4 });
  await page.mouse.up();
  await page.waitForTimeout(200);
  assert.equal(await box.inputValue(), 'select me');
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
  await card(id).hover();
  await page.mouse.down();
  await stage('nowhere').hover();
  await stage('nowhere').hover();
  await page.mouse.up();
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
  await filed.getByText(/^Filed \d/).waitFor();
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
  await tab('Notes');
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
  await tab('Notes');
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
  await tab('Overview');
  await panel().getByRole('button', { name: 'Change epics' }).click();
  await panel().getByRole('checkbox', { name: 'held-epic' }).click();
  await joined;
  await page.waitForTimeout(500);
  await page.keyboard.press('Escape'); // closes the picker
  assert.equal(await unqueued().count(), 1, 'an epic write is not the ticket\'s');
  await page.unrouteAll();
  jaira('archive', id);
  await more('Restore');
  await until(() => onBoard(id), 'not restored');
  await tab('Notes');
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
  const remove = async () => {
    await more('Delete…');
    await asked('Delete').getByRole('textbox', { name: /to delete$/ }).fill(show(id).handle);
    await asked('Delete').getByRole('button', { name: 'Delete for good' }).click();
  };
  await remove();
  await unqueued().waitFor();
  await page.waitForTimeout(500);
  assert.equal(await panel().getByRole('article', { name: 'held delete' }).count(), 1);
  await page.unrouteAll();
  await remote(id);
  await remove();
  await panel().waitFor({ state: 'detached' });
  assert.equal(onBoard(id), false);
});

test('a follow-up that could not be queued is made once and opens with the warning', async () => {
  const id = ticket('held source', 'signoff');
  await open(id);
  await unqueue('follow', /\/tickets$/, '', 'POST');
  await more('Raise follow-up');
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
  assert.equal(await button('Move anyway').count(), 0);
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

test('the lane picker judges by the board as it is now, and sends the lane seen', async () => {
  const note = () => picker().getByRole('button').filter({ hasText: 'it is here' });
  const open = async (id: string) => {
    await card(id).getByRole('button').focus();
    await page.keyboard.press('m');
    await picker().waitFor();
    assert.match(await note().innerText(), /Todo/);
  };
  // Moved away from the target, then to it: the mark follows, the pick is sent
  // with the lane seen and the server says where the ticket is.
  for (const [to, target] of [['backlog', 'Todo'], ['backlog', 'Backlog']]) {
    const id = ticket(`moved under the picker, then ${target}`);
    await inLane(id, 'todo');
    await open(id);
    jaira('move', id, '--to', to);
    await inLane(id, to);
    await until(async () => /Backlog/.test(await note().innerText()), 'the mark stayed in the old lane');
    sent = [];
    await picker().getByRole('button', { name: target }).click();
    await elsewhere(id, 'backlog');
    assert.deepEqual(sent.map((b) => b.from), [{ [id]: 'todo' }]);
    assert.doesNotMatch(await page.locator('body').innerText(), /already in/);
    await button('Close').click();
  }
  // Two cards, one moved out of the target: it is named, not dropped.
  const out = ticket('left the target');
  const goes = ticket('goes to the target', 'backlog');
  await inLane(out, 'todo');
  await pick(out);
  await pick(goes);
  await page.keyboard.press('m');
  await picker().waitFor();
  jaira('move', out, '--to', 'backlog');
  await inLane(out, 'backlog');
  await picker().getByRole('button', { name: 'Todo' }).click();
  await onDisk(goes, 'todo');
  await dialog().getByRole('listitem').filter({ hasText: 'left the target' }).filter({ hasText: 'it is in backlog now' }).waitFor();
  assert.equal(show(out).status, 'backlog');
});

test('a refusal left open says where its ticket has gone', async () => {
  const id = ticket('gone under the refusal');
  await inLane(id, 'todo');
  await drag(id, 'human');
  await dialog().waitFor();
  jaira('move', id, '--to', 'backlog');
  await dialog().getByText('It is in Backlog now.').waitFor();
  jaira('archive', id);
  await dialog().getByText('It is not on the board now.').waitFor();
});

test('a move still out does not say where the ticket is, whether it is then refused or fails', async () => {
  for (const [i, end] of ['refused', 'failed'].entries()) {
    const id = ticket(`held retry ${end}`);
    await inLane(id, 'todo');
    await drag(id, 'human');
    await dialog().waitFor();
    await dialog().getByLabel('Question for the person').fill('which?');
    let release = () => {};
    const gate = new Promise<void>((r) => (release = r));
    await page.route('**/tickets/move', async (r) => {
      await gate;
      if (i) await r.abort();
      else await r.fulfill({ json: { results: [{ id, moved: false, status: 409, error: 'not today' }] } });
    });
    await button('Move it').click();
    await inLane(id, 'human');
    assert.equal(await dialog().getByText(/It is in .* now/).count(), 0);
    release();
    await dialog().getByText('not today').or(dialog().getByRole('alert')).first().waitFor();
    await inLane(id, 'todo');
    assert.equal(await dialog().getByText(/It is in .* now/).count(), 0);
    await page.unroute('**/tickets/move');
    await button('Leave it there').click();
  }
});

test('Retry after another session moved the ticket writes nothing', async () => {
  const id = ticket('retried late');
  await drag(id, 'human');
  await dialog().getByLabel('Question for the person').fill('too late?');
  jaira('move', id, '--to', 'in-progress');
  await button('Move it').click();
  await elsewhere(id, 'in-progress');
  assert.equal(show(id).question, '');
});

test('Force after another session moved the ticket does not undo that move', async () => {
  const id = ticket('forced late', 'in-progress');
  await drag(id, 'signoff');
  await button('Move anyway').click();
  jaira('move', id, '--to', 'backlog');
  await override().click();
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
  await dialog().locator('.refuse').waitFor();
  assert.equal(await button('Move it').count() + (await button('Move anyway').count()), 0);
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
  await dialog().getByLabel('Question for the person').waitFor();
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
  // The conflict is still there after a tab change.
  await tab('Links');
  await panel().getByRole('tab', { name: /^Overview.*unsaved/ }).waitFor();
  await tab('Overview');
  await panel().getByRole('button', { name: 'Write mine' }).click();
  await until(() => show(id).goal === 'g typed', 'the picked text was not written');
  assert.equal(show(id).status, 'backlog', 'the save keeps the move');
});

// With the filter and the key map beside the drag.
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
  await dialog().getByLabel('Question for the person').waitFor();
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

// Epics live on a remote's refs: a bare one, and a 'jaira web' of its own that
// has it from its start.
async function withRemote(t: TestContext): Promise<string> {
  const bare = mkdtempSync(join(root, 'remote-'));
  run('git', 'init', '-q', '--bare', bare);
  run('git', 'remote', 'add', 'origin', bare);
  t.after(() => run('git', 'remote', 'remove', 'origin'));
  run('git', 'push', '-q', 'origin', 'HEAD');
  const [own, at] = await serve();
  t.after(() => own.kill());
  await page.goto(at);
  await page.locator('section.lane').first().waitFor();
  return at;
}

const create = () => page.getByRole('dialog', { name: 'Create epic' });
const nameBox = () => create().getByLabel('Name', { exact: true });
const goalBox = () => create().getByLabel(/What it should achieve/);
const send = () => create().getByRole('button', { name: 'Create epic' });
const headerCreate = () => page.locator('header').getByRole('button', { name: 'Create epic' });
async function createNamed(name: string) {
  await headerCreate().click();
  await nameBox().fill(name);
  await goalBox().fill('a goal');
  await send().click();
  await create().waitFor({ state: 'detached' });
}
const sheet = (name: string) => page.locator(`article[data-epic="${name}"]`);
const epicRow = (name: string, title: string) => sheet(name).locator('li.mini').filter({ hasText: title });
// An epic's ticket list starts folded.
async function unfold(name: string) {
  const list = sheet(name).locator('details.members');
  await list.waitFor();
  if ((await list.getAttribute('open')) === null) await list.locator(':scope > summary').click();
}
const loose = () => page.locator('section').filter({ has: page.getByRole('heading', { name: 'In no epic' }) });
const members = (name: string) => jaira('epic', 'show', name);
// A drag that starts on the title, which takes no pointer itself: the row does.
async function dragTitle(row: Locator, to: Locator) {
  // One read: a list that moves between two reads puts the point on the row beside.
  const sourcePosition = await row.evaluate((li) => {
    const [r, title] = [li.getBoundingClientRect(), li.querySelector('.title')!.getBoundingClientRect()];
    return { x: title.x - r.x + 4, y: title.y - r.y + title.height / 2 };
  });
  await row.dragTo(to, { sourcePosition });
}

test('n and the header open Create epic, and nothing typed is lost', async (t) => {
  assert.equal(await page.getByRole('button', { name: /New ticket|New epic/ }).count(), 0);
  // No remote yet: the dialog says so and keeps the text.
  await page.getByRole('button', { name: 'Epics' }).click();
  await headerCreate().waitFor();
  await page.keyboard.press('n');
  await nameBox().fill('No Remote');
  assert.equal(await send().isDisabled(), true);
  await goalBox().fill('a goal');
  await send().click();
  await create().getByRole('alert').filter({ hasText: 'jaira share' }).waitFor();
  assert.equal(await nameBox().inputValue(), 'No Remote');
  await create().getByRole('button', { name: 'Cancel' }).click();

  await withRemote(t);
  await page.getByRole('button', { name: 'Epics' }).click();
  await headerCreate().waitFor();
  await page.keyboard.press('n');
  await nameBox().fill('Pay  Later');
  await create().getByText('Short name: pay-later').waitFor();
  await goalBox().fill('pay after delivery');
  await send().click();
  await sheet('pay-later').getByRole('heading', { name: 'Pay  Later' }).waitFor();
  await sheet('pay-later').getByText('No tickets yet. Your teamlead proposes them.').waitFor();
  assert.ok(jaira('epic', 'ls').includes('pay-later'));

  // n on the Epics page: a taken name is refused and both texts stay.
  await page.keyboard.press('n');
  await nameBox().fill('pay later');
  await goalBox().fill('again');
  await send().click();
  await create().getByRole('alert').filter({ hasText: 'The short name pay-later is taken' }).waitFor();
  // The button was disabled meanwhile: no page key works under the dialog.
  await page.keyboard.press('Shift+L');
  assert.equal(new URL(page.url()).pathname.includes('roadmap'), false);
  assert.equal(await page.locator('.ms-frame, #set-days').count(), 0);
  assert.equal(await nameBox().inputValue(), 'pay later');
  assert.equal(await goalBox().inputValue(), 'again');

  // A request that does not arrive.
  await page.route(/\/epics$/, (r) => (r.request().method() === 'POST' ? r.abort() : r.continue()));
  await send().click();
  await create().getByRole('alert').filter({ hasText: 'jaira web did not answer' }).waitFor();
  await create().getByRole('alert').filter({ hasText: 'may already exist' }).waitFor();
  assert.equal(await goalBox().inputValue(), 'again');
  await page.unrouteAll();
  await page.route(/\/epics$/, (r) => (r.request().method() === 'POST' ? r.fulfill({ status: 200, body: '{"cut' }) : r.continue()));
  await send().click();
  await create().getByRole('alert').filter({ hasText: /broke off.*may already exist/ }).waitFor();
  await page.unrouteAll();
  await page.keyboard.press('Escape');
  await create().waitFor({ state: 'detached' });

  // While the write runs it is sent once and the dialog stays.
  await headerCreate().click();
  // A name with letters outside Latin asks for the short name.
  await nameBox().fill('Оплата');
  await goalBox().fill('a goal');
  assert.equal(await send().isDisabled(), true);
  await create().getByLabel('Short name', { exact: true }).fill('oplata');
  let posts = 0;
  let release = () => {};
  const held = new Promise<void>((done) => (release = done));
  await page.route(/\/epics$/, async (r) => {
    if (r.request().method() !== 'POST') return r.continue();
    posts++;
    await held;
    await r.continue();
  });
  await send().click();
  await until(() => create().getByRole('button', { name: 'Cancel' }).isDisabled(), 'Cancel is live during a create');
  await page.keyboard.press('Shift+S');
  await nameBox().press('Enter');
  await page.keyboard.press('Escape');
  await page.keyboard.press('Escape');
  await page.waitForTimeout(300);
  assert.equal(await create().count(), 1);
  assert.equal(await page.locator('#set-days').count(), 0);
  assert.equal(posts, 1);
  release();
  await sheet('oplata').waitFor();
  assert.equal(await create().count(), 0);
});

// The create button of each page, and the ticket form.
const anyCreate = () => page.locator('header').getByRole('button', { name: /^Create/ });
const newTicket = () => page.getByRole('dialog', { name: 'Create ticket' });
const ticketButton = () => newTicket().getByRole('button', { name: 'Create ticket' });
const field = (name: RegExp) => newTicket().getByRole('textbox', { name });
const FIELDS: [RegExp, string][] = [[/^Title/, 't'], [/^Goal/, 'g'], [/^Context/, 'c'], [/^Done when/, 'd']];
const typeTicket = async (title: string, box = field) => {
  for (const [name, text] of FIELDS) await box(name).fill(name.source === '^Title' ? title : text);
};
async function fillTicket(title: string) {
  await page.locator('header').getByRole('button', { name: 'Create ticket' }).click();
  await typeTicket(title);
}
const idOf = (title: string) => {
  const found = (JSON.parse(jaira('list', '--json')).tickets as { id: string; title: string }[]).filter((t) => t.title === title);
  assert.equal(found.length, 1, `tickets named ${title}`);
  return found[0]!.id;
};
const TICKETS = /\/repos\/[^/]+\/tickets$/;

test('each page offers what it shows by button, n, key list and command, or nothing', async (t) => {
  await home();
  const search = page.getByRole('dialog', { name: 'Search' });
  const keys = page.getByRole('dialog', { name: 'Key map' });
  // A closed dialog leaves the accessibility tree before its close event runs,
  // and that event would shut the dialog opened next: wait for the element.
  const gone = () => until(async () => (await page.locator('dialog[aria-label]').count()) === 0, 'a dialog is still there');
  for (const [view, label] of [['board', 'Create ticket'], ['epics', 'Create epic'], ['roadmap', 'Create milestone'], ['logbook', ''], ['settings', ''], ['notes', '']] as const) {
    await openStart(view);
    await until(async () => (await anyCreate().count()) === (label ? 1 : 0), `${view}: wrong button`);
    if (label) await until(() => anyCreate().isEnabled(), `${view}: the button stays off`);
    assert.deepEqual(await anyCreate().allInnerTexts(), label ? [label] : [], view);
    await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
    await page.keyboard.press('?');
    assert.deepEqual(await keys.locator('dd').filter({ hasText: /^create / }).allInnerTexts(), label ? [label.toLowerCase()] : [], view);
    await page.keyboard.press('Escape');
    await gone();
    await page.keyboard.press('Control+k');
    await search.getByRole('option', { name: /Show the keys/ }).waitFor();
    const offered = await search.getByRole('option', { name: /^Create/ }).allInnerTexts();
    assert.deepEqual(offered.map((x) => x.split('\n')[0]!.trim()), label ? [label] : [], view);
    await page.keyboard.press('Escape');
    await gone();
    await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
    await page.keyboard.press('n');
    if (label) {
      // The roadmap's own dialog has no name; its heading says what it makes.
      await page.locator('dialog[open]').getByRole('heading', { name: label }).waitFor();
      await until(async () => (await page.locator('dialog[open] input:focus').count()) === 1, `${view}: the first field has no focus`);
      await page.keyboard.press('Escape');
    } else await page.waitForTimeout(300);
    await until(async () => (await page.locator('dialog[open]').count()) === 0, `${view}: a dialog is left open`);
  }
});

test('a ticket made on the board needs every field, shows under a filter and can leave the backlog', async (t) => {
  const tagged = ticket('has a tag');
  jaira('tag', tagged, 'newtag');
  const at = await withRemote(t);
  jaira('epic', 'create', 'into-me', '--description', 'd');
  await page.goto(`${at}?repo=${new URL(page.url()).hash.split('/')[1]}#/${new URL(page.url()).hash.split('/')[1]}/board?q=nothing-matches-this`);
  await page.getByRole('heading', { name: 'No ticket matches' }).waitFor();
  await page.locator('header').getByRole('button', { name: 'Create ticket' }).click();
  await newTicket().getByText("Still missing: title, goal, context, a 'Done when' line.").waitFor();
  assert.equal(await newTicket().getByRole('combobox', { name: 'Assignee' }).inputValue(), 'e2e');
  await field(/^Title/).fill('made here');
  await field(/^Goal/).fill('   ');
  await field(/^Context/).fill('Grüße "quoted"\nsecond line');
  await field(/^Done when/).fill('\n  \n');
  await newTicket().getByText("Still missing: goal, a 'Done when' line.").waitFor();
  assert.ok(await ticketButton().isDisabled());
  await field(/^Goal/).fill('a goal');
  await field(/^Done when/).fill('one\n\ntwo');
  await newTicket().getByRole('checkbox', { name: 'newtag' }).check();
  await newTicket().getByRole('combobox', { name: 'Epic' }).selectOption('into-me');
  await ticketButton().click();
  await newTicket().waitFor({ state: 'detached' });
  await panel().getByRole('article').waitFor();
  const id = idOf('made here');
  await inLane(id, 'backlog');
  const made = show(id);
  assert.deepEqual([made.assignee, made.context, made.tags, made.ready], ['e2e', 'Grüße "quoted"\nsecond line', ['newtag'], true]);
  assert.ok(members('into-me').includes(made.handle));
  jaira('move', id, '--to', 'todo');
  await inLane(id, 'todo');
  await filterBox().fill('still-nothing');
  await card(id).waitFor({ state: 'detached' });
});

test('a refused or lost create keeps the text, and two presses make one ticket', async () => {
  await home();
  await fillTicket('pressed twice');
  await page.route(TICKETS, (r) => r.fulfill({ status: 400, json: { error: 'no such thing' } }));
  await ticketButton().click();
  await newTicket().getByRole('alert').filter({ hasText: 'no such thing' }).waitFor();
  assert.equal(await newTicket().getByText('may already exist').count(), 0);
  assert.equal(await field(/^Context/).inputValue(), 'c');
  await page.unrouteAll();
  for (const lose of [(r: Route) => r.abort(), (r: Route) => r.fulfill({ status: 200, body: '{"cut' }), (r: Route) => r.fulfill({ status: 500, json: { error: 'disk' } })]) {
    await page.route(TICKETS, lose);
    await ticketButton().click();
    await newTicket().getByRole('alert').filter({ hasText: 'The ticket may already exist: look on the board' }).waitFor();
    assert.equal(await field(/^Title/).inputValue(), 'pressed twice');
    await page.unrouteAll();
  }
  let posts = 0;
  let release = () => {};
  const held = new Promise<void>((done) => (release = done));
  await page.route(TICKETS, async (r) => {
    posts++;
    await held;
    await r.continue();
  });
  await ticketButton().click();
  await until(() => newTicket().getByRole('button', { name: 'Cancel' }).isDisabled(), 'Cancel is live during a create');
  await field(/^Title/).press('Enter');
  await page.keyboard.press('Escape');
  await page.keyboard.press('Escape');
  await page.waitForTimeout(300);
  assert.equal(await newTicket().count(), 1);
  assert.equal(posts, 1);
  release();
  await newTicket().waitFor({ state: 'detached' });
  idOf('pressed twice');
});

test('a ticket not put into its epic is reported as made, with no second Create', async (t) => {
  await withRemote(t);
  jaira('epic', 'create', 'refuses', '--description', 'd');
  await fillTicket('half made');
  await newTicket().getByRole('combobox', { name: 'Epic' }).selectOption('refuses');
  await page.route(/\/epics\/refuses\/tickets$/, (r) => r.fulfill({ status: 409, json: { error: 'not today' } }));
  await ticketButton().click();
  const said = newTicket().getByRole('alert');
  await said.filter({ hasText: 'is created, but not put into refuses: not today. Set the epic in the ticket.' }).waitFor();
  assert.equal(await ticketButton().count(), 0);
  const id = idOf('half made');
  assert.ok((await said.innerText()).startsWith(show(id).handle));
  await newTicket().getByRole('button', { name: 'Open ticket' }).click();
  await newTicket().waitFor({ state: 'detached' });
  await panel().getByRole('article').waitFor();
});

test('the ticket dialog writes to the repository it was opened on', async () => {
  const { toOne, toTwo, one } = await repoTwo();
  await toOne();
  await page.evaluate((k) => (location.hash = `#/${k}/board`), one);
  await page.locator('section.lane').first().waitFor();
  await fillTicket('stays in this repo');
  await toTwo(); // the back button can change the repository under the dialog
  await ticketButton().click();
  await newTicket().waitFor({ state: 'detached' });
  await until(() => page.url().includes(`#/${one}/board`), `left on ${page.url()}`);
  idOf('stays in this repo');
});

test('a milestone from the header goes where the form says, and a predecessor gone meanwhile is refused', async () => {
  const m = await roadmaps();
  const header = () => page.locator('header').getByRole('button', { name: 'Create milestone' }).click();
  const form = () => page.locator('dialog[open]');
  const place = () => form().getByRole('combobox', { name: 'Place' });
  const after = (name: string) => (JSON.parse(jaira('milestone', 'ls', '--json')).milestones as { name: string; after?: string[] }[]).find((x) => x.name === name)!.after;
  for (const [name, choice, want] of [[`hdr-after${round}`, `After ${m.a}`, [milestoneId(m.a)]], [`hdr-lane${round}`, 'A swimlane of its own', []]] as const) {
    await header();
    await form().getByRole('heading', { name: 'Create milestone' }).waitFor();
    assert.equal(await place().inputValue(), '');
    await form().getByLabel('Name').fill(name);
    await place().selectOption({ label: choice });
    await press('Create');
    await m.bubble(name).waitFor();
    await until(async () => (await modal().count()) === 0, 'the form stayed');
    assert.deepEqual(after(name), want);
  }
  await header();
  await form().getByLabel('Name').fill(`hdr-late${round}`);
  await place().selectOption({ label: `After ${m.b}` });
  jaira('milestone', 'set', m.b, '--no-roadmap');
  await press('Create');
  await form().getByRole('alert').filter({ hasText: 'no longer on the roadmap' }).waitFor();
  assert.equal(await form().getByLabel('Name').inputValue(), `hdr-late${round}`);
  assert.ok(!jaira('milestone', 'ls').includes(`hdr-late${round}`));
});

test('at 390px all three forms fit the screen and send', async (t) => {
  await home();
  await page.setViewportSize({ width: 390, height: 500 }); // short, as with the keyboard up
  t.after(() => page.setViewportSize({ width: 4200, height: 1000 }));
  for (const [view, label, submit] of [['board', 'Create ticket', 'Create ticket'], ['epics', 'Create epic', 'Create epic'], ['roadmap', 'Create milestone', 'Create']] as const) {
    await openStart(view);
    const button = page.locator('header').getByRole('button', { name: label });
    await until(() => button.isEnabled(), `${label} stays off`);
    await button.click();
    const dlg = page.locator('dialog[open]');
    const box = (await dlg.boundingBox())!;
    assert.ok(box.x >= 0 && box.y >= 0 && box.x + box.width <= 390 && box.y + box.height <= 500, `${label}: ${JSON.stringify(box)}`);
    // At the top, above a keyboard, once it has slid in; no field small enough
    // for iOS to zoom into. The milestone form has a frame of its own.
    if (view !== 'roadmap') {
      await dlg.evaluate((d) => Promise.all(d.getAnimations().map((a) => a.finished)));
      assert.ok((await dlg.boundingBox())!.y <= 16, `${label}: not at the top`);
      assert.deepEqual(await dlg.locator('.field').evaluateAll((all) => all.filter((f) => parseFloat(getComputedStyle(f).fontSize) < 16 || f.getBoundingClientRect().height < 44).map((f) => f.outerHTML)), [], label);
    }
    assert.equal(await dlg.evaluate((d) => d.scrollWidth - d.clientWidth), 0, `${label} scrolls sideways`);
    const press = dlg.getByRole('button', { name: submit, exact: true });
    await press.scrollIntoViewIfNeeded();
    const at = (await press.boundingBox())!;
    assert.ok(at.y >= 0 && at.y + at.height <= 500, `${label}: the button is out of reach`);
    if (view === 'board') {
      for (const [name, text] of FIELDS) await field(name).fill(name.source === '^Title' ? 'from a phone' : text);
      await press.click();
      await dlg.waitFor({ state: 'detached' });
      idOf('from a phone');
      await page.keyboard.press('Escape');
    } else await page.keyboard.press('Escape');
    await until(async () => (await dlg.count()) === 0, `${label}: the dialog stayed`);
  }
});

test('through --allow-host only the board offers to create', { skip: process.env.JAIRA_E2E_BROWSER === 'firefox' }, async (t) => {
  const [own, at] = await serve(0, '--allow-host', 'jaira.test');
  t.after(() => own.kill());
  const away = await chromium.launch({ args: ['--host-resolver-rules=MAP jaira.test 127.0.0.1'] });
  t.after(() => away.close());
  const seen = await away.newPage();
  await seen.goto(at.replace('127.0.0.1', 'jaira.test'));
  await seen.locator('section.lane').first().waitFor();
  for (const view of ['board', 'epics', 'roadmap']) {
    await seen.evaluate((v) => (location.hash = location.hash.replace(/\/[a-z]+(\?.*)?$/, `/${v}`)), view);
    await seen.waitForTimeout(500);
    const offers = view === 'board' ? 1 : 0;
    assert.equal(await seen.locator('header').getByRole('button', { name: /^Create/ }).count(), offers, view);
    await seen.keyboard.press('n');
    await seen.waitForTimeout(300);
    assert.equal(await seen.locator('dialog[open]').count(), offers, view);
    if (offers) {
      // No phone is registered: what to do, and no field to type into.
      const dlg = seen.getByRole('dialog', { name: 'Create ticket' });
      await dlg.getByText("run 'jaira web device add' on the computer").waitFor();
      assert.equal(await dlg.locator('.field').count(), 0);
      assert.ok(await dlg.getByRole('button', { name: 'Create ticket' }).isDisabled());
      await seen.keyboard.press('Escape');
      await dlg.waitFor({ state: 'detached' });
    }
    await seen.keyboard.press('Control+k');
    await seen.getByRole('option', { name: /Show the keys/ }).waitFor();
    assert.equal(await seen.getByRole('option', { name: /^Create/ }).count(), offers, view);
    await seen.keyboard.press('Escape');
  }
  const empty = await freshRepo(t, 'allow-empty');
  // Not before the page lists it: an unknown address is corrected to the first repository.
  await seen.getByRole('complementary', { name: 'Navigation' }).getByRole('button', { name: /^allow-empty/ }).waitFor();
  await seen.evaluate((k) => (location.hash = `#/${k}/board`), empty.key);
  await seen.getByRole('heading', { name: 'No tickets on this board yet' }).waitFor();
  assert.equal(await seen.locator('.hollow').getByRole('button', { name: 'Create ticket' }).count(), 1);
});

test('what was typed into Create ticket survives until it is created or emptied', async (t) => {
  await home();
  const open = () => page.locator('header').getByRole('button', { name: 'Create ticket' }).click();
  const cancel = async () => {
    await newTicket().getByRole('button', { name: 'Cancel' }).click();
    await newTicket().waitFor({ state: 'detached' });
  };
  const title = 'kept, Grüße';
  await fillTicket(title);
  await field(/^Context/).fill('one\n\ntwo');
  await page.reload();
  await open();
  assert.equal(await field(/^Title/).inputValue(), title);
  assert.equal(await field(/^Context/).inputValue(), 'one\n\ntwo');
  await cancel();
  await open();
  assert.equal(await field(/^Title/).inputValue(), title);
  await page.route(TICKETS, (r) => r.fulfill({ status: 400, json: { error: 'no such thing' } }));
  await ticketButton().click();
  await newTicket().getByRole('alert').filter({ hasText: 'no such thing' }).waitFor();
  await page.unrouteAll();
  await cancel();
  await open();
  assert.equal(await field(/^Title/).inputValue(), title);
  // A refusal is not a lost answer: nothing to warn about.
  assert.equal(await newTicket().getByText('may already exist').count(), 0);
  await page.route(TICKETS, (r) => r.abort());
  await ticketButton().click();
  await newTicket().getByRole('alert').filter({ hasText: 'may already exist' }).waitFor();
  await page.unrouteAll();
  await page.reload();
  await open();
  await newTicket().getByRole('alert').filter({ hasText: 'may already exist' }).waitFor();
  // A refusal after that says nothing about the first send: the warning stays.
  await page.route(TICKETS, (r) => r.fulfill({ status: 400, json: { error: 'no such thing' } }));
  await ticketButton().click();
  await newTicket().getByRole('alert').filter({ hasText: /no such thing.*may already exist/ }).waitFor();
  await page.unrouteAll();
  await page.reload();
  await open();
  await newTicket().getByRole('alert').filter({ hasText: 'may already exist' }).waitFor();
  await cancel();

  const other = await freshRepo(t, 'draft-two');
  await other.show();
  await page.getByRole('heading', { name: 'No tickets on this board yet' }).waitFor();
  await open();
  assert.equal(await field(/^Title/).inputValue(), '');
  await cancel();

  await home();
  // An epic that is gone since the form was typed leaves it.
  await page.evaluate(() => {
    const [k, v] = Object.entries(localStorage).find(([k, v]) => k.startsWith('jaira.new-ticket:') && v)!;
    localStorage.setItem(k, JSON.stringify({ ...JSON.parse(v), epic: 'gone-since' }));
  });
  // Not read, nobody knows that it is gone: the form names where it goes.
  await page.route(/\/epics$/, (r) => r.fulfill({ status: 500, json: { error: 'no epics' } }));
  await open();
  await newTicket().getByText('The ticket goes into gone-since, as chosen before.').waitFor();
  await cancel();
  await page.unrouteAll();
  await open();
  await ticketButton().click();
  await newTicket().waitFor({ state: 'detached' });
  idOf(title);
  await page.keyboard.press('Escape');
  await open();
  assert.equal(await field(/^Title/).inputValue(), '');
  await typeTicket('emptied');
  await page.route(TICKETS, (r) => r.abort());
  await ticketButton().click();
  await newTicket().getByRole('alert').filter({ hasText: 'may already exist' }).waitFor();
  await page.unrouteAll();
  // Emptied, the form forgets the send too: what is typed next is new.
  for (const [name] of FIELDS) await field(name).fill('');
  await typeTicket('typed after emptying');
  await cancel();
  await open();
  assert.equal(await newTicket().getByText('may already exist').count(), 0);
  for (const [name] of FIELDS) await field(name).fill('');
  await cancel();
  assert.deepEqual(await page.evaluate(() => Object.entries(localStorage).filter(([k, v]) => k.startsWith('jaira.new-ticket:') && v)), []);
});

// A registered device on 'jaira web' behind a proxy with HTTPS. The passkey is the
// test's: 'jaira web device add' wants a person at a terminal. before answers a
// change instead of the server, loses drops the server's answer to one.
async function registered(t: TestContext, before: (r: Route) => Promise<boolean> = async () => false, loses = () => false) {
  const passkey = generateKeyPairSync('ec', { namedCurve: 'P-256' });
  const id = randomBytes(16).toString('base64');
  const registry = join(env.JAIRA_HOME!, 'phone');
  mkdirSync(registry, { recursive: true });
  writeFileSync(join(registry, 'phones.json'), JSON.stringify([{ name: 'e2e', host: 'board.test', id, key: passkey.publicKey.export({ type: 'spki', format: 'der' }).toString('base64'), added: new Date().toISOString() }]));
  t.after(() => rmSync(registry, { recursive: true, force: true }));
  const [own, at] = await serve(0, '--allow-host', 'board.test');
  t.after(() => own.kill());

  // WebAuthn wants HTTPS with no certificate fault: the browser's requests are
  // carried to the loopback server with the Host and Origin a proxy passes on.
  const chrome = await chromium.launch({ channel: 'chromium' });
  t.after(() => chrome.close());
  const context = await chrome.newContext({ viewport: { width: 390, height: 844 } });
  const carried: string[] = [];
  await context.route('https://board.test/**', async (route) => {
    const asked = route.request();
    const to = new URL(asked.url());
    if (to.pathname.endsWith('/events')) return route.abort();
    if (to.pathname.endsWith('/api/changes') && (await before(route))) return;
    const headers = Object.fromEntries(Object.entries(await asked.allHeaders()).filter(([k]) => !k.startsWith(':') && k !== 'accept-encoding'));
    const body = asked.postDataBuffer() ?? undefined;
    carried.push(`${asked.url()} ${body ?? ''}`);
    const got = await new Promise<{ status: number; headers: Record<string, string>; body: Buffer }>((done, fail) => {
      const r = request({ host: '127.0.0.1', port: new URL(at).port, method: asked.method(), path: to.pathname + to.search, headers: { ...headers, host: 'board.test' } }, (res) => {
        const parts: Buffer[] = [];
        res.on('data', (c) => parts.push(c));
        res.on('end', () => done({ status: res.statusCode!, headers: { 'content-type': String(res.headers['content-type']) }, body: Buffer.concat(parts) }));
      });
      r.on('error', fail);
      r.end(body);
    }).catch(() => undefined);
    // The server is gone: the test is over, and the page asks once more.
    if (!got) return void route.abort().catch(() => undefined);
    if (to.pathname.endsWith('/api/changes') && loses()) return route.abort();
    await route.fulfill(got);
  });
  const phone = await context.newPage();
  phone.setDefaultTimeout(8000);
  const cdp = await context.newCDPSession(phone);
  await cdp.send('WebAuthn.enable');
  const { authenticatorId } = await cdp.send('WebAuthn.addVirtualAuthenticator', {
    options: { protocol: 'ctap2', transport: 'internal', hasResidentKey: true, hasUserVerification: true, isUserVerified: true, automaticPresenceSimulation: true },
  });
  await cdp.send('WebAuthn.addCredential', {
    authenticatorId,
    credential: { credentialId: id, isResidentCredential: false, rpId: 'board.test', privateKey: passkey.privateKey.export({ type: 'pkcs8', format: 'der' }).toString('base64'), signCount: 0 },
  });
  return { phone, carried };
}

test('an unlocked device sees every worker in the Overview, and nobody else does', { skip: process.env.JAIRA_E2E_BROWSER === 'firefox' }, async (t) => {
  const handle = show(ticket('has a worker', 'in-progress')).handle as string;
  // As spawn.sh writes one down, run by a program that says it waits at a dialog.
  const herdr = join(root, 'herdr');
  writeFileSync(herdr, `#!/bin/sh
case "$1" in
pane) echo '{"result":{"pane":{"agent":"claude","agent_status":"blocked","tab_id":"t1"}}}' ;;
tab) echo '{"result":{"tab":{"label":"${handle}/worker"}}}' ;;
esac
`, { mode: 0o755 });
  const panes = join(repo, '.git', 'jaira', 'panes');
  mkdirSync(panes, { recursive: true });
  writeFileSync(join(panes, 'p-e2e'), `pane=p-e2e\nticket=${handle}\nlane=worker\nherdr=${herdr}\nsince=1798300000\n`);
  t.after(() => rmSync(panes, { recursive: true, force: true }));

  const { phone } = await registered(t);
  await phone.goto('https://board.test/waiting#overview');
  await phone.getByText('Unlock the page to see what runs on the computer.').waitFor();
  const unlock = phone.getByRole('button', { name: 'Unlock to decide' });
  await until(() => unlock.isEnabled(), 'Unlock stays off');
  await unlock.click();
  await phone.getByRole('group', { name: 'Overview' }).getByRole('button', { name: 'Workers' }).click();
  const row = phone.locator('li.wait-card', { hasText: handle });
  await row.getByText('has a worker').waitFor();
  await row.getByText('waits at a dialog, on its computer').waitFor();
  await phone.getByRole('heading', { name: 'Waiting for you (1)' }).waitFor();
  assert.ok(await phone.evaluate(() => document.documentElement.scrollWidth <= innerWidth), 'the page is wider than the phone');
});

test('a device is registered and unlocked without Face ID in any word of it', async (t) => {
  await page.route('**/api/phone', (r) => r.fulfill({ json: { host: new URL(url).hostname, now: Date.now() / 1000, session_seconds: 43200, enrolling: false, phones: [], decisions: [] } }));
  await page.goto(`${url}waiting`);
  await page.getByText("run 'jaira web device add' on the computer").waitFor({ state: 'attached' });
  assert.equal(await page.getByText(/Face ID|jaira web phone/).count(), 0);
  await page.unroute('**/api/phone');
  await page.route('**/api/phone', (r) => r.fulfill({ json: { host: new URL(url).hostname, now: Date.now() / 1000, session_seconds: 43200, enrolling: true, phones: [], decisions: [] } }));
  await page.reload();
  await page.getByLabel('Register this device for every project: the code from the computer').waitFor();
});

test('a registered phone creates a ticket, once, whatever became of the answer', { skip: process.env.JAIRA_E2E_BROWSER === 'firefox' }, async (t) => {
  let lose = false;
  let unclear = false;
  let refuse = false;
  let offline = false;
  const { phone, carried } = await registered(t, async (route) => {
    if (unclear) await route.fulfill({ status: 409, json: { error: 'nobody knows how it ended', kind: 'unclear' } });
    else if (refuse) await route.fulfill({ status: 400, json: { error: 'no such thing' } });
    else if (offline) await route.abort();
    return unclear || refuse || offline;
  }, () => lose);

  await phone.goto('https://board.test/');
  await phone.locator('section.lane').first().waitFor({ state: 'attached' });
  await openStart('board', phone);
  const dlg = phone.getByRole('dialog', { name: 'Create ticket' });
  const box = (name: RegExp) => dlg.getByRole('textbox', { name });
  const create = dlg.getByRole('button', { name: 'Create ticket' });
  const open = () => phone.locator('header').getByRole('button', { name: 'Create ticket' }).click();
  const reload = async () => {
    await phone.reload();
    await openStart('board', phone);
    await open();
  };
  const opened = async (title: string) => {
    await dlg.waitFor({ state: 'detached' });
    await phone.locator('aside.panel').getByRole('heading', { name: title }).waitFor();
  };
  const named = (title: string) => (JSON.parse(jaira('list', '--json')).tickets as { title: string }[]).filter((x) => x.title === title).length;
  const fill = (title: string) => typeTicket(title, box);

  await open();
  const unlock = dlg.getByRole('button', { name: 'Unlock to create' });
  await unlock.waitFor();
  assert.ok(await create.isDisabled());
  await fill('from the phone');
  await reload();
  assert.equal(await box(/^Title/).inputValue(), 'from the phone');
  await until(() => unlock.isEnabled(), 'Unlock stays off');
  await unlock.click();
  await until(() => create.isEnabled(), 'Create stays off');
  assert.deepEqual(carried.filter((c) => c.includes('from the phone') || c.includes('from%20the%20phone')), []);
  await create.click();
  await opened('from the phone');
  assert.equal(named('from the phone'), 1);

  // The answer is lost after the ticket was made: pressed again, it opens.
  await reload();
  await fill('answer lost');
  lose = true;
  await create.click();
  await dlg.getByRole('alert').filter({ hasText: 'it is made once' }).waitFor();
  assert.equal(named('answer lost'), 1);
  lose = false;
  await reload();
  assert.equal(await box(/^Title/).inputValue(), 'answer lost');
  await until(() => create.isEnabled(), 'Create stays off');
  await create.click();
  await opened('answer lost');
  assert.equal(named('answer lost'), 1);

  // And edited before the next press: the first one opens, none is made.
  await reload();
  await fill('before the edit');
  lose = true;
  await create.click();
  await dlg.getByRole('alert').filter({ hasText: 'it is made once' }).waitFor();
  lose = false;
  await box(/^Title/).fill('after the edit');
  await create.click();
  await dlg.getByRole('alert').filter({ hasText: 'is there already, with the text as it was then' }).waitFor();
  assert.equal(named('after the edit'), 0);
  await dlg.getByRole('button', { name: 'Open ticket' }).click();
  await opened('before the edit');
  await reload();
  assert.equal(await box(/^Title/).inputValue(), 'after the edit');

  // Nobody knows how it ended: the next press is a new ticket, so the form
  // says to look first, after a reload too.
  unclear = true;
  await until(() => create.isEnabled(), 'Create stays off');
  await create.click();
  await dlg.getByRole('alert').filter({ hasText: /nobody knows how it ended.*may already exist/ }).waitFor();
  await reload();
  await dlg.getByRole('alert').filter({ hasText: 'may already exist' }).waitFor();

  // So does the message of a session that ended meanwhile, as when another tab
  // locks.
  unclear = false;
  await until(() => create.isEnabled(), 'Create stays off');
  await phone.evaluate(() => new Promise<void>((done, fail) => {
    const opening = indexedDB.open('jaira-phone', 3);
    opening.onerror = () => fail(opening.error);
    opening.onsuccess = () => {
      const tx = opening.result.transaction('session', 'readwrite');
      tx.objectStore('session').delete('open');
      tx.oncomplete = () => { opening.result.close(); done(); };
      tx.onerror = () => fail(tx.error);
    };
  }));
  await create.click();
  await dlg.getByRole('alert').filter({ hasText: /page is locked.*may already exist/ }).waitFor();

  // And of a press that never reaches the server: nothing is made once, the
  // ticket of the unclear send has another number.
  await until(() => unlock.isEnabled(), 'Unlock stays off');
  await unlock.click();
  await until(() => create.isEnabled(), 'Create stays off');
  offline = true;
  await create.click();
  await dlg.getByRole('alert').filter({ hasText: /did not answer.*may already exist/ }).waitFor();
  assert.equal(await dlg.getByText('it is made once').count(), 0);
  offline = false;

  // A refusal after that keeps the warning beside it.
  refuse = true;
  await until(() => create.isEnabled(), 'Create stays off');
  await create.click();
  await dlg.getByRole('alert').filter({ hasText: /no such thing.*may already exist/ }).waitFor();
});

test('the dialog writes to the repository it was opened in', async (t) => {
  await withRemote(t);
  const { toOne, toTwo, one } = await repoTwo();
  await toOne();
  await page.locator('#set-days').waitFor();
  await page.keyboard.press('Escape');
  await page.evaluate((k) => (location.hash = `#/${k}/epics`), one);
  await headerCreate().click();
  await nameBox().fill('stays in one');
  await goalBox().fill('a goal');
  await toTwo(); // the back button can change the repository under the dialog
  await send().click();
  await sheet('stays-in-one').waitFor();
  assert.ok(page.url().includes(`#/${one}/epics`), page.url());
  assert.ok(jaira('epic', 'ls').includes('stays-in-one'));
});

test('a created epic stays under a filter until the person changes it', async (t) => {
  const member = ticket('a member of old one');
  const later = ticket('hidden from the fresh epic');
  const at = await withRemote(t);
  jaira('epic', 'create', 'old-one', '--description', 'd');
  jaira('epic', 'add', 'old-one', member);
  await page.goto(`${at}?q=nothing-matches-this#/${new URL(page.url()).hash.split('/')[1]}/epics`);
  await page.getByRole('button', { name: 'Remove search: nothing-matches-this' }).waitFor();
  await createNamed('first fresh');
  await sheet('first-fresh').waitFor();
  await createNamed('second fresh');
  await sheet('second-fresh').waitFor();
  assert.equal(await sheet('old-one').count(), 0);
  await page.reload();
  await sheet('first-fresh').waitFor();
  await sheet('second-fresh').waitFor();
  // Its ticket is hidden by the filter: not an epic without tickets.
  jaira('epic', 'add', 'first-fresh', later);
  await page.reload();
  await sheet('first-fresh').getByText('No ticket of this epic matches the filter.').waitFor();
  assert.equal(await sheet('first-fresh').getByText('No tickets yet').count(), 0);
  await page.getByRole('button', { name: /^Filters/ }).click();
  await page.getByRole('dialog', { name: 'Filters' }).getByLabel('Search').fill('nothing-at-all');
  await sheet('first-fresh').waitFor({ state: 'detached' });
  await sheet('second-fresh').waitFor({ state: 'detached' });
});

test('new epics are kept for each repository until the filter changes', async (t) => {
  await withRemote(t);
  const bare = mkdtempSync(join(root, 'remote-two-'));
  run('git', 'init', '-q', '--bare', bare);
  const { one, two } = await repoTwo(bare);
  const epics = (key: string) => page.evaluate((k) => (location.hash = `#/${k}/epics`), key);
  await page.goto(`${new URL(page.url()).origin}/?q=nothing-matches-this#/${one}/epics`);
  await createNamed('kept in one');
  await sheet('kept-in-one').waitFor();
  await epics(two);
  await createNamed('kept in two');
  await sheet('kept-in-two').waitFor();
  await epics(one);
  await sheet('kept-in-one').waitFor();
  await epics(two);
  await sheet('kept-in-two').waitFor();
});

test('the Filters menu narrows the Epics page, and its chips take each filter away', async (t) => {
  const id = ticket('filter me');
  jaira('tag', id, 'filtertag');
  await withRemote(t);
  jaira('epic', 'create', 'filtered', '--description', 'd', '--external', 'AB-7 https://example.invalid/7');
  jaira('epic', 'add', 'filtered', id);
  await page.getByRole('button', { name: 'Epics' }).click();
  await unfold('filtered');
  await epicRow('filtered', 'filter me').waitFor();
  await page.getByRole('button', { name: /^Filters/ }).click();
  const menu = page.getByRole('dialog', { name: 'Filters' });
  await menu.getByLabel('Add a lane').selectOption('todo');
  await menu.getByLabel('Add a tag').selectOption('filtertag');
  await menu.getByRole('button', { name: 'filtertag', exact: true }).click(); // not
  await menu.getByLabel('Add a person').selectOption('e2e');
  await menu.getByLabel('Add a where').selectOption({ value: 'board' }); // the placeholder is labelled board too
  await menu.getByLabel('Add a key').selectOption('AB-7');
  await menu.getByLabel('From').fill('2020-01-01');
  // The menu opens under its button, left edges aligned.
  const [at, under] = [await page.getByRole('button', { name: /^Filters/ }).boundingBox(), await menu.boundingBox()];
  assert.ok(Math.abs(at!.x - under!.x) <= 2, `menu at ${under!.x}, button at ${at!.x}`);
  // A button in the menu that removes itself leaves the focus in the menu.
  await menu.getByRole('button', { name: 'Remove todo' }).press('Enter');
  await until(() => menu.evaluate((d) => d.contains(document.activeElement)), 'the focus left the menu');
  await menu.getByLabel('Add a lane').selectOption('todo');
  await page.keyboard.press('Escape');
  await menu.waitFor({ state: 'detached' });
  const q = new URL(page.url()).search;
  for (const part of ['lane=todo', 'not-tag=filtertag', 'person=e2e', 'where=board', 'key=AB-7', 'from=2020-01-01']) assert.ok(q.includes(part), `${part} in ${q}`);
  for (const chip of ['lane: todo', 'not tag: filtertag', 'person: e2e', 'where: board', 'key: AB-7', 'created: from 2020-01-01']) {
    await page.getByRole('button', { name: `Remove ${chip}` }).waitFor();
  }
  await epicRow('filtered', 'filter me').waitFor({ state: 'detached' }); // the not switch
  // A chip removed by keyboard gives the focus to the one that moved up.
  const focused = () => page.evaluate(() => document.activeElement?.getAttribute('aria-label') ?? document.activeElement?.textContent?.trim());
  const chips = page.locator('.filters-row .chip button');
  const labels = await chips.evaluateAll((all) => all.map((b) => b.getAttribute('aria-label')));
  const i = labels.indexOf('Remove not tag: filtertag');
  await page.getByRole('button', { name: 'Remove not tag: filtertag' }).press('Enter');
  await epicRow('filtered', 'filter me').waitFor();
  await until(async () => (await focused()) === labels[i + 1], 'the next chip has no focus');
  await chips.last().press('Enter');
  await until(async () => (await focused()) === 'Clear all', 'Clear all has no focus');
  await page.getByRole('button', { name: 'Clear all' }).press('Enter');
  await until(async () => /^Filters/.test((await focused()) ?? ''), 'Filters has no focus');
  assert.equal(new URL(page.url()).search, '');
});

test('the Epics page: one line a ticket, drag, x, meter, close, edit', async (t) => {
  const long = 'sorted by hand '.repeat(20).trim().slice(0, 300);
  const id = ticket(long);
  jaira('create', 'follows the long one', '--goal', 'g', '--context', 'c', '--dod', 'd', '--assignee', 'e2e', '--follows', id);
  const gone = ticket('never to be done '.repeat(10).trim());
  await withRemote(t);
  jaira('epic', 'create', 'rather-long-name', '--title', 'A very long epic title '.repeat(8).trim(), '--description', 'd');
  jaira('epic', 'create', 'left-epic', '--title', 'Left epic', '--description', 'what left is for');
  jaira('epic', 'create', 'right-epic', '--external', 'JIRA-9 https://example.invalid/9');
  jaira('epic', 'set', 'right-epic', '--body', 'the long text');
  jaira('epic', 'add', 'left-epic', gone);
  jaira('reject', gone, '--why', 'not wanted', '--force');
  // Earlier tests leave long lists: tall enough that no drag has to scroll.
  await page.setViewportSize({ width: 4200, height: 8000 });
  t.after(() => page.setViewportSize({ width: 4200, height: 1000 }));
  await page.getByRole('button', { name: 'Epics' }).click();
  const inLoose = loose().locator('li.mini').filter({ hasText: 'sorted by hand' });
  await inLoose.waitFor();

  await unfold('left-epic');
  await epicRow('left-epic', 'never to be done').getByText('rejected', { exact: true }).waitFor();
  assert.match((await epicRow('left-epic', 'never to be done').getAttribute('title'))!, /not wanted/);

  // Loose to epic, epic to epic and back: every drag starts on the title.
  await dragTitle(inLoose, sheet('left-epic'));
  await epicRow('left-epic', 'sorted by hand').waitFor();
  assert.ok(members('left-epic').includes(long));
  for (const width of [1440, 1180, 390]) {
    await page.setViewportSize({ width, height: 900 });
    const box = (await epicRow('left-epic', 'sorted by hand').boundingBox())!;
    assert.ok(box.height <= 46, `a row is ${box.height}px at ${width}`);
    assert.equal(await page.evaluate(() => document.querySelector('main.view')!.scrollWidth <= document.querySelector('main.view')!.clientWidth), true, `sideways scroll at ${width}`);
    // Titles give way: no mark and no short name is cut off, no row spills over.
    const cut = await page.evaluate(() => [...document.querySelectorAll('.mini, .mini .mark, article .name')]
      .filter((el) => el.scrollWidth > el.clientWidth).map((el) => el.textContent!.trim().slice(0, 40)));
    assert.deepEqual(cut, [], `cut off at ${width}`);
  }
  await page.setViewportSize({ width: 4200, height: 8000 });
  // The follow-up is counted through it: no x, no drag, and its member named.
  const follow = epicRow('left-epic', 'follows the long one');
  await follow.getByRole('button', { name: /^via / }).waitFor();
  assert.equal(await follow.getByRole('button', { name: /^Take / }).count(), 0);
  assert.equal(await follow.getAttribute('draggable'), 'false');

  await dragTitle(epicRow('left-epic', 'sorted by hand'), sheet('right-epic'));
  await unfold('right-epic');
  await epicRow('right-epic', 'sorted by hand').waitFor();
  await until(() => !members('left-epic').includes(long), 'still in the first epic');
  await dragTitle(epicRow('right-epic', 'sorted by hand'), loose());
  await inLoose.waitFor();
  assert.ok(!members('right-epic').includes(long));

  // A failed and a refused write leave the ticket where it really is.
  // The page's next reread takes the message away again, under load within
  // milliseconds: it is noted as it appears, not looked for afterwards.
  for (const [answer, says] of [[null, 'fetch'], [{ status: 409, json: { error: 'refused by the server' } }, 'refused by the server']] as const) {
    await page.route(/\/epics\/[^/]+\/tickets$/, (r) => (answer ? r.fulfill(answer) : r.abort()));
    await page.evaluate((says) => {
      const w = window as { told?: boolean };
      w.told = false;
      new MutationObserver((_, o) => {
        if (![...document.querySelectorAll('[role=alert]')].some((a) => a.textContent!.includes(says))) return;
        w.told = true;
        o.disconnect();
      }).observe(document.body, { subtree: true, childList: true, characterData: true });
    }, says);
    await dragTitle(inLoose, sheet('right-epic'));
    await until(() => page.evaluate(() => (window as { told?: boolean }).told === true), `no alert says ${says}`);
    await page.waitForTimeout(300);
    assert.equal(await inLoose.count(), 1);
    await page.unrouteAll();
    // The message goes at a moment of its own and the list slides up under a
    // drag that has just pressed: the next drag starts on a page without one.
    await page.reload();
    await inLoose.waitFor();
  }

  await dragTitle(inLoose, sheet('right-epic'));
  await epicRow('right-epic', 'sorted by hand').waitFor();
  await sheet('right-epic').getByText('0 of 2 done').waitFor();
  await sheet('right-epic').getByRole('link', { name: 'JIRA-9' }).waitFor();
  await sheet('right-epic').getByText('Text', { exact: true }).click();
  await sheet('right-epic').getByText('the long text').waitFor();
  await page.getByText(/Last sync:/).waitFor();
  // A click on the row opens the ticket.
  await epicRow('right-epic', 'sorted by hand').locator('.handle').click();
  await panel().waitFor();
  await page.keyboard.press('Escape');

  await sheet('right-epic').getByRole('button', { name: /^Take / }).click();
  await inLoose.waitFor();

  await sheet('right-epic').getByRole('button', { name: 'Edit' }).click();
  await sheet('right-epic').getByLabel('Title').fill('Right epic');
  await sheet('right-epic').getByRole('button', { name: 'Save' }).click();
  await sheet('right-epic').getByRole('heading', { name: 'Right epic' }).waitFor();

  let asked = '';
  page.once('dialog', (d) => {
    asked = d.message();
    void d.accept();
  });
  await sheet('left-epic').getByRole('button', { name: 'Close' }).click();
  await sheet('left-epic').waitFor({ state: 'detached' });
  await page.getByRole('button', { name: 'Show closed (1)' }).click();
  await sheet('left-epic').getByText('Closed', { exact: true }).waitFor();
  // Answered inside the page: a confirm() raised by a drop hangs Playwright's Firefox.
  await page.evaluate(() => (window.confirm = () => true));
  await dragTitle(inLoose, sheet('left-epic'));
  await epicRow('left-epic', 'sorted by hand').waitFor();
  await sheet('left-epic').getByRole('button', { name: 'Reopen' }).click();
  await sheet('left-epic').getByRole('button', { name: 'Close' }).waitFor();
  assert.ok(asked, 'closing with unfinished tickets asks first');
});

test('epics start folded, fold and unfold all at once, and are kept as the person left them', async (t) => {
  const [a, b, c] = ['folds one', 'folds two', 'folds later'].map((n) => ticket(n));
  const at = await withRemote(t);
  const add = (name: string, id: string) => (jaira('epic', 'create', name, '--description', 'd'), jaira('epic', 'add', name, id));
  add('fold-a', a);
  add('fold-b', b);
  await page.getByRole('button', { name: 'Epics' }).click();
  const list = (name: string) => sheet(name).locator('details.members');
  const open = () => Promise.all(['fold-a', 'fold-b'].map(async (n) => (await list(n).getAttribute('open')) !== null));
  const state = (want: boolean[], what: string) => until(async () => String(await open()) === String(want), what);
  const collapse = page.getByRole('button', { name: 'Collapse all', exact: true });
  const expand = page.getByRole('button', { name: 'Expand all', exact: true });
  const toggle = (name: string) => list(name).locator(':scope > summary').click();
  await list('fold-b').waitFor();
  await state([false, false], 'not folded to start with');

  // By keyboard, both ways; then one by one, the button following.
  await expand.focus();
  await page.keyboard.press('Enter');
  await state([true, true], 'Enter did not unfold all');
  await collapse.press(' ');
  await state([false, false], 'Space did not fold all');
  await toggle('fold-a');
  await collapse.waitFor();
  await toggle('fold-a');
  await expand.waitFor();
  await toggle('fold-b');
  await collapse.waitFor();
  await page.reload();
  await state([false, true], 'not as left after a reload');

  // An epic created later starts folded.
  add('fold-c', c);
  await page.reload();
  await list('fold-c').waitFor();
  assert.equal(await list('fold-c').getAttribute('open'), null);

  // A filter opens every list, folds none, and remembers nothing.
  const { hash } = new URL(page.url());
  await page.goto(`${at}?q=folds${hash}`);
  await state([true, true], 'the filter did not open every list');
  assert.equal(await collapse.isDisabled(), true);
  await toggle('fold-a');
  await toggle('fold-b');
  await page.waitForTimeout(200);
  await state([true, true], 'a list folded under a filter');
  await page.getByRole('button', { name: 'Remove search: folds' }).click();
  await state([false, true], 'not as left after the filter');
  await page.reload();
  await state([false, true], 'the filter changed what is remembered');

  await page.setViewportSize({ width: 390, height: 800 });
  t.after(() => page.setViewportSize({ width: 4200, height: 1000 }));
  const box = (await collapse.boundingBox())!;
  assert.ok(box.x >= 0 && box.x + box.width <= 390, `the button is off the page: ${box.x} + ${box.width}`);
  assert.equal(await page.evaluate(() => document.querySelector('main.view')!.scrollWidth <= document.querySelector('main.view')!.clientWidth), true, 'sideways scroll');
  await collapse.click();
  await state([false, false], 'no fold at 390px');

  // What is stored under the key is no list: folded, and the page works.
  await page.evaluate(() => Object.keys(localStorage).filter((k) => k.startsWith('jaira-epics-open:')).forEach((k) => localStorage.setItem(k, '{"no')));
  await page.reload();
  await state([false, false], 'broken storage content');

  // A browser that refuses storage: folded, and still folds and unfolds.
  const other = await browser.newPage();
  t.after(() => other.close());
  other.on('pageerror', (e) => errors.push(e.message));
  await other.addInitScript(() => {
    Storage.prototype.getItem = Storage.prototype.setItem = () => {
      throw new Error('refused');
    };
  });
  await other.goto(page.url());
  const members = other.locator('details.members');
  await members.nth(2).waitFor();
  const openCount = () => other.locator('details.members[open]').count();
  assert.equal(await openCount(), 0);
  await other.getByRole('button', { name: 'Expand all' }).click();
  await other.getByRole('button', { name: 'Collapse all' }).waitFor();
  assert.equal(await openCount(), 3);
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

// Adds a repository to the running server and gives its key.
const addRepo = (root: string) => page.evaluate(async (root) => {
  const res = await fetch('/api/repos', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ root }) });
  return (await res.json()).key as string;
}, root);

// A second repository, served beside the first and told apart by its chat
// model, and the first one's settings page to leave it from.
async function repoTwo(remote?: string) {
  const two = join(root, 'two');
  mkdirSync(join(two, '.jaira'), { recursive: true });
  for (const [cmd, ...args] of [['git', 'init', '-q'], [bin, 'init']]) execFileSync(cmd, args, { cwd: two, env, stdio: 'ignore' });
  writeFileSync(join(two, '.jaira', 'chat-model'), 'model-of-two\n');
  if (remote) execFileSync('git', ['remote', 'add', 'origin', remote], { cwd: two, env, stdio: 'ignore' });
  const key = await addRepo(two);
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

// A Settings choice is a segmented control, or a dropdown past four values: the
// value it shows, those it offers, and a pick.
const shownValue = (c: Locator) => c.evaluate((el) => (el instanceof HTMLSelectElement ? el.value : el.querySelector('[aria-pressed="true"]')?.getAttribute('data-value') ?? 'nothing pressed'));
const offered = (c: Locator) => c.evaluate((el) => Array.from(el.querySelectorAll('option, button'), (o) => (o.getAttribute('data-value') ?? (o as HTMLOptionElement).value)));
const choose = async (c: Locator, value: string) => {
  if (await c.evaluate((el) => el instanceof HTMLSelectElement)) await c.selectOption(value);
  else await c.locator(`button[data-value="${value}"]`).click();
};
const flip = async (c: Locator) => choose(c, (await shownValue(c)) === 'worker' ? 'lanes' : 'worker');
// Saves the dispatch row, after which the page reads the settings again.
const flipDispatch = () => flip(page.locator('#set-dispatch'));

// Reads too many at once wait for a connection, and Chromium fails a waiting one
// when a network interface changes, as when a docker container starts.
test('the settings of another repo opened from a board read nothing of the repo left', async () => {
  const { one, two } = await repoTwo();
  await page.evaluate((k) => (location.hash = `#/${k}/board`), two);
  await page.locator('section.lane').first().waitFor();
  const asked: string[] = [];
  const note = (r: { url(): string }) => void asked.push(new URL(r.url()).pathname);
  page.on('request', note);
  await page.evaluate((k) => (location.hash = `#/${k}/settings`), one);
  await page.locator('#set-days').waitFor();
  page.off('request', note);
  assert.deepEqual(asked.filter((p) => /\/(settings|lane-editor)$/.test(p)).sort(), [`/api/repos/${one}/lane-editor`, `/api/repos/${one}/settings`]);
});

// The save is the box's blur, and Firefox fires none when a focused box is removed.
test('text in a focused ticket box is saved to its own repo when the address moves to another', { skip: process.env.JAIRA_E2E_BROWSER === 'firefox' }, async () => {
  const { one, two } = await repoTwo();
  const id = ticket('typed then left');
  for (const view of ['board', 'settings']) {
    await page.evaluate((k) => (location.hash = `#/${k}/board`), one);
    await inLane(id, 'todo');
    await card(id).locator('.handle').click();
    await panel().getByLabel('Goal', { exact: true }).fill(`typed before ${view}`);
    await page.evaluate(([k, v]) => (location.hash = `#/${k}/${v}`), [two, view]);
    await until(() => show(id).goal === `typed before ${view}`, `the goal typed before ${view} of repo two was not written`);
  }
});

test('a failed read of the settings page or the lane editor is read again on the next board change', async (t) => {
  let down = true;
  await page.route(/\/(settings|lane-editor)$/, (r) => (down && r.request().method() === 'GET' ? r.fulfill({ status: 500, json: { error: 'net gone' } }) : r.continue()));
  await openStart('settings');
  await page.reload(); // a first read, nothing kept from an earlier test
  const failed = page.getByRole('alert').getByText('net gone');
  await until(async () => (await failed.count()) === 2, 'both reads never failed');
  down = false;
  jaira('create', 'read again', '--goal', 'g', '--context', 'c', '--dod', 'd', '--assignee', 'e2e');
  await page.locator('#set-days').waitFor();
  await page.locator('.editor li[data-lane]').first().waitFor();
  await until(async () => (await failed.count()) === 0, 'the message stayed');
  // A later read that fails leaves what was typed, and so does the one after it.
  await page.locator('#set-days').fill('77');
  down = true;
  jaira('create', 'fails again', '--goal', 'g', '--context', 'c', '--dod', 'd', '--assignee', 'e2e');
  await flipDispatch(); // the save reads again, and that fails
  await failed.first().waitFor();
  down = false;
  jaira('create', 'and back', '--goal', 'g', '--context', 'c', '--dod', 'd', '--assignee', 'e2e');
  await until(async () => (await failed.count()) === 0, 'the message stayed');
  assert.equal(await page.locator('#set-days').inputValue(), '77');
  await flipDispatch(); // as it was, for the tests after this one
  await page.locator('p.saved').getByText('Saved').waitFor();
});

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
  await choose(model, (await offered(model))[1]);
  await toTwo();
  await days.waitFor({ state: 'detached' });
  assert.equal(await page.locator('.boxes input').count(), 0);
  await reads();
  await days.waitFor();
  await release();
  assert.deepEqual([await shownValue(model), await saved.innerText()], ['model-of-two', '']);
  assert.deepEqual([await days.inputValue(), await box.isChecked()], before);

  // 'Saved' and a refusal of one repo are gone in the other.
  await toOne();
  await days.waitFor();
  await flipDispatch();
  await saved.getByText('Saved').waitFor();
  await days.fill('x');
  await days.press('Enter');
  await page.locator('#err-days').waitFor();
  await toTwo();
  await until(async () => (await days.count()) === 1 && (await shownValue(model)) === 'model-of-two', 'repo two never shown');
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

  await flip(dispatch);
  await page.locator('p.saved').getByText('Saved').waitFor();
  await page.waitForTimeout(500); // the read after the save
  await kept();

  await page.route('**/settings', (r) => (r.request().method() === 'PATCH' ? r.fulfill({ status: 400, json: { error: 'refused' } }) : r.continue()));
  await flip(dispatch);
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

test('a computer without a name is asked for one, once', async () => {
  const name = join(env.JAIRA_HOME!, 'name');
  rmSync(name);
  try {
    await page.reload();
    const ask = page.getByRole('form', { name: 'Your name' });
    // The name an earlier test's people list may have: another one would be asked about.
    await ask.getByRole('textbox').fill('e2e');
    await ask.getByRole('button', { name: 'Save' }).click();
    await ask.waitFor({ state: 'detached' });
    assert.match(readFileSync(name, 'utf8'), /^e2e$/m);
    await page.reload();
    await page.locator('section.lane').first().waitFor();
    assert.equal(await ask.count(), 0);
  } finally {
    writeFileSync(name, 'e2e\n');
  }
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
  await until(async () => (await shownValue(page.locator('#set-model'))) === 'model-of-two', 'repo two never shown');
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

// A value of the choice other than the ones named.
const otherValue = async (select: Locator, ...not: string[]) => (await offered(select)).find((v) => !not.includes(v))!;

for (const [row, id] of [['agents per ticket', '#set-dispatch'], ['chat model', '#set-model'], ['notes language', '#set-lang']]) {
  test(`a refused ${row} goes back to the saved value`, async () => {
    await repoTwo();
    await page.reload();
    const select = page.locator(id);
    const alert = page.locator('.set', { has: select }).getByRole('alert');
    const was = await shownValue(select);
    await page.route('**/settings', (r) => (r.request().method() === 'PATCH' ? r.fulfill({ status: 409, json: { error: 'refused' } }) : r.continue()));
    await choose(select, await otherValue(select, was));
    await alert.getByText('refused').waitFor();
    await until(async () => (await shownValue(select)) === was, 'the refused value stays selected');
    await page.waitForTimeout(500); // the read after the save
    assert.deepEqual([await shownValue(select), await alert.innerText()], [was, 'refused']);
  });
}

test('an older refusal does not take away a newer pick', async () => {
  const { one } = await repoTwo();
  await page.reload();
  const select = page.locator('#set-lang');
  const was = await shownValue(select);
  const first = await otherValue(select, was);
  const second = await otherValue(select, was, first);
  // Each PATCH waits for its own answer: the first is refused while the second is out.
  const held: Route[] = [];
  await page.route('**/settings', (r) => (r.request().method() === 'PATCH' ? void held.push(r) : r.continue()));
  await choose(select, first);
  await choose(select, second);
  await until(() => held.length === 2, 'two saves never sent');
  await held[0].fulfill({ status: 409, json: { error: 'refused' } });
  await page.getByRole('alert').getByText('refused').waitFor();
  await page.waitForTimeout(500);
  assert.equal(await shownValue(select), second, 'the newer pick is taken away');
  await held[1].continue();
  await page.locator('p.saved').getByText('Saved').waitFor();
  await page.waitForTimeout(500);
  assert.deepEqual([await shownValue(select), (await settingsOf(one)).language], [second, second]);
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
    const was = await shownValue(select);
    const first = await otherValue(select, was);
    const second = await otherValue(select, was, first);
    const held: Route[] = [];
    await page.route('**/settings', (r) => (r.request().method() === 'PATCH' ? void held.push(r) : r.continue()));
    await choose(select, first);
    await choose(select, second);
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
  await until(async () => (await shownValue(page.locator('#set-model'))) === 'model-of-two', 'repo two never shown');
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
  const was = await shownValue(select);
  const first = await otherValue(select, was);
  const second = await otherValue(select, was, first);
  const held: Route[] = [];
  await page.route((u) => u.pathname.endsWith(`/repos/${one}/settings`), (r) => (r.request().method() === 'PATCH' ? void held.push(r) : r.fallback()));
  await choose(select, first);
  await choose(select, second);
  await until(() => held.length === 2, 'two saves never sent');
  const answer = async (send: Promise<void>) => {
    const answered = page.waitForResponse((r) => r.request().method() === 'PATCH');
    await send;
    await answered;
    await page.waitForTimeout(500);
  };
  const modelShown = () => shownValue(page.locator('#set-model'));
  await toTwo();
  await until(async () => (await modelShown()) === 'model-of-two', 'repo two never shown');
  await answer(held[1].continue());
  await toOne();
  await until(async () => (await select.count()) === 1 && (await modelShown()) !== 'model-of-two', 'repo one never shown');
  await answer(held[0].fulfill({ status: 409, json: { error: 'refused' } }));
  assert.deepEqual([await page.getByRole('alert').allInnerTexts(), await shownValue(select)], [[], second]);
  await page.unrouteAll();
  await patchElsewhere(one, { language: was });
});

test('a pick whose answer is lost shows what was saved', async () => {
  const { one } = await repoTwo();
  await page.reload();
  const select = page.locator('#set-lang');
  const was = await shownValue(select);
  const picked = await otherValue(select, was);
  await page.route('**/settings', async (r) => {
    if (r.request().method() !== 'PATCH') return r.continue();
    await r.fetch();
    await r.abort();
  });
  await choose(select, picked);
  await page.getByRole('alert').waitFor();
  await page.waitForTimeout(500); // the read after the save
  assert.deepEqual([await shownValue(select), (await settingsOf(one)).language], [picked, picked]);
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
  await until(async () => (await shownValue(page.locator('#set-model'))) === 'model-of-two' && (await laneRow(0).count()) === 1, 'repo two never shown');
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
    if (move) await page.getByRole('button', { name: `Move ${id} down` }).click();
    else if (what.startsWith('Edit')) await laneRow(0).getByRole('button', { name: 'Edit' }).click();
    else if (what.startsWith('Save')) await editor().getByRole('button', { name: 'Save', exact: true }).click();
    else await editor().getByRole('button', { name: 'Reload from disk' }).click();

    await lanesOfTwo(toTwo);
    assert.ok(await laneRow(0).getByRole('button', { name: /^Move .* down$/ }).isEnabled(), 'Move down waits for repo one');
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

  await laneRow(0).getByRole('switch').click();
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
  await page.getByRole('button', { name: `Move ${id} down` }).click();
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
    if (what === 'move') await page.getByRole('button', { name: `Move ${id} down` }).click();
    else await inEditor('Save');
    await lanesOfTwo(toTwo);
    await toOne();
    await laneRow(0).locator('code', { hasText: id }).waitFor();
    await release();
    await alertSays(what === 'move' ? `Move ${id} down failed: refused` : `Save ${id} failed: refused`);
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
  const add = (k: string, name: string, after: string[] = []) =>
    page.evaluate(async ({ k, name, after }) => {
      const res = await fetch(`/api/repos/${k}/milestones`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name, goal: '', after }) });
      if (!res.ok) throw new Error(await res.text());
    }, { k, name, after });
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
  const bubble = (name: string) => page.locator('[data-graph]').getByRole('button', { name: new RegExp(`^${name},`) });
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
    add: (name: string, after: string[]) => add(one, name, after),
    toTwo: () => go(two, `two-${n}`),
    // Repo two's graph stands, with nothing of repo one, no dialog, drawer or notice.
    async settled() {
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
const plusButton = () => page.locator('[data-graph] .plus').first().click();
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
    await m.settled();
  });

  test(`a late [+] ${how} of a repo left behind opens nothing`, async () => {
    const m = await roadmaps();
    const release = await holdBack('GET', /\/roadmap\/connectable$/, refuse);
    await plusButton();
    await m.toTwo();
    await release();
    await m.settled();
  });

  for (const [name, method, path, send] of WRITES) {
    test(`a repo switch closes the ${name} dialog, and its late ${how} changes nothing`, async () => {
      const m = await roadmaps();
      const release = await holdBack(method, path, refuse);
      await send(m);
      await m.back();
      await until(async () => (await modal().count()) === 0, 'the dialog stayed over the other repo');
      await release();
      await m.settled();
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
  await m.settled();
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
  await m.settled();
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

test('a click beside the roadmap form keeps it and what was typed', async () => {
  const m = await roadmaps();
  await edit(m);
  await page.getByLabel('Goal').fill('half typed');
  await beside();
  await page.waitForTimeout(300);
  assert.equal(await page.getByLabel('Goal').inputValue(), 'half typed');
});

test('the roadmap lists the milestones not placed on it, and opens one', async () => {
  const m = await roadmaps();
  const list = page.getByRole('region', { name: 'Not on the roadmap' });
  const row = (name: string) => list.getByRole('button', { name: new RegExp(`^${name},`) });
  const place = (placed: boolean) => page.evaluate(async ([name, placed]) => {
    const base = `/api/repos/${location.hash.split('/')[1]}`;
    const { milestones } = (await (await fetch(`${base}/roadmap`)).json()) as { milestones: { id: string; name: string }[] };
    const id = milestones.find((x) => x.name === name)!.id;
    const res = await fetch(`${base}/milestones/${id}/${placed ? 'connect' : 'unplace'}`, {
      method: 'POST', headers: { 'Content-Type': 'application/json' }, body: placed ? '{"after":[]}' : undefined,
    });
    if (!res.ok) throw new Error(await res.text());
  }, [m.a, placed] as const);
  assert.equal(await row(m.a).count(), 0, 'a placed milestone is listed');
  await place(false);
  await row(m.a).waitFor();
  assert.match((await row(m.a).getAttribute('aria-label')) ?? '', /0 of 0 tickets done/);
  assert.equal(await m.bubble(m.a).count(), 0);
  await row(m.a).click();
  await page.locator('aside.detail').getByText('Not on the roadmap').waitFor();
  await place(true);
  await m.bubble(m.a).waitFor();
  assert.equal(await row(m.a).count(), 0, 'still listed once placed');
  // Every milestone placed: no list.
  const all = await page.request.get(`${url}api/repos/${page.url().split('#/')[1].split('/')[0]}/roadmap`);
  const data = await all.json();
  data.milestones = data.milestones.filter((x: { placed: boolean }) => x.placed);
  await page.route(/\/roadmap$/, (r) => r.fulfill({ json: data }));
  await page.reload();
  await m.bubble(m.a).waitFor();
  assert.equal(await list.count(), 0);
});

test('c, e and x act on the unplaced milestone picked in the list, not on the one selected in the graph', async () => {
  const m = await roadmaps();
  const loose = `loose${round}`;
  jaira('milestone', 'create', loose);
  const colours = () => Object.fromEntries((JSON.parse(jaira('milestone', 'ls', '--json')).milestones as { name: string; color: number }[]).map((x) => [x.name, x.color]));
  const row = page.getByRole('region', { name: 'Not on the roadmap' }).getByRole('button', { name: new RegExp(`^${loose},`) });
  const goalForm = page.getByLabel('Name', { exact: true });
  await m.bubble(m.a).focus();
  await row.click();
  await page.locator('aside.detail').getByRole('heading', { name: loose }).waitFor();
  const before = colours();
  assert.ok(before[loose] !== undefined, JSON.stringify(before));
  await page.keyboard.press('c');
  await until(() => colours()[loose] !== before[loose], 'c left the open milestone alone');
  assert.equal(colours()[m.a], before[m.a], 'c recoloured the one in the graph');
  await page.keyboard.press('x'); // not on the roadmap: nothing to remove
  await page.waitForTimeout(200);
  assert.equal(await modal().count(), 0);
  await page.keyboard.press('e');
  await goalForm.waitFor();
  assert.equal(await goalForm.inputValue(), loose);
  await page.keyboard.press('Escape');
  // A second row lies between the first and its drawer: passing it changes nothing.
  const late = `zlate${round}`; // sorts behind
  jaira('milestone', 'create', late);
  const lateRow = page.getByRole('region', { name: 'Not on the roadmap' }).getByRole('button', { name: new RegExp(`^${late},`) });
  await lateRow.waitFor();
  const changes = async (name: string, press: () => Promise<void>) => {
    const was = colours();
    await press();
    await until(() => colours()[name] !== was[name], `c left ${name} alone`);
    assert.deepEqual({ ...colours(), [name]: 0 }, { ...was, [name]: 0 }, `c changed more than ${name}`);
  };
  await row.press('Enter');
  await lateRow.focus();
  await page.locator('aside.detail').getByRole('button', { name: 'Edit' }).focus();
  await changes(loose, () => page.keyboard.press('c'));
  await m.bubble(m.a).press('Enter');
  await lateRow.focus();
  await page.locator('aside.detail').getByRole('button', { name: 'Edit' }).focus();
  await changes(m.a, () => page.keyboard.press('c'));
  // Placed elsewhere while its row is open: gone from the list, and once closed no key reaches it.
  await lateRow.click();
  jaira('milestone', 'set', late, '--after', '');
  await lateRow.waitFor({ state: 'detached' });
  await page.locator('aside.detail').getByText('A swimlane of its own').waitFor();
  await changes(m.a, () => page.keyboard.press('c')); // the one highlighted in the graph
  await page.keyboard.press('Escape');
  const was = colours();
  await page.keyboard.press('c');
  await page.waitForTimeout(500);
  assert.equal(colours()[late], was[late], 'c reached a milestone nothing shows as picked');
  // Back in the graph, on the bubble that was selected all along.
  await m.bubble(m.a).focus();
  await page.keyboard.press('e');
  await goalForm.waitFor();
  assert.equal(await goalForm.inputValue(), m.a);
  await page.keyboard.press('Escape');
});

for (const start of ['a placed', 'an unplaced']) {
  test(`with ${start} milestone open, c after a [+] acts on the milestone just made`, async () => {
    const m = await roadmaps();
    const [loose, fresh] = [`open${round}`, `fresh${round}`];
    jaira('milestone', 'create', loose);
    const colours = () => Object.fromEntries((JSON.parse(jaira('milestone', 'ls', '--json')).milestones as { name: string; color: number }[]).map((x) => [x.name, x.color]));
    if (start === 'a placed') await m.bubble(m.a).press('Enter');
    else await page.getByRole('button', { name: new RegExp(`^${loose},`) }).click();
    await page.locator('aside.detail').waitFor();
    await m.bubble(m.a).focus();
    await page.keyboard.press('ArrowRight');
    await page.keyboard.press('n');
    await page.getByLabel('Name', { exact: true }).fill(fresh);
    await press('Create');
    await m.bubble(fresh).waitFor();
    await until(async () => (await modal().count()) === 0, 'the form stayed');
    const was = colours();
    await page.keyboard.press('c');
    await until(() => colours()[fresh] !== was[fresh], 'c left the new milestone alone');
    assert.deepEqual({ ...colours(), [fresh]: 0 }, { ...was, [fresh]: 0 });
  });
}

test('with a milestone open, c after connecting another through a [+] acts on the connected one', async () => {
  const m = await roadmaps();
  const loose = `joined${round}`;
  jaira('milestone', 'create', loose);
  await page.getByRole('button', { name: new RegExp(`^${loose},`) }).waitFor();
  const colours = () => Object.fromEntries((JSON.parse(jaira('milestone', 'ls', '--json')).milestones as { name: string; color: number }[]).map((x) => [x.name, x.color]));
  await m.bubble(m.a).press('Enter');
  await page.locator('aside.detail').waitFor();
  await page.keyboard.press('ArrowRight');
  await page.keyboard.press('Enter');
  await modal().getByRole('button', { name: /^Connect/ }).click();
  await modal().getByRole('button', { name: loose }).click();
  await m.bubble(loose).waitFor();
  await until(async () => (await modal().count()) === 0, 'the picker stayed');
  const was = colours();
  await page.keyboard.press('c');
  await until(() => colours()[loose] !== was[loose], 'c left the connected milestone alone');
  assert.deepEqual({ ...colours(), [loose]: 0 }, { ...was, [loose]: 0 });
});

const sidebar = () => page.getByRole('complementary', { name: 'Navigation' });
const boardButton = () => sidebar().getByRole('button', { name: /^Board(, |$)/ });
const rail = () => sidebar().getByRole('button', { name: /(Collapse|Expand) sidebar/ }).click();
// A view of the repository the server was started in.
const openStart = (view: string, on: Page = page) =>
  on.evaluate(async (view) => {
    const repos = (await (await fetch('/api/repos')).json()) as { key: string; start?: boolean }[];
    location.hash = `#/${repos.find((r) => r.start)!.key}/${view}`;
  }, view);

// Earlier tests leave other repositories behind: go to the one the server was started in.
async function home() {
  await openStart('board');
  await page.evaluate(() => localStorage.removeItem('jaira-rail'));
  await page.reload();
  await page.locator('section.lane').first().waitFor();
}

test('a picture in markdown is a link, never fetched; the font is our own', async () => {
  await home();
  const id = ticket('with a picture');
  jaira('note', id, '![x](https://example.invalid/x.png) and [![in](https://example.invalid/b.png)](https://example.invalid/l)');
  await inLane(id, 'todo');
  await card(id).locator('.handle').click();
  await tab('Notes');
  const link = panel().getByRole('link', { name: 'x', exact: true });
  await link.waitFor();
  assert.equal(await link.getAttribute('href'), 'https://example.invalid/x.png');
  assert.equal(await panel().getByRole('link', { name: 'in', exact: true }).getAttribute('href'), 'https://example.invalid/l');
  assert.equal(await panel().locator('img').count(), 0);
  for (const view of ['epics', 'roadmap', 'logbook', 'notes', 'settings', 'board']) {
    await page.evaluate((v) => (location.hash = location.hash.replace(/^(#\/[^/]+)\/.*$/, `$1/${v}`)), view);
    await page.waitForTimeout(300);
  }
  await until(() => page.evaluate(async () => {
    await document.fonts.ready;
    return [...document.fonts].some((f) => f.family.includes('Figtree') && f.status === 'loaded');
  }), 'Figtree never loaded');
});

test('a picture in markdown keeps its address and alt text as a link would; a data: picture stays a picture', async () => {
  await home();
  const id = ticket('with odd pictures');
  const dot = 'data:image/gif;base64,R0lGODlhAQABAAAAACw=';
  const q = 'http://h.invalid/?a=1&b=2';
  jaira('note', id, [
    '![a &amp; b](http://h.invalid/?a=1&amp;b=2)',
    '![c \\* d](http://h.invalid/?a=1&b=2)',
    '![**e**](http://h.invalid/?a=1&b=2)',
    `![dot](${dot})`,
    `![](${dot})`,
    `[![linked dot](${dot})](http://h.invalid/l)`,
    '[![f &amp; g](http://h.invalid/f.png)](http://h.invalid/m)',
    '![script](javascript:alert(1))',
    '![page](data:text/html,x)',
    '![s](http://h.invalid/t.png "the &amp; title")',
    '[![g](http://h.invalid/g.png "inner")](http://h.invalid/n)',
  ].join(' '));
  await inLane(id, 'todo');
  await card(id).locator('.handle').click();
  await tab('Notes');
  const note = panel().locator('p', { hasText: 'script' });
  await note.waitFor();
  const links = await note.locator('a').evaluateAll((all) => all.map((a) => [a.textContent, a.getAttribute('href'), a.getAttribute('target')]));
  assert.deepEqual(links, [
    ['a & b', q, '_blank'],
    ['c * d', q, '_blank'],
    ['e', q, '_blank'],
    ['', 'http://h.invalid/l', '_blank'], // holds the data: picture
    ['f & g', 'http://h.invalid/m', '_blank'],
    ['s', 'http://h.invalid/t.png', '_blank'],
    ['g', 'http://h.invalid/n', '_blank'],
  ]);
  // A picture's title stays what hovering the text shows.
  assert.deepEqual(await note.locator('a').evaluateAll((all) => all.map((a) => a.getAttribute('title'))), [
    null, null, null, null, null, 'the & title', 'inner',
  ]);
  assert.deepEqual(await note.locator('img').evaluateAll((all) => all.map((i) => [i.getAttribute('alt'), i.getAttribute('src')])), [
    ['dot', dot], ['', dot], ['linked dot', dot],
  ]);
  assert.match(await note.innerText(), /script\s+page/); // nothing to follow: the alt text alone
});

test('the tile of a repository starts with a whole character', async () => {
  // A surrogate pair, a flag, a joined emoji and a letter with a combining accent.
  const firsts = ['\u{1F680}', '\u{1F1E9}\u{1F1EA}', '\u{1F469}\u200D\u{1F4BB}', 'E\u0301'];
  let first = '';
  await page.route('**/api/repos', async (route) => {
    const res = await route.fetch();
    const repos = (await res.json()) as { name: string }[];
    await route.fulfill({ response: res, json: repos.map((r) => ({ ...r, name: `${first} ${r.name}` })) });
  });
  for (first of firsts) {
    await home();
    assert.equal(await sidebar().locator('.init').first().textContent(), first);
  }
});

test('the search button opens the search, and the count follows a ticket into signoff', async () => {
  await home();
  const count = async () => Number(await boardButton().locator('.cnt').allInnerTexts().then((t) => t[0] ?? 0));
  const before = await count();
  const id = ticket('needs a person', 'signoff');
  await until(async () => (await count()) === before + 1, `the count stayed ${before}`);
  assert.match((await boardButton().getAttribute('aria-label'))!, new RegExp(`^Board, ${before + 1} needs? a person$`));
  await filtered('matches nothing', id);
  assert.equal(await count(), before + 1, 'the filter changed the count');
  await rail();
  assert.match((await boardButton().getAttribute('title'))!, /need/);
  await rail();
  await sidebar().getByRole('button', { name: 'Search', exact: true }).click();
  await page.getByRole('dialog', { name: 'Search all repositories', exact: true }).waitFor();
});

test('boards nest under the open repository and switch, wide and in the rail', async (t) => {
  boardTwo(t);
  await home();
  // '.in': a board row. The second repository is called 'two' as well.
  const two = () => sidebar().locator('.nav.in[title="two"]');
  for (const narrowed of [false, true]) {
    if (narrowed) await rail();
    await two().click();
    await until(() => page.url().includes('board=two'), 'the board did not switch');
    assert.equal(await two().getAttribute('aria-current'), 'true');
    await sidebar().getByRole('button', { name: 'default', exact: true }).click();
    await until(async () => (await two().getAttribute('aria-current')) === null, 'the default board did not come back');
  }
  await rail();
});

// The choice of the sidebar and the one of the Epics page are one: the address's.
test('one board of several is chosen under Epics too, on a phone as well, and a new ticket goes there', async (t) => {
  boardTwo(t);
  const at = await withRemote(t);
  const here = ticket('on the first board', 'backlog');
  const there = JSON.parse(jaira('create', 'on the second board', '--goal', 'g', '--context', 'c', '--dod', 'd', '--assignee', 'e2e', '--board', 'two', '--json')).id as string;
  const loose = JSON.parse(jaira('create', 'loose on the second', '--goal', 'g', '--context', 'c', '--dod', 'd', '--assignee', 'e2e', '--board', 'two', '--json')).id as string;
  jaira('epic', 'create', 'spans', '--description', 'd');
  for (const id of [here, there]) jaira('epic', 'add', 'spans', id);
  jaira('epic', 'create', 'only-first', '--description', 'd');
  jaira('epic', 'add', 'only-first', here);
  const key = new URL(page.url()).hash.split('/')[1];
  const row = (id: string) => page.locator('li.mini', { hasText: show(id).handle });
  const choice = page.getByRole('combobox', { name: 'Board', exact: true });

  for (const width of [4200, 390]) {
    await page.setViewportSize({ width, height: 900 });
    await page.goto(`${at}#/${key}/epics`);
    await sheet('spans').waitFor();
    if (width === 4200) await page.getByRole('button', { name: 'Expand all' }).click();
    assert.deepEqual(await choice.locator('option').allInnerTexts(), ['All boards', 'default', 'two']);
    await row(here).first().waitFor();
    await row(there).waitFor();

    await choice.selectOption('two');
    await until(() => page.url().includes('board=two'), 'the address names no board');
    await row(loose).waitFor();
    await row(there).waitFor();
    await until(async () => (await row(here).count()) === 0, 'a ticket of the other board stays');
    await sheet('only-first').getByText('No ticket of this epic is on this board.').waitFor();
    await sheet('spans').getByText('0 of 2 done').waitFor();
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), 'the page is wider than the window');

    await page.reload();
    await row(there).waitFor();
    assert.equal(await choice.inputValue(), 'two');
    await choice.selectOption('default');
    await row(here).first().waitFor();
    await until(async () => (await row(there).count()) === 0, 'the second board stays under default');
    await openStart('board');
    await card(here).waitFor({ state: 'attached' });
    assert.equal(await card(there).count(), 0);
  }
  await page.setViewportSize({ width: 4200, height: 1000 });

  await page.goto(`${at}#/${key}/epics?board=gone`);
  await row(there).waitFor();
  assert.equal(await choice.inputValue(), '');

  await page.goto(`${at}#/${key}/board?board=two`);
  await card(loose).waitFor();
  assert.equal(await sidebar().locator('.nav.in[title="two"]').getAttribute('aria-current'), 'true');
  await page.locator('header').getByRole('button', { name: 'Create ticket' }).click();
  const dlg = page.getByRole('dialog', { name: 'Create ticket' });
  await typeTicket('written to the second', (name) => dlg.getByRole('textbox', { name }));
  await dlg.getByRole('button', { name: 'Create ticket' }).click();
  await dlg.waitFor({ state: 'detached' });
  const made = (JSON.parse(jaira('list', '--board', 'two', '--json')).tickets as { title: string }[]).filter((x) => x.title === 'written to the second');
  assert.equal(made.length, 1);
});

test('Install app shows when the browser offers it, and asks', async () => {
  const install = sidebar().getByRole('button', { name: 'Install app' });
  assert.equal(await install.count(), 0);
  await page.evaluate(() => {
    const e = new Event('beforeinstallprompt', { cancelable: true });
    Object.assign(e, { prompt: async () => ((window as { asked?: boolean }).asked = true) });
    dispatchEvent(e);
  });
  await install.click();
  assert.equal(await page.evaluate(() => (window as { asked?: boolean }).asked), true);
});

test('a broken repository keeps its dot in the rail, and long names do not widen the sidebar', async (t) => {
  const long = `broken-${'long'.repeat(20)}`;
  const dir = join(root, long);
  mkdirSync(dir, { recursive: true });
  for (const [cmd, ...args] of [['git', 'init', '-q'], [bin, 'init']]) execFileSync(cmd, args, { cwd: dir, env, stdio: 'ignore' });
  await addRepo(dir);
  rmSync(join(dir, '.jaira'), { recursive: true, force: true });
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  await home();
  const dot = sidebar().getByRole('img', { name: 'cannot be opened' });
  await dot.waitFor();
  const widths = () => sidebar().evaluate((a) => [a.getBoundingClientRect().width, a.querySelector('nav')!.scrollWidth - a.querySelector('nav')!.clientWidth]);
  assert.deepEqual(await widths(), [240, 0]);
  await sidebar().getByRole('button', { name: new RegExp(`^${long}`) }).click();
  await until(async () => (await boardButton().locator('.cnt').count()) === 0, 'a broken repository shows a count');
  await rail();
  await dot.waitFor();
  await until(async () => String(await widths()) === '56,0', 'the rail is not 56px wide');
  for (const name of [new RegExp(`^${long}`), /^Board/, 'Search', 'Release notes', 'Settings', /^Theme/]) {
    assert.ok(await sidebar().getByRole('button', { name, exact: typeof name === 'string' }).count(), `no button named ${name} in the rail`);
  }
  await rail();
});

test('at 759px the sidebar is a drawer, at 760px it is not', async () => {
  const narrow = await browser.newPage({ viewport: { width: 759, height: 800 } });
  try {
    await narrow.goto(url);
    await narrow.locator('section.lane').first().waitFor();
    const menu = narrow.getByRole('button', { name: 'Open menu' });
    const side = narrow.locator('aside[aria-label="Navigation"]');
    assert.ok(await menu.isVisible());
    assert.ok(await side.isHidden(), 'a closed drawer is hidden, so Tab cannot reach it');
    for (const pick of [/^Board/, 'Epics', 'Search']) {
      await menu.click();
      await side.getByRole('button', { name: pick, exact: typeof pick === 'string' }).click();
      await side.waitFor({ state: 'hidden' });
      await narrow.keyboard.press('Escape');
    }
    await menu.click();
    await side.locator('nav .nav[aria-current="true"]').first().click();
    await side.waitFor({ state: 'hidden' });
    await narrow.setViewportSize({ width: 760, height: 800 });
    await side.waitFor();
    assert.ok(await menu.isHidden());
  } finally {
    await narrow.close();
  }
});

// --- the header's filter and agents, and the page states ---

const menu = () => page.getByRole('dialog', { name: 'Filters' });
const typedUrl = () => decodeURIComponent(page.url().replaceAll('+', ' '));
const chip = (text: string) => page.getByRole('button', { name: `Remove filter ${text}`, exact: true });
const notice = () => page.getByRole('status').filter({ hasText: /offline|could not be read/ });

// The page reads again on any event: a ticket write, a repair on disk, the stream
// coming back. A good answer then takes Retry or Try again away before the click,
// so a test holds its failure until the button is pressed. watchPress before the
// click; pressed() is false until then, also on a page that never watched.
const watchPress = (name: string) =>
  page.evaluate((name) => {
    (window as { pressed?: boolean }).pressed = false;
    addEventListener('click', (e) => {
      if ((e.target as Element).closest('button')?.textContent?.trim() === name) (window as { pressed?: boolean }).pressed = true;
    }, true);
  }, name);
const pressed = () => page.evaluate(() => (window as { pressed?: boolean }).pressed === true);

// The repository list the server gives now is what the page keeps hearing until
// the press, so a repair on disk shows only because of it. Call the returned
// function with the broken screen up; the route is set before that, as one set
// while the page still reads can hang that read.
async function holdRepos(): Promise<(name: string) => Promise<void>> {
  let held: unknown;
  await page.route(/\/api\/repos$/, async (r) => (held && !(await pressed()) ? r.fulfill({ json: held }) : r.fallback()));
  return async (name) => {
    await watchPress(name);
    const list = (await (await page.request.get(new URL('/api/repos', page.url()).href)).json()) as { error?: string }[];
    assert.ok(list.some((r) => r.error), `no broken repository to hold: ${JSON.stringify(list)}`);
    held = list;
  };
}

// Changes what the board answers say from now on.
async function boardSays(change: (board: Record<string, unknown>) => void, on: Page = page) {
  await on.route(/\/board\?/, async (r) => {
    const res = await r.fetch().catch(() => null);
    if (!res) return r.abort(); // the server is gone: fail as the browser would, or the page waits for ever
    const body = await res.json();
    change(body);
    await r.fulfill({ response: res, json: body });
  });
}

// A repository of its own, added to the running server and shown.
async function freshRepo(t: TestContext, name: string) {
  const dir = join(root, name);
  mkdirSync(dir, { recursive: true });
  const at = (cmd: string, ...args: string[]) => execFileSync(cmd, args, { cwd: dir, env, encoding: 'utf8', stdio: 'pipe' });
  at('git', 'init', '-q');
  at('git', 'config', 'user.name', 'e2e');
  at('git', 'config', 'user.email', 'e2e@example.invalid');
  at(bin, 'init');
  const key = await addRepo(dir);
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  // Not before the page lists it: an unknown address is corrected to the first repository.
  const show = async () => {
    await sidebar().getByRole('button', { name: new RegExp(`^${name}`) }).waitFor();
    await page.evaluate((k) => (location.hash = `#/${k}/board`), key);
  };
  return { dir, key, at, show };
}

test('a tick filters at once and again takes it out, u M t land in their group, and a word just typed stays', async () => {
  await home();
  const id = ticket('menu pick');
  jaira('tag', id, 'menutag');
  await page.reload();
  await inLane(id, 'todo');
  const group = () => page.evaluate(() => (document.activeElement as HTMLElement).dataset.key);
  await page.keyboard.press('u');
  await until(async () => (await group()) === 'user', 'u did not land in People');
  await page.keyboard.press('t');
  await until(async () => (await group()) === 'tag', 't did not move to Tags');
  await page.keyboard.press('t');
  await menu().waitFor({ state: 'detached' });
  await filterBox().fill('menu');
  await page.getByRole('button', { name: /^Filters/ }).click(); // well inside the box's 200 ms
  const box = menu().getByRole('checkbox', { name: /^menutag/ });
  await box.check();
  await until(() => typedUrl().includes('q=menu tag:menutag'), `the tick lost the word: ${typedUrl()}`);
  await box.uncheck();
  await until(() => !typedUrl().includes('tag:') && typedUrl().includes('q=menu'), `the untick: ${typedUrl()}`);
  await page.keyboard.press('Escape');
  await menu().waitFor({ state: 'detached' });
  assert.match(typedUrl(), /q=menu/, 'Esc on the menu cleared the filter');
  // A value the board has no row for stays through a tick.
  await filterBox().fill('tag:ghost');
  await filterBox().press('Tab');
  await page.keyboard.press('t');
  await box.check();
  await until(() => typedUrl().includes('tag:ghost,menutag'), typedUrl());
});

test('each chip removes one filter, Clear all empties both, and the shown count counts the cards', async (t) => {
  const r = await freshRepo(t, 'chips');
  const make = (title: string) => JSON.parse(r.at(bin, 'create', title, '--goal', 'g', '--context', 'c', '--dod', 'd', '--assignee', 'e2e', '--json')).id as string;
  const a = make('alpha one');
  const b = make('alpha two');
  for (const id of [a, b]) r.at(bin, 'move', id, '--to', 'todo');
  r.at(bin, 'tag', a, 'x', 'y');
  r.at(bin, 'move', b, '--to', 'human', '--question', 'which?');
  await r.show();
  await inLane(a, 'todo');
  await filterBox().fill('alpha tag:x tag:y');
  await card(b).waitFor({ state: 'detached' });
  // Cards and text are read in one go, and again on each try: a board read that
  // overlaps 'jaira logbook' holds the ticket twice until the next answer.
  const counted = (want: number) =>
    until(async () => {
      const [cards, said] = await page.evaluate(() => [
        document.querySelectorAll('li[data-card]:not([inert])').length,
        document.querySelector('.chips [role="status"]')?.textContent?.trim(),
      ]);
      return cards === want && said === `${want} shown`;
    }, `want ${want} cards and the count to say so`);
  await counted(1);
  await chip('tag: y').click();
  await until(() => typedUrl().endsWith('q=alpha tag:x'), typedUrl());
  await chip('tag: x').click();
  await inLane(b, 'human');
  await counted(2);
  await page.getByRole('button', { name: 'Needs me' }).click();
  await counted(1);
  await chip('Needs me').click();
  await until(() => !typedUrl().includes('me=1'), 'the Needs me chip stayed');
  await page.getByRole('button', { name: 'Needs me' }).click();
  await page.getByRole('button', { name: 'Clear all' }).click();
  await until(() => !typedUrl().includes('q=') && !typedUrl().includes('me=1'), typedUrl());
  assert.equal(await page.getByRole('button', { name: /^Remove filter/ }).count(), 0);

  // Typed words that read like another chip draw their own chip.
  await page.getByRole('button', { name: 'Needs me' }).click();
  await filterBox().fill('tag:x "tag: x" "Needs me"');
  await until(async () => (await page.getByRole('button', { name: /^Remove filter/ }).count()) === 4, 'four conditions, not four chips');
  await page.getByRole('button', { name: 'Clear all' }).click();
  await until(() => !typedUrl().includes('q=') && !typedUrl().includes('me=1'), typedUrl());

  // A logbook card is a card drawn.
  r.at(bin, 'move', a, '--to', 'in-progress');
  r.at(bin, 'dod', a, '1', '--done', '--proof', 'x');
  r.at('git', 'commit', '-q', '--allow-empty', '-m', `feat(${JSON.parse(r.at(bin, 'show', a, '--json')).handle}): x`);
  r.at(bin, 'move', a, '--to', 'done', '--what', 'w', '--why', 'y', '--resolves', 'r', '--force');
  r.at(bin, 'logbook', a);
  await filterBox().fill('alpha');
  await page.locator(`li[data-card="log:${a}"]`).waitFor();
  await counted(2);
});

test('the agents menu counts the live sessions, dims a quiet one and opens a ticket', async () => {
  await home();
  const id = ticket('agent ticket');
  await boardSays((b) => {
    const at = (min: number) => new Date(Date.now() - min * 60_000).toISOString();
    b.stale_after_ms = 20 * 60_000;
    b.sessions = [
      { id: 'q', focus: 'gone quiet', updated_at: at(25) },
      { id: 'a', focus: 'on the ticket', ticket_id: id, model: 'opus', updated_at: at(1) },
      { id: 'b', focus: 'no ticket', updated_at: at(1) },
    ];
  });
  await page.reload();
  await page.getByRole('button', { name: '2 agents' }).click();
  const dlg = page.getByRole('dialog', { name: 'Agents' });
  const rows = dlg.locator('.item');
  assert.deepEqual(await rows.locator('.doing').allInnerTexts(), ['on the ticket', 'no ticket', 'gone quiet']);
  assert.equal(await rows.last().evaluate((e) => getComputedStyle(e).opacity), '0.55');
  assert.equal(await dlg.getByRole('button').count(), 1);
  await dlg.getByRole('button', { name: /on the ticket/ }).click();
  await dlg.waitFor({ state: 'detached' });
  await until(() => typedUrl().includes(`ticket=${id}`), 'the ticket did not open');
});

test('the panel names an agent at work by the card\'s rule: in a work lane, never a quiet session, not on a rejected ticket', async () => {
  await home();
  const [live, quiet, waiting] = [ticket('panel agent live', 'in-progress'), ticket('panel agent quiet', 'in-progress'), asking('panel agent waits')];
  const [rejected, unfiled] = [ticket('panel agent rejected', 'in-progress'), ticket('panel agent unfiled lane', 'in-progress')];
  jaira('reject', rejected, '--why', 'no', '--force');
  writeFileSync(file(unfiled), readFileSync(file(unfiled), 'utf8').replace(/^status: .*$/m, 'status: no-such-lane'));
  await boardSays((b) => {
    const at = (min: number) => new Date(Date.now() - min * 60_000).toISOString();
    b.stale_after_ms = 20 * 60_000;
    b.sessions = [[live, 1], [quiet, 25], [waiting, 1], [rejected, 1], [unfiled, 1]].map(([id, min]) => ({ id: `s-${id}`, focus: 'at it', ticket_id: id, updated_at: at(min as number) }));
  });
  await page.reload();
  for (const [id, lines] of [[live, 1], [quiet, 0], [waiting, 0], [rejected, 0], [unfiled, 1]] as const) {
    // Neither of the two new ones has a card in the lane openPanel looks in.
    await (id === rejected || id === unfiled ? address(id) : openPanel(id));
    await panel().getByRole('article', { name: show(id).title }).waitFor();
    assert.equal(await panel().getByText('An agent: at it').count(), lines, show(id).title);
  }
});

test('picked cards show a bar with the count, Move and Clear', async () => {
  await home();
  const a = ticket('bar one');
  const b = ticket('bar two');
  await pick(a);
  await pick(b);
  await page.getByText('2 picked', { exact: true }).waitFor();
  await page.getByRole('button', { name: /^Filters/ }).click();
  await menu().waitFor();
  await page.keyboard.press('Escape');
  await menu().waitFor({ state: 'detached' });
  assert.equal(await picked().count(), 2, 'Esc on the menu also dropped the picked cards');
  await page.getByRole('button', { name: 'Move', exact: true }).click();
  await picker().waitFor();
  await page.keyboard.press('Escape');
  await picker().waitFor({ state: 'detached' });
  await page.getByRole('button', { name: 'Clear', exact: true }).click();
  assert.equal(await picked().count(), 0);
  assert.equal(await page.getByText(/^\d+ picked$/).count(), 0);
});

test('the warnings and update badges open what they opened before', async () => {
  await home();
  await page.route(/\/release$/, (r) => r.fulfill({ json: { current: '1.0.0', latest: '9.0.0', unread: 0, notes: [] } }));
  await boardSays((b) => {
    b.warnings = ['ticket X is unreadable'];
  });
  await page.reload();
  await page.getByRole('button', { name: /warnings$/ }).click();
  await page.getByRole('dialog', { name: 'Warnings' }).getByText('ticket X is unreadable').waitFor();
  await page.keyboard.press('Escape');
  await page.getByRole('button', { name: /9\.0\.0/ }).click();
  await until(() => page.url().includes('/notes'), 'the update badge did not open the notes');
});

test('a popover whose button or data goes away stays closed when it comes back', async (t) => {
  await home();
  let gone = false;
  await boardSays((b) => {
    b.warnings = gone ? [] : ['ticket X is unreadable'];
  });
  await page.reload();
  await page.getByRole('button', { name: /warnings$/ }).click();
  const dlg = page.getByRole('dialog', { name: 'Warnings' });
  await dlg.waitFor();
  gone = true;
  ticket('warnings go'); // the change makes the page read the board again
  await dlg.waitFor({ state: 'detached' });
  gone = false;
  ticket('warnings come back');
  await page.getByRole('button', { name: /warnings$/ }).waitFor();
  assert.equal(await page.getByRole('dialog').count(), 0, 'Warnings opened by itself');
  // Filters goes with the whole board, when the repository stops opening.
  const hold = await holdRepos();
  const r = await freshRepo(t, 'gone-menu');
  await r.show();
  await page.getByRole('heading', { name: 'No tickets on this board yet' }).waitFor(); // not the board before it
  await page.getByRole('button', { name: /^Filters/ }).click();
  await menu().waitFor();
  rmSync(join(r.dir, '.jaira'), { recursive: true, force: true });
  await menu().waitFor({ state: 'detached' });
  await page.getByRole('heading', { name: 'This repository cannot be opened' }).waitFor();
  await hold('Try again');
  r.at(bin, 'init');
  await page.getByRole('button', { name: 'Try again' }).click();
  await page.getByRole('button', { name: /^Filters/ }).waitFor();
  assert.equal(await page.getByRole('dialog').count(), 0, 'Filters opened by itself');
});

test('loading, a failed first read, no match, an empty board and a broken repository each have their screen', async (t) => {
  ticket('something the filter can miss'); // an empty board would win over "no match"
  await home();
  let release = () => {};
  const gate = new Promise<void>((done) => (release = done));
  let read = false; // once pressed, this one stays over: watchPress starts again below
  await page.route(/\/board\?/, async (r) => {
    await gate;
    await ((read ||= await pressed()) ? r.continue() : r.fulfill({ status: 500, json: { error: 'disk on fire' } }));
  });
  const hold = await holdRepos();
  await page.reload();
  await page.getByRole('status', { name: 'Loading the board' }).waitFor();
  release();
  const hollow = (title: string) => page.getByRole('heading', { name: title });
  await hollow('The board could not be read').waitFor();
  await watchPress('Try again');
  await page.getByRole('button', { name: 'Try again' }).click();
  await page.locator('section.lane').first().waitFor();

  await filterBox().fill('nothing matches this');
  await hollow('No ticket matches').waitFor();
  await page.getByRole('button', { name: 'Clear the filter' }).click();
  await hollow('No ticket matches').waitFor({ state: 'detached' });

  const r = await freshRepo(t, 'bare');
  await r.show();
  await hollow('No tickets on this board yet').waitFor();
  await page.locator('.hollow').getByRole('button', { name: 'Create ticket' }).click();
  await newTicket().waitFor();
  await page.keyboard.press('Escape');
  await page.getByRole('dialog').waitFor({ state: 'detached' });
  rmSync(join(r.dir, '.jaira'), { recursive: true, force: true });
  await hollow('This repository cannot be opened').waitFor();
  await page.getByText('there, then try again').waitFor();
  assert.ok(await page.locator('header').getByRole('button', { name: 'Create ticket' }).isDisabled());
  await page.keyboard.press('n');
  await page.keyboard.press('Control+k');
  await page.getByRole('option', { name: /Show the keys/ }).waitFor();
  assert.equal(await page.getByRole('option', { name: /^Create/ }).count(), 0);
  await page.keyboard.press('Escape');
  await page.getByRole('dialog').waitFor({ state: 'detached' });
  await hold('Try again');
  r.at(bin, 'init');
  await page.getByRole('button', { name: 'Try again' }).click();
  await hollow('No tickets on this board yet').waitFor();
});

test('at phone width the no-match message is on screen, though the lanes snap', async () => {
  ticket('something the phone filter can miss');
  await home(); // an earlier test leaves an empty repository that opens first
  const small = await browser.newPage({ viewport: { width: 390, height: 800 } });
  try {
    await small.goto(page.url());
    await small.locator('section.lane').first().waitFor();
    await small.getByPlaceholder(/^Filter/).fill('nothing matches this');
    const title = small.getByRole('heading', { name: 'No ticket matches' });
    await title.waitFor();
    await small.waitForTimeout(400); // the snap settles after the lanes change
    const b = (await title.boundingBox())!;
    assert.ok(b.x >= 0 && b.x + b.width <= 390, `scrolled out of sight: ${JSON.stringify(b)}`);
  } finally {
    await small.close();
  }
});

test('popovers stay inside a narrow and a low window, and the header never scrolls sideways', async () => {
  for (const [width, height] of [[1440, 900], [900, 700], [390, 800], [1200, 500]]) {
    const small = await browser.newPage({ viewport: { width, height } });
    try {
      await boardSays((b) => {
        b.warnings = Array.from({ length: 40 }, (_, i) => `warning ${i} ${'long '.repeat(20)}`);
        b.to_file = 12;
      }, small);
      await small.goto(url);
      await small.locator('section.lane').first().waitFor();
      const wide = await small.evaluate(() => [document.documentElement, document.querySelector('header')!].map((e) => e.scrollWidth - e.clientWidth));
      assert.deepEqual(wide, [0, 0], `${width}px scrolls sideways`);
      for (const [button, name] of [[/^Filters/, 'Filters'], [/agents?$/, 'Agents'], [/warnings$/, 'Warnings']] as const) {
        await small.getByRole('button', { name: button }).click();
        const dlg = small.getByRole('dialog', { name });
        await dlg.waitFor();
        await small.waitForTimeout(400); // the opening animation scales it
        const b = (await dlg.boundingBox())!;
        assert.ok(b.x >= 0 && b.y >= 0 && b.x + b.width <= width && b.y + b.height <= height, `${name} leaves the ${width}x${height} window: ${JSON.stringify(b)}`);
        await small.keyboard.press('Escape');
        await dlg.waitFor({ state: 'detached' });
        assert.ok(await small.getByRole('button', { name: button }).evaluate((b) => b === document.activeElement), `${name} did not give the focus back`);
      }
    } finally {
      await small.close();
    }
  }
});

test('offline says how many changes wait and never that they were pushed; Retry now reads again', async (t) => {
  const port = await new Promise<number>((done) => {
    const s = createServer().listen(0, '127.0.0.1', () => {
      const { port } = s.address() as { port: number };
      s.close(() => done(port));
    });
  });
  let [own, at] = await serve(port);
  t.after(() => own.kill());
  await boardSays((b) => (b.unsent = ['a', 'b']));
  // The browser reconnects the stream by itself: held off until the press.
  let down = false;
  await page.route(/\/api\/events$/, async (r) => (down && !(await pressed()) ? r.abort() : r.fallback()));
  await page.goto(at);
  await page.locator('section.lane').first().waitFor();
  assert.equal(await notice().count(), 0, 'a page that connects is offline');
  down = true;
  own.kill();
  await notice().filter({ hasText: 'Live updates are offline. 2 changes wait to be pushed.' }).waitFor();
  await page.getByRole('button', { name: 'Epics', exact: true }).click();
  await notice().waitFor();
  await boardButton().click();
  const id = ticket('made while offline');
  [own] = await serve(port);
  await watchPress('Retry now');
  await page.getByRole('button', { name: 'Retry now' }).click();
  await notice().waitFor({ state: 'detached', timeout: 3000 });
  await card(id).waitFor();
  assert.doesNotMatch((await page.locator('body').innerText()).replaceAll('to be pushed', ''), /\bpushed\b/);
});

test('a read that fails beside a board on screen says so on every view', async () => {
  let fail = false;
  // Before the page loads: a route set while it still reads can hang that read.
  await page.route(/\/board\?/, async (r) => (fail && !(await pressed()) ? r.fulfill({ status: 500, json: { error: 'disk on fire' } }) : r.continue()));
  await home();
  fail = true;
  await page.keyboard.press('r');
  await notice().filter({ hasText: 'The board could not be read again: disk on fire' }).waitFor();
  assert.ok(await page.locator('section.lane').count());
  await page.getByRole('button', { name: 'Settings', exact: true }).click();
  await notice().waitFor();
  await watchPress('Retry now');
  await page.getByRole('button', { name: 'Retry now' }).click();
  await notice().waitFor({ state: 'detached' });
});

const filing = () => page.getByRole('dialog', { name: /^File away \d+ finished|filed in the logbook$/ });
const toView = (v: string) => page.evaluate((v) => (location.hash = location.hash.replace(/^(#\/[^/]+)\/.*$/, `$1/${v}`)), v);

test('File away asks with the count, files all but a held one, and the logbook restores', async () => {
  await home();
  jaira('logbook', '--all');
  const plain = ticket('file me', 'signoff');
  const rest = ticket('file me too', 'signoff');
  const held = ticket('held by a step', 'signoff');
  jaira('dod', held, '--after-done', '--add', 'upload it');
  for (const id of [plain, rest, held]) jaira('move', id, '--to', 'done', '--force');
  const gone = ticket('never to be');
  jaira('reject', gone, '--why', '<img src=x onerror=alert(1)>', '--force');
  await inLane(held, 'done');

  const open = lane('done').getByRole('button', { name: 'File away' });
  await open.click();
  await filing().getByRole('heading', { name: 'File away 3 finished tickets?' }).waitFor();
  await filing().getByText('Each can be restored from there.').waitFor();
  await filing().getByRole('button', { name: 'Cancel' }).click();
  await filing().waitFor({ state: 'detached' });
  assert.ok(onBoard(plain) && onBoard(rest) && onBoard(held));

  await open.click();
  await filing().getByRole('button', { name: 'File away' }).click();
  await filing().getByRole('heading', { name: '2 filed in the logbook' }).waitFor();
  await filing().getByRole('listitem').filter({ hasText: show(held).handle }).waitFor();
  assert.ok(!onBoard(plain) && !onBoard(rest) && onBoard(held));

  await filing().getByRole('button', { name: 'Open logbook' }).click();
  const today = page.getByRole('region', { name: 'Today' });
  await today.getByRole('listitem').filter({ hasText: 'file me too' }).getByText(/^Done, filed/).waitFor();
  await page.getByText('<img src=x onerror=alert(1)>').waitFor();
  assert.equal(await page.locator('main img').count(), 0);
  assert.equal(await page.getByRole('button', { name: `Restore ${show(plain).handle}` }).count(), 1);
  await page.getByRole('button', { name: `Restore ${show(plain).handle}` }).click();
  await page.getByText(`${show(plain).handle} is back on the board`).waitFor();
  assert.ok(onBoard(plain));
  await page.getByRole('button', { name: 'Open', exact: true }).click();
  await inLane(plain, 'done');
  assert.ok(page.url().includes(`ticket=${plain}`));
  await panel().getByText(show(plain).handle).first().waitFor();
});

test('a ticket in two logbook folders is one card on the board', async (t) => {
  await home();
  const id = ticket('filed twice');
  jaira('move', id, '--to', 'done', '--force');
  jaira('logbook', id);
  const filed: string = show(id).path;
  const second = dirname(filed).replace(/[^\\/]+(-\d{8})$/, 'zz$1');
  // Left behind, the copy would blank the board for every later test.
  t.after(() => rmSync(second, { recursive: true, force: true }));
  mkdirSync(second);
  cpSync(filed, join(second, basename(filed)));

  await page.reload();
  await page.locator(`li[data-card="log:${id}"]`).waitFor();
  assert.equal(await page.locator(`li[data-card="log:${id}"]`).count(), 1);
});

test('an empty logbook says so; a failed load too', async () => {
  await home();
  await page.route('**/api/repos/*/logbook', (r) => r.fulfill({ json: { tickets: [] } }));
  await toView('logbook');
  await page.getByText('The logbook is empty.').waitFor();
  await page.unrouteAll();
  await page.route('**/api/repos/*/logbook', (r) => r.fulfill({ status: 500, json: { error: 'disk gone' } }));
  await page.reload();
  await page.getByRole('alert').getByText('disk gone').waitFor();
});

test('the "to file" chip asks the same question and names no command', async () => {
  await home();
  const id = ticket('one to file', 'signoff');
  jaira('move', id, '--to', 'done', '--force');
  await page.route('**/api/repos/*/board?*', async (r) => {
    const res = await r.fetch();
    await r.fulfill({ response: res, json: { ...(await res.json()), to_file: 10 } });
  });
  await page.reload();
  await page.getByRole('button', { name: '10 to file' }).click();
  await filing().waitFor();
  assert.ok(!(await page.locator('body').innerText()).includes('jaira logbook'));
  await page.keyboard.press('Escape');
  await filing().waitFor({ state: 'detached' });
  assert.ok(onBoard(id));
});

test('File away cannot be left while the server files', async () => {
  await home();
  const id = ticket('filed while watched', 'signoff');
  jaira('move', id, '--to', 'done', '--force');
  await inLane(id, 'done');
  const answer = await heldWrites('POST', /\/logbook$/);
  await lane('done').getByRole('button', { name: 'File away' }).click();
  await filing().getByRole('button', { name: 'File away' }).click();
  await until(async () => await filing().getByRole('button', { name: 'Cancel' }).isDisabled(), 'Cancel stayed on');
  await page.keyboard.press('Escape');
  await page.keyboard.press('Escape');
  await page.waitForTimeout(300);
  assert.equal(await filing().count(), 1, 'Escape closed the running dialog');
  await answer(0, false);
  await filing().getByRole('heading', { name: /filed in the logbook$/ }).waitFor();
  await filing().getByRole('button', { name: 'Close' }).click();
  await filing().waitFor({ state: 'detached' });
  await page.unrouteAll();
  assert.ok(!onBoard(id));
});

const search = () => page.getByRole('dialog', { name: 'Search all repositories', exact: true });
const searchBox = () => search().getByRole('textbox');
const option = (name: string | RegExp) => search().getByRole('option', { name });
const chosen = () => search().locator('[role="option"][aria-selected="true"]');
const toast = () => page.locator('.toast');
// Moved and hovered again until the page says the pointer is on the toast.
const restOnToast = () =>
  until(async () => {
    await page.mouse.move(5, 500);
    await toast().hover();
    return toast().evaluate((t) => t.matches(':hover'));
  }, 'the pointer never got onto the toast');
const said = () => page.locator('.said[role="status"]');
const openSearch = async () => {
  await page.keyboard.press('Control+k');
  await search().waitFor();
};

test('Ctrl K lists recent tickets and commands; arrows wrap and Enter runs one', async () => {
  await home();
  const id = ticket('touched last');
  await inLane(id, 'todo');
  await openSearch();
  await search().getByRole('heading', { name: 'Recently touched' }).waitFor();
  await option(/touched last/).waitFor();
  await page.keyboard.press('ArrowUp'); // from the first row up to the last
  assert.match(await chosen().innerText(), /Show the keys/);
  await page.keyboard.press('ArrowDown');
  assert.match(await chosen().innerText(), /touched last/);
  await searchBox().fill('go to the logbook');
  await until(async () => (await chosen().count()) === 1, 'nothing selected');
  await page.keyboard.press('Enter');
  await search().waitFor({ state: 'detached' });
  await until(() => page.url().includes('/logbook'), 'the command did not run');
  const theme = () => page.evaluate(() => document.documentElement.dataset.theme);
  for (const want of (await theme()) === 'dark' ? ['light', 'dark'] : ['dark', 'light']) {
    await openSearch();
    await searchBox().fill('light and dark');
    await option(/Switch between light and dark/).click();
    await until(async () => (await theme()) === want, `the page is not ${want}`);
  }
});

test('while the answer is out nothing is preselected, and a chosen row stays chosen', async () => {
  await home();
  const id = ticket('slow to find board');
  await inLane(id, 'todo');
  let release = () => {};
  const gate = new Promise<void>((r) => (release = r));
  await page.route('**/api/search?*', async (r) => {
    await gate;
    await r.continue();
  });
  await openSearch();
  await searchBox().fill('board');
  await option(/Go to the board/).waitFor();
  assert.equal(await chosen().count(), 0);
  await page.keyboard.press('Enter');
  await page.waitForTimeout(300);
  assert.equal(await search().count(), 1, 'Enter ran a row nobody chose');
  await page.keyboard.press('ArrowDown');
  assert.match(await chosen().innerText(), /Go to the board/);
  release();
  await option(/slow to find board/).waitFor();
  assert.match(await chosen().innerText(), /Go to the board/);
  assert.equal(await chosen().count(), 1);
});

test('a failed search says so beside the commands', async () => {
  await home();
  await page.route('**/api/search?*', (r) => r.fulfill({ status: 500, json: { error: 'index gone' } }));
  await openSearch();
  await searchBox().fill('logbook');
  await search().getByRole('alert').getByText('The search failed: index gone').waitFor();
  await option(/Go to the logbook/).waitFor();
  assert.equal(await search().getByText('No ticket matches.').count(), 0);
});

test('E and B open Epics and Board, and ? lists them', async () => {
  await home();
  await page.keyboard.press('E');
  await until(() => page.url().includes('/epics'), 'E opened no Epics');
  await page.keyboard.press('B');
  await until(() => page.url().includes('/board'), 'B opened no board');
  await page.keyboard.press('?');
  const keys = page.getByRole('dialog', { name: 'Key map' });
  for (const [key, text] of [['E', 'epics'], ['B', 'board']]) await keys.locator(`dt:has-text("${key}") + dd`).getByText(text, { exact: true }).waitFor();
});

test('a move ends in a toast: drag, m, Move anyway; f twice moves nothing; a refusal has none', async () => {
  await home();
  const id = ticket('told');
  const handle = show(id).handle;
  await drag(id, 'backlog');
  await toast().getByText(`${handle} moved to Backlog`).waitFor();
  await said().getByText(`${handle} moved to Backlog`).waitFor({ state: 'attached' });
  await inLane(id, 'backlog');
  await card(id).getByRole('button').focus();
  await page.keyboard.press('m');
  await picker().getByRole('button', { name: 'Backlog', exact: true }).click();
  await toast().getByText(`${handle} is already in Backlog`).waitFor();

  const other = ticket('refused one', 'in-progress');
  await drag(other, 'signoff');
  await dialog().getByRole('heading', { name: `${show(other).handle} cannot move to Human Review yet` }).waitFor();
  assert.equal(await toast().getByText(show(other).handle).count(), 0);
  await dialog().focus();
  await page.keyboard.press('f');
  await page.keyboard.press('f');
  await override().waitFor();
  await page.waitForTimeout(500);
  assert.equal(show(other).status, 'in-progress', 'f alone moved it');
  await override().click();
  await onDisk(other, 'signoff');
  await toast().getByText(`${show(other).handle} moved to Human Review`).waitFor();
});

test('every move from the panel ends in a toast: Answer, Give back, Accept and a; a saved answer and a Reject do not', async () => {
  await home();
  const moved = async (id: string, lane: string) => {
    await toast().getByText(`${show(id).handle} moved to ${lane}`).waitFor();
    await said().getByText(`${show(id).handle} moved to ${lane}`).waitFor({ state: 'attached' });
  };
  const quiet = async () => {
    await page.waitForTimeout(500);
    assert.equal(await toast().count(), 0);
  };

  const answered = ticket('told on answer', 'todo');
  jaira('set', answered, 'question=Blue or green?');
  await openPanel(answered);
  await laneChoice().selectOption('todo'); // stays: a note, no move
  await answerField().fill('later');
  await answerButton().click();
  await until(() => written(answered, 'later') === 1, 'the answer was not saved');
  await quiet();
  jaira('set', answered, 'question=Now?');
  await answerField().waitFor();
  await laneChoice().selectOption('in-progress');
  await answerField().fill('now');
  await answerButton().click();
  await onDisk(answered, 'in-progress');
  await moved(answered, 'Implementing');

  const back = ticket('told on give back', 'signoff');
  await openPanel(back);
  await signoffBox().getByRole('button', { name: 'Give back' }).click();
  await asked('Give back').getByRole('textbox').fill('not yet');
  await asked('Give back').getByRole('button', { name: 'Give back' }).click();
  await onDisk(back, 'in-progress');
  await moved(back, 'Implementing');

  for (const press of [() => signoffBox().getByRole('button', { name: 'Accept' }).click(), () => page.keyboard.press('a')]) {
    const id = ticket('told on accept', 'signoff');
    await openPanel(id);
    await press();
    await onDisk(id, 'done');
    await moved(id, 'Done');
  }

  await home();
  const rejected = ticket('rejected quietly');
  await openPanel(rejected);
  await more('Reject…');
  await asked('Reject').getByLabel('Reason to reject').fill('duplicate');
  await asked('Reject').getByRole('button', { name: 'Reject', exact: true }).click();
  await asked('Reject').waitFor({ state: 'detached' });
  await quiet();
});

test('a toast stays while hovered and goes after', async () => {
  await home();
  const id = ticket('hovered');
  await drag(id, 'backlog');
  await restOnToast();
  await page.waitForTimeout(6000);
  assert.equal(await toast().count(), 1, 'it left under the pointer');
  await page.mouse.move(5, 500);
  await toast().waitFor({ state: 'detached', timeout: 10000 });
});

test('a toast stays under a resting pointer while the board changes after a drag', async () => {
  await home();
  // Firefox can drop :hover, with no leave, when a card leaves a lane after a drag. Not in a page's
  // first round, so a few rounds.
  for (let round = 1; round <= 3; round++) {
    await page.reload();
    await page.locator('section.lane').first().waitFor();
    const id = ticket(`resting ${round}`);
    await drag(id, 'backlog');
    await restOnToast();
    // Two cards come, one leaves its lane.
    ticket(`beside ${round}`);
    const other = ticket(`leaving ${round}`);
    await inLane(other, 'todo');
    jaira('move', other, '--to', 'backlog');
    await inLane(other, 'backlog');
    await page.waitForTimeout(6000);
    assert.equal(await toast().count(), 1, `round ${round}: it left under the pointer`);
    await page.mouse.move(5, 500);
    await toast().waitFor({ state: 'detached', timeout: 10000 });
  }
});

test('File away of one, of several, and Archive offer Restore; a refused one stays said', async () => {
  await home();
  jaira('logbook', '--all');
  // What an earlier test left held in done would keep the dialog open.
  for (const t of (JSON.parse(jaira('list', '--json')) as { tickets?: { id: string; status: string }[] }).tickets ?? []) {
    if (t.status === 'done') jaira('move', t.id, '--to', 'todo', '--force');
  }
  const done = (title: string) => {
    const id = ticket(title, 'signoff');
    jaira('move', id, '--to', 'done', '--force');
    return id;
  };
  const restore = () => toast().getByRole('button', { name: 'Restore', exact: true });
  const fileAway = async (id: string) => {
    await inLane(id, 'done');
    await lane('done').getByRole('button', { name: 'File away' }).click();
    await filing().getByRole('button', { name: 'File away' }).click();
    await filing().waitFor({ state: 'detached' });
  };
  const one = done('filed alone');
  await fileAway(one);
  await toast().getByText(`${show(one).handle} is in the logbook`).waitFor();
  await toast().getByRole('button', { name: 'Open logbook' }).waitFor();
  assert.ok(!(await page.locator('body').innerText()).includes('Undo'));
  await restore().click();
  await toast().getByText(`${show(one).handle} is back on the board`).waitFor();
  assert.ok(onBoard(one));

  const two = done('filed in two');
  await inLane(two, 'done');
  await fileAway(two);
  await toast().getByText('2 tickets are in the logbook').waitFor();
  await restore().click();
  await toast().getByText('2 tickets are back on the board').waitFor();
  assert.ok(onBoard(one) && onBoard(two));

  const gone = ticket('archived from the panel');
  await inLane(gone, 'todo');
  await card(gone).locator('.handle').click();
  await more('Archive');
  await toast().getByText(`${show(gone).handle} is archived`).waitFor();
  await page.route('**/tickets/*/restore', (r) => r.fulfill({ status: 409, json: { error: 'no file to restore' } }));
  await restore().click();
  await toast().getByText(`Not restored: ${show(gone).handle} (no file to restore)`).waitFor();
  await page.waitForTimeout(9000);
  assert.equal(await toast().count(), 1, 'a failure faded away');
  const next = ticket('moved after a failed restore');
  await drag(next, 'backlog');
  await toast().getByText(`${show(next).handle} moved to Backlog`).waitFor();
  assert.equal(await toast().getByText('Not restored:').count(), 1, 'the next move wiped the failure');
  await toast().filter({ hasText: 'Not restored:' }).getByRole('button', { name: 'Close' }).click();
  await until(async () => (await toast().count()) === 0, 'the move message never went');
  assert.ok(!onBoard(gone));
});

test('a push warning a later Restore ended is not said', async () => {
  await home();
  const ids = [ticket('first restored'), ticket('second restored')];
  for (const id of ids) {
    jaira('move', id, '--to', 'done', '--force');
    await inLane(id, 'done');
  }
  await lane('done').getByRole('button', { name: 'File away' }).click();
  await filing().getByRole('button', { name: 'File away' }).click();
  await filing().waitFor({ state: 'detached' });
  let n = 0;
  await page.route('**/tickets/*/restore', async (r) => {
    const answer = await r.fetch();
    const body = await answer.json();
    if (n++ === 0) body.push_error = 'remote unreachable';
    await r.fulfill({ response: answer, json: body });
  });
  await toast().getByRole('button', { name: 'Restore', exact: true }).click();
  await toast().getByText(/tickets are back on the board/).waitFor();
  assert.ok(!(await toast().innerText()).includes('remote unreachable'), 'an ended warning was said');
});

test('a recent row of Ctrl K follows the board while the search is open', async () => {
  await home();
  const id = ticket('watched in search');
  const other = ticket('archived under search');
  await inLane(other, 'todo');
  await openSearch();
  await option(/watched in search.*todo/).waitFor();
  jaira('move', id, '--to', 'backlog');
  await option(/watched in search.*backlog/).waitFor();
  jaira('archive', other);
  await option(/archived under search/).waitFor({ state: 'detached' });
  await page.keyboard.press('Escape');
});

test('a chosen or focused recent row that leaves the board selects nothing and the input takes over', async () => {
  const focused = () => searchBox().evaluate((el) => el === document.activeElement);
  for (const focus of [false, true]) {
    await home();
    ticket(`stays ${focus}`);
    const gone = ticket(`leaves ${focus}`);
    await card(gone).waitFor();
    await openSearch();
    const row = option(new RegExp(`leaves ${focus}`));
    await row.waitFor();
    if (focus) await row.focus();
    else {
      // At least one press: the row that is first by default is not chosen yet.
      do await page.keyboard.press('ArrowDown');
      while ((await row.getAttribute('aria-selected')) !== 'true');
    }
    jaira('archive', gone);
    await row.waitFor({ state: 'detached' });
    await until(focused, 'the input did not get the focus');
    assert.equal(await chosen().count(), 0);
    await page.keyboard.press('Enter');
    assert.equal(await search().isVisible(), true);
    await page.keyboard.press('ArrowDown');
    assert.equal(await chosen().count(), 1);
    await page.keyboard.press('Escape');
  }
});

test('a hit that moved to the shown board drops the name of its old one', async (t) => {
  boardTwo(t);
  await home();
  const id = ticket('crossing boards');
  await card(id).waitFor();
  jaira('set', id, 'board=two');
  await card(id).waitFor({ state: 'detached' });
  await openSearch();
  await page.keyboard.type('crossing boards');
  const where = option(/crossing boards/).locator('.where');
  await until(async () => (await where.innerText()) === 'todo · two', 'the hit never named board two');
  jaira('set', id, 'board=default');
  await until(async () => (await where.innerText()) === 'todo', 'the row still names board two');
  await option(/crossing boards/).click();
  await card(id).waitFor();
});

// The redesigned board. Last, as these fill lanes the tests above drag across.
const many = (n: number, lane = 'todo') => Array.from({ length: n }, (_, i) => ticket(`${lane} filler ${i}`, lane));
const inTodo = () => (JSON.parse(jaira('list', '--json')).tickets as { status: string }[]).filter((t) => t.status === 'todo').length;

test('the flow map has a mark per ticket and +n, jumps to a lane, takes a drop and follows the scroll', async (t) => {
  await home();
  const id = many(6)[0];
  await inLane(id, 'todo');
  const n = inTodo();
  const cap = (await page.locator('button[data-stage]').count()) > 10 ? 3 : 5;
  await until(async () => (await stage('todo').getAttribute('aria-label')) === `Todo: ${n} tickets`, 'the stage never counted them');
  assert.equal(await stage('todo').locator('.pip').count(), cap);
  assert.equal(await stage('todo').locator('.plusn').innerText(), `+${n - cap}`);

  t.after(() => page.setViewportSize({ width: 4200, height: 1000 }));
  await page.setViewportSize({ width: 900, height: 700 });
  const bar = () => page.locator('.flow .bar').getAttribute('style');
  const before = await bar();
  const last = (await page.locator('button[data-stage]').last().getAttribute('data-stage'))!;
  await stage(last).click();
  await until(async () => {
    const l = await boxOf(lane(last));
    return l.x >= 0 && l.x + l.width <= 901;
  }, `${last} never came into view`);
  await until(async () => (await bar()) !== before, 'the bar stayed');

  await stage('todo').click();
  await card(id).hover();
  await page.mouse.down();
  await stage('backlog').hover();
  await stage('backlog').hover();
  assert.match((await stage('backlog').getAttribute('class'))!, /over/);
  await page.mouse.up();
  await onDisk(id, 'backlog');
});

test('a drop low on a short or thin lane lands while the board is scrolled down, and no card hides under its header', async (t) => {
  await home();
  const ids = many(10);
  // Newest first: once the last made is there, none arrives to shift the others.
  await inLane(ids[9], 'todo');
  await page.waitForTimeout(500);
  t.after(() => page.setViewportSize({ width: 4200, height: 1000 }));
  await page.setViewportSize({ width: 4200, height: 500 });
  const down = () => page.locator('.board').evaluate((b) => (b.scrollTop = b.scrollHeight));
  const thin = (await page.locator('section.lane.thin').first().getAttribute('data-lane'))!;
  for (const [i, to] of ['backlog', thin].entries()) {
    await down();
    await card(ids[i]).hover();
    const l = await boxOf(lane(to));
    await page.mouse.down();
    await page.mouse.move(l.x + l.width / 2, 480);
    await page.mouse.move(l.x + l.width / 2, 481);
    await page.mouse.up();
    // The move asked for names the lane; whether its gate lets it through is not this test's.
    await until(() => sent.some((m) => m.to === to && m.ids[0] === ids[i]), `no drop on ${to}`);
    // A refusal dialog opens after the request: closed only once it is there, or it swallows the g below.
    await until(async () => show(ids[i]).status === to || (await dialog().count()) > 0, `no answer on ${to}`);
    if ((await dialog().count()) > 0) await page.keyboard.press('Escape');
    await dialog().waitFor({ state: 'detached' });
  }
  await down();
  await lane('todo').locator('button.title').last().focus();
  await page.keyboard.press('g');
  const first = lane('todo').locator('li').first();
  const header = await boxOf(lane('todo').locator('header'));
  await until(async () => (await boxOf(first)).y >= header.y + header.height - 1, 'the first card stayed under the header');
});

test('File away stays on the thin last lane when Needs me hides all its cards', async () => {
  await home();
  const id = ticket('finished and hidden', 'signoff');
  jaira('move', id, '--to', 'done', '--force');
  await page.reload();
  await inLane(id, 'done');
  await page.keyboard.press('h');
  await page.locator('section[data-lane="done"].thin').waitFor();
  await lane('done').getByRole('button', { name: 'File away' }).click();
  await filing().waitFor();
  await page.keyboard.press('Escape');
  await filing().waitFor({ state: 'detached' });
  await page.keyboard.press('h');
});

test('a card says on ref and unsent, and leaves the panel its other facts', async () => {
  await home();
  const id = ticket('facts on a card');
  await page.route('**/api/repos/*/board?*', async (r) => {
    const res = await r.fetch();
    const json = await res.json();
    Object.assign(json.tickets.todo.find((t: { id: string }) => t.id === id), {
      'behind-ref': true, 'on-ref-only': true, updated_by: 'somebody', executed_by: 'some-model', commits: ['abc'], epics: ['some-epic'],
    });
    await r.fulfill({ response: res, json: { ...json, unsent: [id] } });
  });
  await page.reload();
  for (const badge of ['On ref', 'Unsent']) await card(id).getByText(badge, { exact: true }).waitFor();
  assert.doesNotMatch(await card(id).innerText(), /somebody|some-model|some-epic|Plan \d|✓/);
});

test('nothing was asked of any other host', () => assert.deepEqual([...hosts], ['127.0.0.1']));

// a has the successors c and e (a branch), d comes after c and joins a again,
// past c on their line; b is a swimlane of its own.
async function branched(m: Road) {
  const [c, d, e] = [`${m.a}-c`, `${m.a}-d`, `${m.a}-e`];
  for (const [name, after] of [[c, [m.a]], [d, [c, m.a]], [e, [m.a]]] as [string, string[]][]) {
    await m.add(name, after);
    await m.bubble(name).waitFor();
  }
  return { c, d, e };
}
const focusedName = () => page.evaluate(() => document.activeElement?.getAttribute('aria-label') ?? '');
const boxOf = async (l: ReturnType<Page['getByRole']>) => (await l.boundingBox())!;

test('the roadmap draws a branch and a join left to right, with every [+], and the arrows follow', async () => {
  const m = await roadmaps();
  const { c, d, e } = await branched(m);
  const at = async (name: string) => boxOf(m.bubble(name));
  const [a, bc, bd, be, b] = [await at(m.a), await at(c), await at(d), await at(e), await at(m.b)];
  assert.ok(bc.x > a.x + a.width && bd.x > bc.x + bc.width, 'successors stand to the right');
  assert.ok(a.y === bc.y && bc.y === bd.y, 'a chain keeps its line');
  assert.ok(be.x === bc.x && be.y > bc.y + bc.height, 'a branch stands below');
  assert.ok(b.y > be.y + be.height, 'the next swimlane is below that');
  assert.equal(await page.locator('[data-graph] path.arrow').count(), 4);
  assert.equal(await page.locator('[data-graph] path.arrow.extra').count(), 1);
  for (const name of [d, e, m.b]) await page.getByRole('button', { name: `Add a milestone after ${name}`, exact: true }).waitFor();
  assert.equal(await page.getByRole('button', { name: `Add a milestone after ${m.a}`, exact: true }).count(), 0);
  await page.getByRole('button', { name: 'Add a milestone as a swimlane of its own' }).waitFor();
  await m.bubble(m.a).focus();
  for (const [key, want] of [
    ['ArrowRight', c], ['ArrowDown', `Add a milestone beside ${c}`], ['ArrowDown', e], ['ArrowUp', c],
    ['ArrowRight', d], ['ArrowRight', `Add a milestone after ${d}`],
  ]) {
    await page.keyboard.press(key);
    await until(async () => (await focusedName()).startsWith(want), `${key} did not reach ${want}`);
  }
});

test('the roadmap keeps selection, focus and the side sheet over a live reload', async () => {
  const m = await roadmaps();
  const { c } = await branched(m);
  await m.bubble(c).click();
  await page.locator('aside.detail').getByRole('heading', { name: c }).waitFor();
  jaira('milestone', 'create', `outside${round}`);
  await page.getByRole('region', { name: 'Not on the roadmap' }).getByRole('button', { name: new RegExp(`^outside${round},`) }).waitFor();
  assert.ok((await focusedName()).startsWith(`${c},`), 'focus was lost');
  assert.equal(await m.bubble(c).getAttribute('aria-pressed'), 'true');
  await page.locator('aside.detail').getByRole('heading', { name: c }).waitFor();
  jaira('milestone', 'set', c, '--no-roadmap');
  await until(async () => (await m.bubble(c).count()) === 0, 'still on the roadmap');
  await until(async () => (await page.locator('[data-graph] [aria-pressed="true"]').count()) === 1, 'no milestone took the selection');
});

test('every roadmap box holds its size and names its milestone, whatever its text', async (t) => {
  const m = await roadmaps();
  await branched(m);
  const data = await (await page.request.get(`${url}api/repos/${page.url().split('#/')[1].split('/')[0]}/roadmap`)).json();
  const cases = [
    { goal: '', total: 0, done: 0, colour: 999 },
    { goal: 'a very long goal '.repeat(60) },
    { name: 'n'.repeat(200), label: 'n'.repeat(200), goal: 'g'.repeat(400) },
    { name: '<b>bold</b>', label: '<b>bold</b>', goal: '<img src=x onerror=alert(1)>' },
    { name: 'twin', label: 'twin-01AAAA', total: 400, done: 399 },
  ];
  const placed = data.milestones.filter((x: { placed: boolean }) => x.placed);
  assert.ok(placed.length >= cases.length);
  cases.forEach((c, i) => Object.assign(placed[i], c));
  await page.route(/\/roadmap$/, (r) => r.fulfill({ json: data }));
  t.after(() => page.unrouteAll());
  await page.reload();
  const graph = page.locator('[data-graph]');
  await graph.getByRole('button', { name: /^twin-01AAAA,/ }).waitFor();
  for (const x of placed) {
    const box = graph.getByRole('button', { name: `${x.label}, ${x.done} of ${x.total} tickets done`, exact: true });
    const { width, height } = await boxOf(box);
    // Firefox reports 110.00003 for a 110px box.
    assert.deepEqual([Math.round(width), Math.round(height)], [208, 110], x.label);
  }
  assert.equal(await graph.locator('b, img').count(), 0, 'markup was read as markup');
  assert.match(await graph.getByRole('button', { name: /^twin-01AAAA,/ }).innerText(), /⚠ twin-01AAAA/);
  await graph.getByRole('button', { name: /^nnn/ }).click();
  await page.locator('aside.detail').getByRole('heading', { name: 'n'.repeat(200), exact: true }).waitFor();
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), 'the page scrolls sideways');
});

test('at phone width, opening a milestone brings its side sheet into view', async (t) => {
  const m = await roadmaps();
  const loose = [1, 2, 3, 4, 5].map((i) => `far${round}-${i}`);
  for (const name of loose) jaira('milestone', 'create', name);
  const row = (name: string) => page.getByRole('region', { name: 'Not on the roadmap' }).getByRole('button', { name: new RegExp(`^${name},`) });
  t.after(() => page.setViewportSize({ width: 4200, height: 1000 }));
  await page.setViewportSize({ width: 390, height: 700 });
  await row(loose[4]).waitFor();
  const sheet = page.locator('aside.detail');
  const seen = () => until(async () => {
    const b = await sheet.boundingBox();
    return !!b && b.y >= 0 && b.y < 500;
  }, 'the side sheet stayed out of view');
  for (const open of [() => m.bubble(m.a).click(), () => row(loose[0]).click(), () => m.bubble(m.a).press('Enter')]) {
    await open();
    await seen();
    // The same milestone again, after scrolling away: nothing changes but the view.
    await open();
    await seen();
    await page.keyboard.press('Escape');
    await sheet.waitFor({ state: 'detached' });
  }
});

test('a roadmap wider and taller than the window scrolls sideways within the window', async (t) => {
  const m = await roadmaps();
  for (let i = 0; i < 8; i++) await m.add(`lane${round}-${i}`, []);
  for (let i = 0; i < 5; i++) await m.add(`deep${round}-${i}`, [i ? `deep${round}-${i - 1}` : m.a]);
  t.after(() => page.setViewportSize({ width: 4200, height: 1000 }));
  await page.setViewportSize({ width: 1280, height: 800 });
  await m.bubble(`deep${round}-4`).waitFor();
  const frame = await page.locator('[data-graph]').evaluate((f) => ({
    bottom: f.getBoundingClientRect().bottom, wide: f.scrollWidth > f.clientWidth, tall: f.scrollHeight > f.clientHeight,
  }));
  assert.ok(frame.wide && frame.tall, JSON.stringify(frame));
  assert.ok(frame.bottom <= 800, `the horizontal scrollbar is below the window: ${frame.bottom}`);
});

test('an open question asks in a work lane too; once the ticket has left the asking lane it no longer does', async () => {
  await home();
  const id = ticket('open question ring');
  await inLane(id, 'todo');
  const needs = async () => Number((await page.getByRole('button', { name: 'Needs me' }).locator('.cnt').allInnerTexts())[0] ?? 0);
  const before = await needs();
  // The map draws what the filter leaves, so its marks are this ticket's alone.
  await filterBox().fill('"open question ring"');
  await filterBox().blur();
  const asksIn = async (l: string) => {
    await inLane(id, l);
    await card(id).getByText('Asks you', { exact: true }).waitFor();
    await card(id).locator('.ring').waitFor();
    await stage(l).locator('.pip.wait').waitFor();
    assert.equal(await stage(l).locator('.pip.wait').evaluate((e) => (e as HTMLElement).offsetWidth), 7);
    await until(async () => (await needs()) === before + 1, `Needs me never counted it in ${l}`);
    await page.keyboard.press('h');
    await inLane(id, l);
    await page.keyboard.press('h');
  };
  jaira('set', id, 'question=which one?');
  await asksIn('todo');
  jaira('move', id, '--to', 'human');
  await asksIn('human');
  // Signoff asks too while a question is open there.
  jaira('move', id, '--to', 'signoff', '--what', 'w', '--why', 'y', '--resolves', 'r');
  jaira('set', id, 'question=and this one?');
  await asksIn('signoff');
  // Leaving a question lane answers it, so go back through one.
  jaira('move', id, '--to', 'human');
  jaira('move', id, '--to', 'todo');
  await inLane(id, 'todo');
  await until(async () => (await needs()) === before, 'Needs me still counts the answered question');
  assert.equal(await card(id).getByText('Asks you').count(), 0);
  assert.equal(await card(id).locator('.ring').count(), 0);
  assert.equal(await stage('todo').locator('.pip.wait').count(), 0);
  await page.keyboard.press('h');
  await card(id).waitFor({ state: 'detached' });
  await page.keyboard.press('h');
});

test('every tick of a card has the same box, the doing one too', async () => {
  await home();
  const id = ticket('ticks in one size');
  for (const item of ['two', 'three']) jaira('dod', id, '--add', item);
  jaira('dod', id, '1', '--done', '--proof', 'x');
  jaira('dod', id, '2', '--doing');
  await card(id).locator('.ticks i.doing').waitFor();
  const boxes = await card(id).locator('.ticks i').evaluateAll((all) => all.map((i) => `${(i as HTMLElement).offsetWidth}x${(i as HTMLElement).offsetHeight} ${getComputedStyle(i).margin}`));
  assert.equal(boxes.length, 3);
  assert.equal(new Set(boxes).size, 1, boxes.join(' | '));
});

// The box of the focused element lies wholly inside the roadmap frame and the window.
const focusSeen = () => page.evaluate(() => {
  const el = document.activeElement!.getBoundingClientRect();
  const f = document.querySelector('[data-graph]')!.getBoundingClientRect();
  const [left, top] = [Math.max(f.left, 0), Math.max(f.top, 0)];
  const [right, bottom] = [Math.min(f.right, innerWidth), Math.min(f.bottom, innerHeight)];
  return el.left >= left - 1 && el.right <= right + 1 && el.top >= top - 1 && el.bottom <= bottom + 1;
});

test('at phone width the arrow keys scroll the selected roadmap box fully into view', async (t) => {
  const m = await roadmaps();
  await branched(m);
  t.after(() => page.setViewportSize({ width: 4200, height: 1000 }));
  await page.setViewportSize({ width: 390, height: 700 });
  await m.bubble(m.a).focus();
  const keys = ['ArrowRight', 'ArrowDown', 'ArrowDown', 'ArrowUp', 'ArrowRight', 'ArrowRight', 'ArrowLeft', 'ArrowLeft', 'ArrowLeft', 'ArrowDown', 'ArrowDown', 'ArrowDown'];
  for (const [i, key] of keys.entries()) {
    await page.keyboard.press(key);
    await until(focusSeen, `${i} ${key}: the focused box is not fully in view`);
  }
});

// The Epics page over an answer made up here.
async function epicsAnswer(t: TestContext, epic: object, width: number) {
  await page.route(/\/epics$/, (r) => r.request().method() !== 'GET' ? r.continue() : r.fulfill({ json: [{ name: 'e', title: 'An epic', description: '', body: '', text: '', done: 0, signoff: 0, total: 1, tickets: [], closed: false, external: [], ...epic }] }));
  t.after(() => page.setViewportSize({ width: 4200, height: 1000 }));
  await page.setViewportSize({ width, height: 800 });
  await openStart('epics');
}

for (const width of [390, 1440]) {
  test(`a long epic short name can be read in full at ${width}px`, async (t) => {
    for (const name of ['n'.repeat(200), 'a-rather-long-epic-name-that-someone-typed-in-one-go-2027-q1']) {
      await epicsAnswer(t, { name, title: 'A title that is long enough to take most of the line it stands on' }, width);
      const small = page.locator('article small.name').filter({ hasText: name });
      await small.waitFor();
      const [cut, inside] = await small.evaluate((el) => [el.scrollWidth > el.clientWidth, el.getBoundingClientRect().right <= el.closest('article')!.getBoundingClientRect().right]);
      assert.deepEqual([cut, inside], [false, true], name);
      await page.unrouteAll();
      await page.goto(url);
    }
  });
}

test('no combination of marks and lane id takes an epic ticket row out of its frame or cuts an ordinary lane name, from phone to desktop width', async (t) => {
  const tickets: object[] = [];
  const lanes = ['in-progress', 'pre-process', 'signoff', 'x'.repeat(51), 'waiting-for-the-security-team-to-answer-the-question'];
  for (const lane of lanes) for (const direct of [true, false])
    for (const via of direct ? [''] : ['', '01ABCDEFGHJKMNPQRSTVWXYZ12'])
      for (const [place, done, rejected] of [['board', false, ''], ['ref', false, ''], ['logbook', false, ''], ['logbook', true, ''], ['archive', false, ''], ['archive', false, 'duplicate']] as const)
        for (const [title, assignee] of [['Short', 'e2e'], ['Short', 'Somebody With A Long Name'], ['A ticket with a title long enough to be cut', 'Somebody With A Long Name']]) {
          const n = String(tickets.length).padStart(3, '0');
          tickets.push({ id: `01ZZZZZZZZZZZZZZZZZZZ${n}AB`, handle: `T${n}AB`, title, lane, done, direct, via: via || undefined, place, rejected: rejected || undefined, assignee });
        }
  await epicsAnswer(t, { tickets, total: tickets.length }, 390);
  await page.getByRole('button', { name: 'Expand all' }).click();
  await page.locator('article li.mini').nth(tickets.length - 1).waitFor();
  for (const width of [390, 760, 820, 1024, 1280, 1440]) {
    await page.setViewportSize({ width, height: 800 });
    const out = await page.locator('article li.mini').evaluateAll((rows) => rows.flatMap((li) => {
      const r = li.getBoundingClientRect();
      const bad = [...li.querySelectorAll('*')].filter((c) => !c.closest('.sr') && c.getClientRects().length > 0 && (c.getBoundingClientRect().right > r.right + 0.5 || c.getBoundingClientRect().left < r.left - 0.5));
      const name = li.querySelector('.lane > span')!;
      // The pill against its own full width: scrollWidth is a whole number, and
      // a fraction of a pixel short already costs letters.
      const drawn = name.getBoundingClientRect().width;
      name.style.flex = 'none';
      const cut = ['in-progress', 'pre-process', 'signoff'].includes(name.textContent!) && drawn > 0 && name.getBoundingClientRect().width > drawn + 0.001;
      name.style.flex = '';
      return bad.length || cut || r.right > innerWidth ? [`${li.textContent!.replace(/\s+/g, ' ')}: ${cut ? 'lane name cut ' : ''}${bad.map((c) => c.className)}`] : [];
    }));
    assert.deepEqual(out, [], `${width}px`);
  }
});

// The Settings page of the repository the server was started in.
async function settings(on: Page = page) {
  await openStart('settings', on);
  await on.locator('#set-days').waitFor();
}

test('up to four values are a segmented control, a hand-written one makes five a dropdown, and both show and keep what the file holds', async () => {
  const { two } = await repoTwo();
  const model = page.locator('#set-model');
  await page.evaluate(() => localStorage.removeItem('jaira-theme')); // an earlier test may have chosen one
  await page.reload();
  await settings();
  assert.deepEqual([await model.getAttribute('role'), (await offered(model)).length], ['group', 4]);
  assert.equal(await page.locator('#set-theme [aria-pressed="true"]').innerText(), 'System');
  await page.evaluate((k) => (location.hash = `#/${k}/settings`), two);
  await until(async () => (await shownValue(model)) === 'model-of-two', 'repo two never shown');
  assert.equal(await model.evaluate((el) => el.tagName), 'SELECT');
  await page.route('**/settings', (r) => (r.request().method() === 'PATCH' ? r.fulfill({ status: 409, json: { error: 'refused' } }) : r.continue()));
  await choose(model, 'haiku');
  await page.locator('.set', { has: model }).getByRole('alert').getByText('refused').waitFor();
  await until(async () => (await shownValue(model)) === 'model-of-two', 'the refused value stays selected');
  await page.unrouteAll();
});

test('the ring and empty-lane switches are c and z, and compact cards leave the goal out until Detailed', async (t) => {
  const id = ticket('a card with a goal');
  await home();
  await inLane(id, 'todo');
  const goal = card(id).locator('.goal');
  await goal.waitFor();
  t.after(() => page.evaluate(() => ['jaira-board-cards', 'jaira-board-band', 'jaira-board-widen'].forEach((k) => localStorage.removeItem(k))));
  await settings();
  for (const [sw, key, on] of [['#set-ring', 'jaira-board-band', 'true'], ['#set-widen', 'jaira-board-widen', 'false']]) {
    assert.equal(await page.locator(sw).getAttribute('aria-checked'), on, sw);
    await page.locator(sw).click();
    assert.equal(await page.locator(sw).getAttribute('aria-checked'), on === 'true' ? 'false' : 'true', sw);
    assert.equal(await page.evaluate((k) => localStorage.getItem(k), key), on === 'true' ? '0' : '1', key);
  }
  await choose(page.locator('#set-cards'), 'compact');
  await home();
  await card(id).waitFor();
  assert.equal(await goal.count(), 0);
  assert.equal(await page.locator('section.lane.thin').count(), 0, 'empty lanes stay wide');
  await settings();
  await choose(page.locator('#set-cards'), 'detailed');
  await home();
  await goal.waitFor();
});

test('the Notify me switch is the bell: every state, clicked at either of them', async () => {
  // permission, the browser's answer, wanted before; on before, disabled, on after one click, the hint then
  for (const [permission, answer, wanted, before, disabled, after, says] of [
    ['unsupported', '', false, false, true, false, 'This browser has no notifications'],
    ['unsupported', '', true, false, true, false, 'This browser has no notifications'],
    ['denied', '', false, false, true, false, 'blocked for this site'],
    ['denied', '', true, false, true, false, 'blocked for this site'],
    ['default', 'default', false, false, false, false, 'Click to turn on'],
    ['default', 'default', true, false, false, false, 'Click to turn on'],
    ['default', 'denied', true, false, false, false, 'blocked for this site'],
    ['default', 'granted', false, false, false, true, 'Notifications on'],
    // Wanted before the browser's permission was reset: one click asks again.
    ['default', 'granted', true, false, false, true, 'Notifications on'],
    ['granted', '', false, false, false, true, 'Notifications on'],
    ['granted', '', true, true, false, false, 'Click to turn on'],
  ] as const) {
    for (const by of ['switch', 'bell']) {
      const what = `${permission}/${answer}/wanted=${wanted} by the ${by}`;
      const context = await browser.newContext();
      await context.addInitScript(([permission, answer, wanted]) => {
        if (wanted) localStorage.setItem('jaira-notify', 'on');
        const fake = permission === 'unsupported' ? undefined : { permission, requestPermission: async () => answer };
        Object.defineProperty(window, 'Notification', { value: fake, configurable: true });
      }, [permission, answer, wanted] as const);
      const own = await context.newPage();
      own.setDefaultTimeout(8000);
      await own.goto(url);
      await settings(own);
      const sw = own.getByRole('switch', { name: 'Notify me' });
      const bell = own.getByRole('button', { name: 'Notifications', exact: true });
      const both = async () => [await sw.getAttribute('aria-checked'), await bell.getAttribute('aria-pressed')];
      assert.deepEqual(await both(), [String(before), String(before)], `before, ${what}`);
      assert.deepEqual([await sw.isDisabled(), await bell.isDisabled()], [disabled, disabled], what);
      if (!disabled) await (by === 'switch' ? sw : bell).click();
      await own.waitForTimeout(200);
      assert.deepEqual(await both(), [String(after), String(after)], `after, ${what}`);
      await own.locator('#set-notify-hint').filter({ hasText: says }).waitFor();
      await context.close();
    }
  }
});

test('switching a lane off asks once, switching on is one click, and a lane with tickets stays on with the reason at its row', async (t) => {
  const lane = '---\nid: mate-check\nname: Mate check\ndescription: d\nagentic: false\n---\n\n# Prompt\n\np\n';
  mkdirSync(join(env.JAIRA_HOME!, 'lanes'), { recursive: true });
  const file = join(env.JAIRA_HOME!, 'lanes', 'mate-check.md');
  writeFileSync(file, lane);
  t.after(() => {
    rmSync(join(repo, '.jaira', 'lanes', 'mate-check.md'), { force: true });
    rmSync(file, { force: true });
  });
  await home();
  await settings();
  const row = editor().locator('li[data-lane="mate-check"]');
  const sw = row.getByRole('switch');
  const state = async (checked: string) => {
    await until(async () => (await sw.getAttribute('aria-checked')) === checked && (await sw.isEnabled()), `never ${checked}`);
  };
  const boardHas = () => existsSync(join(repo, '.jaira', 'lanes', 'mate-check.md'));
  await state('false');
  await sw.click();
  await state('true');
  assert.ok(boardHas());
  assert.ok(await sw.evaluate((el) => el === document.activeElement), 'the focus did not follow the switch');

  await sw.click();
  await row.getByRole('button', { name: 'Keep' }).click();
  await state('true');
  assert.equal(await row.getByRole('button', { name: 'Keep' }).count(), 0);
  assert.ok(boardHas(), 'Keep removed the lane');

  // Another session moves a ticket in while the question is open.
  await sw.click();
  const id = ticket('moved in', 'mate-check');
  await row.getByRole('button', { name: 'Switch off', exact: true }).click();
  await row.getByRole('alert').waitFor();
  assert.match(await row.getByRole('alert').innerText(), /ticket/);
  await state('true');
  assert.ok(boardHas());

  jaira('move', id, '--to', 'todo');
  await sw.click();
  await row.getByRole('button', { name: 'Switch off', exact: true }).click();
  await state('false');
  assert.ok(!boardHas());
  assert.equal(await editor().getByRole('button', { name: 'Keep' }).count(), 0);
});

test('a lane file that cannot be read says so at the row whose Edit was pressed', async (t) => {
  t.after(() => page.unrouteAll({ behavior: 'ignoreErrors' }));
  await home();
  await settings();
  await page.route('**/lane-editor/lanes/*/file', (r) => r.fulfill({ status: 500, json: { error: 'file gone' } }));
  const row = laneRow(1);
  await row.getByRole('button', { name: 'Edit' }).click();
  await row.getByRole('alert').getByText('file gone').waitFor();
});

// The release notes page over an answer made up here.
async function notesAnswer(answer: { status?: number; json?: object } | 'never', t: TestContext) {
  await page.route(/\/release$/, (r) => (r.request().method() !== 'GET' ? r.fulfill({ status: 204 }) : answer === 'never' ? undefined : r.fulfill(answer)));
  t.after(() => page.setViewportSize({ width: 4200, height: 1000 }));
  await page.setViewportSize({ width: 1000, height: 500 });
  await openStart('notes');
  await page.reload(); // the answer is asked for again
}

test('the release notes are all on one page, unread ones marked, and the arrow keys go through them', async (t) => {
  const changes = (v: string) => Array.from({ length: 8 }, (_, i) => ({ text: `${v} change ${i} with \`code\` <b>not markup</b>`, important: i === 0 }));
  const notes = ['Unreleased', '0.9.0', '0.8.0', '0.7.0', '0.6.0'].map((version) => ({ version, changes: changes(version) }));
  await notesAnswer({ json: { current: '0.9.0', since: '0.8.0', unread: 2, notes } }, t);
  const heading = (name: string) => page.getByRole('heading', { name, exact: true });
  await heading('0.6.0').waitFor();
  assert.deepEqual(await page.locator('.notes h2').allInnerTexts(), ['Next release', '0.9.0', '0.8.0', '0.7.0', '0.6.0']);
  await page.getByText('since 0.8.0 · 2 unread').waitFor();
  assert.deepEqual(await page.locator('.notes .head').allInnerTexts().then((all) => all.map((h) => /New/.test(h))), [true, true, false, false, false]);
  assert.match(await page.locator('.notes .head').first().innerText(), /On this branch/);
  assert.equal(await page.locator('.notes li').count(), 40);
  assert.equal(await page.locator('.notes li.important .bang').count(), 5);
  assert.equal(await page.locator('.notes code').count(), 40);
  assert.equal(await page.locator('.notes b').count(), 0);
  const top = async (name: string) => {
    await until(async () => { const b = await heading(name).boundingBox(); return !!b && b.y >= 0 && b.y < 140; }, `${name} never reached the top`);
  };
  for (const [key, want] of [['ArrowLeft', '0.9.0'], ['ArrowLeft', '0.8.0'], ['ArrowRight', '0.9.0'], ['ArrowRight', 'Next release'], ['ArrowRight', 'Next release'], ['ArrowLeft', '0.9.0']]) {
    await page.keyboard.press(key);
    await top(want);
  }
  // Scrolled by hand, the keys go on from what is on screen.
  await heading('0.7.0').evaluate((h) => h.scrollIntoView({ block: 'start' }));
  await page.keyboard.press('ArrowRight');
  await top('0.8.0');
});

test('the release notes arrow keys go on from the release being read, also inside one taller than the window', async (t) => {
  const changes = (v: string, length: number) => Array.from({ length }, (_, i) => ({ text: `${v} change ${i}`, important: false }));
  const tall = ['Unreleased', '0.9.0', '0.8.0'];
  const notes = ['Unreleased', '0.9.0', '0.8.0', '0.7.0', '0.6.0'].map((v) => ({ version: v, changes: changes(v, tall.includes(v) ? 40 : 1) }));
  await notesAnswer({ json: { current: '0.9.0', since: '0.9.0', unread: 0, notes } }, t);
  const heading = (name: string) => page.getByRole('heading', { name, exact: true });
  await heading('0.6.0').waitFor();
  // How far below the top of the scroller, under the header, a heading stands.
  const below = (name: string) => heading(name).evaluate((h) => h.getBoundingClientRect().top - h.closest('.view')!.getBoundingClientRect().top);
  const atTop = (name: string) => until(async () => Math.abs((await below(name)) - 6) <= 4, `${name} never reached the top`);
  // Puts the reader this many pixels past a heading, by hand.
  const read = (name: string, past: number) =>
    heading(name).evaluate((h, past) => {
      h.scrollIntoView({ block: 'start' });
      h.closest('.view')!.scrollTop += past;
    }, past);
  for (const [from, past, key, want] of [
    ['0.8.0', 600, 'ArrowLeft', '0.7.0'],
    ['0.8.0', 600, 'ArrowRight', '0.9.0'],
    ['0.9.0', 600, 'ArrowLeft', '0.8.0'],
    ['0.9.0', 600, 'ArrowRight', 'Next release'],
    ['Next release', 600, 'ArrowLeft', '0.9.0'],
    ['Next release', 600, 'ArrowRight', 'Next release'],
    // The heading just left, behind the header: still the release being read.
    ['0.9.0', 40, 'ArrowLeft', '0.8.0'],
    ['0.9.0', 40, 'ArrowRight', 'Next release'],
  ] as const) {
    await read(from, past);
    await page.keyboard.press(key);
    // The last releases are too short to reach the top: there, being on screen is it.
    if (want === '0.7.0') await until(async () => (await below(want)) >= 0 && (await below(want)) < 440, `${want} never came into view`);
    else await atTop(want);
  }
  // At the end of the page the scroll stands still, the keys still count on.
  await read('0.8.0', 0);
  for (const key of ['ArrowLeft', 'ArrowLeft', 'ArrowLeft', 'ArrowRight', 'ArrowRight']) await page.keyboard.press(key);
  await atTop('0.8.0');
});

test('the release notes open at the top after a page that was scrolled', async (t) => {
  const notes = ['Unreleased', '0.9.0', '0.8.0'].map((version) => ({ version, changes: Array.from({ length: 40 }, (_, i) => ({ text: `${version} change ${i}`, important: false })) }));
  await page.route(/\/release$/, (r) => r.fulfill({ json: { current: '0.9.0', since: '0.9.0', unread: 0, notes } }));
  t.after(() => page.setViewportSize({ width: 4200, height: 1000 }));
  await page.setViewportSize({ width: 1000, height: 300 });
  await page.reload(); // the answer is asked for again
  const view = page.locator('main.view');
  // By the sidebar and by the address, after a page scrolled to its end.
  for (const open of [() => sidebar().getByRole('button', { name: 'Release notes' }).click(), () => openStart('notes')]) {
    await settings();
    assert.ok(await view.evaluate((v) => (v.scrollTop = v.scrollHeight) > 100), 'settings never scrolled');
    await open();
    await page.getByRole('heading', { name: '0.8.0', exact: true }).waitFor();
    assert.equal(await view.evaluate((v) => v.scrollTop), 0);
  }
});

test('the release notes say loading, a failed load and no notes', async (t) => {
  for (const [answer, text] of [
    ['never', 'Loading…'],
    [{ status: 500, json: { error: 'boom' } }, 'The release notes could not be loaded.'],
    [{ json: { current: '1.0.0', unread: 0, notes: [] } }, 'This build carries no release notes.'],
  ] as const) {
    await page.unrouteAll({ behavior: 'ignoreErrors' });
    await page.goto(url);
    await notesAnswer(answer, t);
    await page.locator('.notes').getByText(text).waitFor();
  }
});

// A write of the panel that is refused after its reason left the screen is told
// in a toast that stays.
async function refusedGone(id: string, method: string, path: RegExp, start: () => Promise<unknown>, leave: () => Promise<unknown>, said: string) {
  const release = await holdBack(method, path, true);
  await start();
  await leave();
  await release();
  const told = toast().filter({ hasText: `${show(id).handle} ${said}: refused` });
  await told.waitFor();
  assert.equal(await told.count(), 1);
  await told.getByRole('button', { name: 'Close' }).click();
  await told.waitFor({ state: 'detached' });
}
// By the address, which a modal dialog cannot block.
const closePanel = async () => {
  await page.evaluate(() => (location.hash = location.hash.replace(/[?&]ticket=[^&]*/, '')));
  await panel().waitFor({ state: 'detached' });
};

for (const [name, lane, method, path, start, said] of [
  ['Accept', 'signoff', 'POST', /\/move$/, () => signoffBox().getByRole('button', { name: 'Accept', exact: true }).click(), 'not accepted'],
  ['the a key', 'signoff', 'POST', /\/move$/, () => page.keyboard.press('a'), 'not accepted'],
  ['Give back', 'signoff', 'POST', /\/move$/, async () => {
    await signoffBox().getByRole('button', { name: 'Give back' }).click();
    await asked('Give back').getByRole('textbox').fill('not yet');
    await asked('Give back').getByRole('button', { name: 'Give back' }).click();
  }, 'not given back'],
  ['Reject', 'todo', 'POST', /\/reject$/, () => rejectWith('not this'), 'not rejected'],
  ['Delete', 'todo', 'DELETE', /\/tickets\/[^/]+$/, async (handle: string) => {
    await more('Delete…');
    await asked('Delete').getByRole('textbox').fill(handle);
    await asked('Delete').getByRole('button', { name: 'Delete for good' }).click();
  }, 'not deleted'],
  ['File away', 'done', 'POST', /\/logbook$/, () => more('File away'), 'not filed away'],
  ['Archive', 'todo', 'POST', /\/archive$/, () => more('Archive'), 'not archived'],
  ['Follow-up', 'signoff', 'POST', /\/tickets$/, async () => {
    await more('Raise follow-up');
    await panel().getByRole('button', { name: 'Save follow-up' }).click();
  }, 'follow-up not saved'],
] as const) {
  test(`${name} refused with the panel closed is told in a toast that stays`, async () => {
    await home();
    const id = ticket(`unseen ${name}`, lane === 'done' ? 'signoff' : lane);
    if (lane === 'done') jaira('move', id, '--to', 'done', '--force');
    await openPanel(id);
    await refusedGone(id, method, path, () => start(show(id).handle), closePanel, said);
  });
}

for (const [name, to, path] of [['an answer', 'in-progress', /\/move$/], ['a note that answers', 'todo', /\/notes$/]] as const) {
  test(`${name} refused with the panel closed is told in a toast that stays`, async () => {
    await home();
    // A question asked in todo: a lane an answer can stay in.
    const id = ticket(`unseen ${name}`);
    jaira('set', id, 'question=Blue or green?');
    await openPanel(id);
    await refusedGone(id, 'POST', path, async () => {
      await answerField().fill('green');
      await laneChoice().selectOption(to);
      await answerButton().click();
    }, closePanel, 'answer not sent');
  });
}

test('Restore from the panel menu refused with the panel closed is told in a toast', async () => {
  await home();
  const id = ticket('unseen restore');
  await openPanel(id);
  jaira('archive', id);
  await panel().getByRole('button', { name: 'More actions' }).waitFor();
  await refusedGone(id, 'POST', /\/restore$/, () => more('Restore'), closePanel, 'not restored');
});

test('Restore refused on the Logbook page says why in its row, not in a toast too', async () => {
  await home();
  const id = ticket('stays filed');
  jaira('archive', id);
  await page.route((u) => u.pathname.endsWith('/restore'), (r) => r.fulfill({ status: 409, json: { error: 'refused' } }));
  await toView('logbook');
  await page.getByRole('button', { name: `Restore ${show(id).handle}` }).click();
  await page.getByRole('alert').getByText('refused').waitFor();
  assert.equal(await toast().count(), 0);
});

test('a refusal for a ticket the panel no longer shows is told, one on screen is not told twice', async () => {
  await home();
  const id = ticket('unseen under j', 'signoff');
  const other = ticket('the next one', 'signoff');
  await inLane(other, 'signoff'); // on screen before a card is clicked
  await openPanel(id);
  await refusedGone(id, 'POST', /\/move$/, () => page.keyboard.press('a'), () => openPanel(other), 'not accepted');
  await page.unrouteAll();
  await openPanel(id);
  const release = await holdBack('POST', /\/move$/, true);
  await signoffBox().getByRole('button', { name: 'Accept', exact: true }).click();
  await release();
  await panel().getByRole('alert').getByText('refused').waitFor();
  assert.equal(await toast().count(), 0);
});

test('Ctrl K opened before the board has loaded lists the recent tickets when it arrives', async () => {
  await home();
  const id = ticket('late board');
  await inLane(id, 'todo');
  const release = await holdBack('GET', /\/board$/);
  await page.reload();
  await page.getByRole('button', { name: 'Search', exact: true }).first().waitFor();
  await openSearch();
  await chosen().waitFor();
  const before = await chosen().innerText();
  await release();
  await option(/late board/).waitFor();
  assert.equal(await chosen().innerText(), before, 'the rows that arrive do not take the choice');
});

test('a move empties only the question the screen showed: one asked since stays', async () => {
  // The ticket in human asking q; the page has it on screen.
  const asks = async (name: string, q: string) => {
    const id = ticket(name);
    jaira('move', id, '--to', 'human', '--question', 'old?');
    if (!q) jaira('set', id, 'question=');
    await home();
    await inLane(id, 'human');
    if (q) await card(id).getByText('Asks you', { exact: true }).waitFor();
    return id;
  };
  const stays = async (id: string, to: string) => {
    await onDisk(id, to);
    assert.equal(show(id).question, 'new?');
    assert.doesNotMatch(readFileSync(file(id), 'utf8'), /Question was: new\?/);
  };
  for (const q of ['old?', '']) {
    // Drag, then Move it after the dialog asked for the note.
    let id = await asks(`asked since, drag ${q}`, q);
    await drag(id, 'todo');
    await dialog().getByLabel('What is still open').fill('why');
    jaira('set', id, 'question=new?');
    await button('Move it').click();
    await stays(id, 'todo');

    // m, then the lane picker.
    id = await asks(`asked since, picker ${q}`, q);
    await pick(id);
    await page.keyboard.press('m');
    await picker().waitFor();
    jaira('set', id, 'question=new?');
    await picker().getByRole('button', { name: 'Implementing' }).click();
    await dialog().getByLabel('What is still open').fill('why');
    await button('Move it').click();
    await stays(id, 'in-progress');
  }
  // The question on screen is emptied and kept.
  const id = await asks('asked and read', 'old?');
  await drag(id, 'todo');
  await dialog().getByLabel('What is still open').fill('why');
  await button('Move it').click();
  await onDisk(id, 'todo');
  assert.equal(show(id).question, '');
  assert.match(readFileSync(file(id), 'utf8'), /Question was: old\?/);
});

test('Waiting for me opens from the sidebar with the ticket that waits, and leads back to the board', async () => {
  const { one, toOne } = await repoTwo();
  await page.goto(url);
  const id = ticket('waits on a phone', 'signoff');
  await toOne(); // the link leads to the repository on screen
  await page.getByRole('complementary').getByRole('link', { name: 'Waiting for me' }).click();
  await page.waitForURL(/\/waiting\?project=/);
  await page.getByText(show(id).handle).first().waitFor();
  await page.getByRole('button', { name: /^Questions/ }).click();
  await page.getByText(show(id).handle).first().waitFor({ state: 'detached' });
  await page.locator(`a[href="/?repo=${one}"]`).click();
  await inLane(id, 'signoff');
});

test('the assignee of a ticket on its ref is changed without a pull, and from outside only a phone writes it', async (t) => {
  const at = await withRemote(t);
  const { id } = JSON.parse(jaira('create', 'only on its ref', '--goal', 'g', '--context', 'c', '--dod', 'd', '--assignee', 'e2e', '--json'));
  assert.ok(!existsSync(join(repo, '.jaira', 'tickets')) || !readdirSync(join(repo, '.jaira', 'tickets')).some((f) => f.startsWith(id)), 'the ticket has a file here');
  await page.goto(`${at}#?ticket=${id}`);
  await page.reload();
  const box = panel().getByLabel('Assignee', { exact: true });
  await box.waitFor();
  assert.equal(await panel().getByLabel('Goal', { exact: true }).getAttribute('readonly'), null);
  const names = await box.evaluate((i: HTMLInputElement) => [...(i.list?.options ?? [])].map((o) => o.value));
  assert.ok(names.includes('e2e'), `proposed: ${names}`);
  await box.fill('grace');
  await box.press('Enter');
  await until(() => show(id).assignee === 'grace', 'the assignee never reached the ref');
  assert.ok(!existsSync(join(repo, '.jaira', 'tickets')) || !readdirSync(join(repo, '.jaira', 'tickets')).some((f) => f.startsWith(id)), 'assigning brought a file');

  if (process.env.JAIRA_E2E_BROWSER === 'firefox') return; // the two switches below are Chromium's
  // As through a private proxy: another host name, taken for a secure one.
  const [own, loopback] = await serve(0, '--allow-host', 'board.test');
  t.after(() => own.kill());
  const outside = loopback.replace('127.0.0.1', 'board.test');
  const far = await chromium.launch({ channel: 'chromium', args: ['--host-resolver-rules=MAP board.test 127.0.0.1', `--unsafely-treat-insecure-origin-as-secure=${new URL(outside).origin}`] });
  t.after(() => far.close());
  const phone = await far.newPage({ viewport: { width: 390, height: 800 } });
  phone.setDefaultTimeout(8000);
  let phones = ['cGhvbmU='];
  await phone.route('**/p/*/api/phone', (r) => r.fulfill({ json: { host: 'board.test', now: Date.now() / 1000, session_seconds: 3600, enrolling: false, phones, decisions: [] } }));
  await phone.goto(`${outside}#?ticket=${id}`);
  const side = phone.locator('aside.panel');
  await side.getByRole('button', { name: 'Unlock to change it' }).waitFor();
  await side.getByText('grace', { exact: true }).waitFor();
  assert.equal(await side.getByRole('textbox', { name: 'Assignee' }).count() + await side.getByRole('combobox', { name: 'Assignee' }).count(), 0);
  phones = [];
  await phone.reload();
  await side.getByText('jaira web device add').waitFor();
  assert.equal(await side.getByRole('button', { name: 'Unlock to change it' }).count(), 0);

  // A linked worktree takes no write from a phone, and says where to make it.
  phones = ['cGhvbmU='];
  const tree = join(mkdtempSync(join(root, 'linked-')), 'tree');
  run('git', 'worktree', 'add', '-q', '--detach', tree);
  t.after(() => run('git', 'worktree', 'remove', '--force', tree));
  cpSync(join(repo, '.jaira'), join(tree, '.jaira'), { recursive: true });
  // As a second 'jaira web' started in the worktree does: the running one serves it too.
  const added = await fetch(`${loopback}api/repos`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ root: tree }) });
  assert.ok(added.ok, `adding the worktree answered ${added.status}`);
  const { key } = ((await (await fetch(`${loopback}api/repos`)).json()) as { key: string; name: string }[]).find((r) => r.name === 'tree')!;
  await phone.goto(`${outside}#/${key}/board?ticket=${id}`);
  await side.getByText('open the board of the main checkout').waitFor();
  assert.equal(await side.getByRole('button', { name: 'Unlock to change it' }).count(), 0);
});

// A phone with a storage of its own, on the board at address.
async function phone(t: TestContext, address: string, init?: () => void) {
  const context = await browser.newContext({ viewport: { width: 390, height: 844 } });
  t.after(() => context.close());
  const p = await context.newPage();
  p.setDefaultTimeout(8000);
  p.on('pageerror', (e) => errors.push(e.message));
  if (init) await p.addInitScript(init);
  await p.goto(address);
  await p.locator('section.lane').first().waitFor();
  return p;
}
const views = (p: Page) => p.getByRole('group', { name: 'Show lanes as' });
const view = (p: Page, name: 'Swipe' | 'List') => views(p).getByRole('button', { name, exact: true });
const isPressed = (p: Page, name: 'Swipe' | 'List') => views(p).getByRole('button', { name, exact: true, pressed: true }).waitFor();
const fold = (p: Page, id: string) => p.locator(`section[data-lane="${id}"] h2 button`);
const isOpen = (p: Page, id: string, open: boolean) => p.locator(`section[data-lane="${id}"] h2 button[aria-expanded="${open}"]`).waitFor();
const listed = (p: Page) => p.locator('section.lane').evaluateAll((s) => s.map((e) => e.getAttribute('data-lane')));
const map = (p: Page) => p.getByRole('group', { name: 'Pipeline, one mark per ticket' });

test('at phone width the lanes list below each other, unfold, and are kept over a reload', async (t) => {
  await home();
  const board = await freshRepo(t, 'listed');
  const add = (title: string, lane: string) => {
    const { id } = JSON.parse(board.at(bin, 'create', title, '--goal', 'g', '--context', 'c', '--dod', 'd', '--assignee', 'e2e', '--json'));
    if (lane !== 'backlog') board.at(bin, 'move', id, '--to', lane, '--force');
    return id as string;
  };
  const backlog = add('alpha waiting', 'backlog');
  const todo = add('alpha ready', 'todo');
  add('delta finished', 'done');
  const address = `${url}#/${board.key}/board`;
  const p = await phone(t, address);
  const cardOn = (id: string) => p.locator(`li[data-card="${id}"]:not([inert])`);

  await isPressed(p, 'Swipe');
  await map(p).waitFor();
  await view(p, 'List').click();
  await isPressed(p, 'List');
  assert.deepEqual(await listed(p), ['backlog', 'todo', 'done']);
  assert.equal(await p.locator('h2 button[aria-expanded="false"]').count(), 3);
  assert.equal(await p.locator('li[data-card]').count(), 0);
  assert.equal(await map(p).count(), 0);
  assert.equal(await p.locator('section[data-lane="todo"]').getByRole('button', { name: /^Todo 1$/i }).count(), 1);
  await p.locator('section[data-lane="done"]').getByRole('button', { name: 'File away' }).waitFor();

  await fold(p, 'todo').focus();
  await p.keyboard.press('Enter');
  await isOpen(p, 'todo', true);
  await cardOn(todo).waitFor();

  await p.reload();
  await isPressed(p, 'List');
  await isOpen(p, 'todo', true);
  await isOpen(p, 'done', false);

  // A filter unfolds every match; what is folded under it is not kept.
  const filter = p.getByLabel('Filter tickets');
  await filter.fill('alpha');
  await isOpen(p, 'backlog', true);
  await isOpen(p, 'todo', true);
  await fold(p, 'todo').click();
  await isOpen(p, 'todo', false);
  await filter.fill('');
  await isOpen(p, 'done', false);
  await isOpen(p, 'backlog', false);
  await isOpen(p, 'todo', true);
  await filter.blur();

  // The keys pass the folded lane above.
  await p.keyboard.press('j');
  await p.locator(`li[data-card="${todo}"] button.title:focus`).waitFor();
  await p.keyboard.press('m');
  const moving = p.getByRole('dialog', { name: 'Move to lane' });
  await moving.getByRole('heading', { name: /alpha ready/ }).waitFor();
  await p.keyboard.press('Escape');
  await moving.waitFor({ state: 'detached' });
  await fold(p, 'todo').click();
  await cardOn(todo).waitFor({ state: 'detached' });
  await p.keyboard.press('m');
  await p.keyboard.press('j');
  await p.waitForTimeout(300);
  assert.equal(await moving.count(), 0, 'm took a card of a folded lane');
  assert.equal(await cardOn(backlog).count(), 0);

  const wide = () => p.evaluate(() => [...document.querySelectorAll('.board, html')].some((e) => e.scrollWidth > e.clientWidth));
  assert.equal(await wide(), false, 'the list scrolls sideways');

  await p.setViewportSize({ width: 1200, height: 844 });
  await map(p).waitFor();
  assert.equal(await views(p).count(), 0);
  assert.ok((await listed(p)).length > 3);
  await p.setViewportSize({ width: 390, height: 844 });
  await isPressed(p, 'List');

  await p.evaluate(() => {
    for (const k of Object.keys(localStorage)) if (k.startsWith('jaira.board.')) localStorage.setItem(k, '{broken');
  });
  await p.reload();
  await isPressed(p, 'Swipe');
  await view(p, 'List').click();
  assert.equal(await p.locator('h2 button[aria-expanded="true"]').count(), 0);

  const refused = await phone(t, address, () => {
    Object.defineProperty(window, 'localStorage', { get: () => { throw new DOMException('denied', 'SecurityError'); } });
  });
  await isPressed(refused, 'Swipe');
  await view(refused, 'List').click();
  await isOpen(refused, 'todo', false);
});

test('in the list a card dragged onto a folded lane moves there', async (t) => {
  await home();
  const id = ticket('dragged in the list', 'todo');
  ticket('keeps the target filled', 'backlog');
  await inLane(id, 'todo');
  const p = await phone(t, page.url());
  await view(p, 'List').click();
  await fold(p, 'todo').click();
  await p.locator(`li[data-card="${id}"]`).hover();
  await p.mouse.down();
  const target = p.locator('section[data-lane="backlog"] header');
  await target.hover();
  await target.hover();
  await p.mouse.up();
  await onDisk(id, 'backlog');
  await isOpen(p, 'backlog', false);
});

// Somebody on a computer of their own, whom the page's person can write to. A
// name of its own in each test: a new key under a known one is asked about.
async function withPerson(t: TestContext, name: string) {
  const at = await withRemote(t);
  const bare = run('git', 'remote', 'get-url', 'origin').trim();
  const dir = mkdtempSync(join(root, `${name}-`));
  const theirs = { ...env, HOME: `${dir}-home`, JAIRA_HOME: join(`${dir}-home`, '.jaira') };
  mkdirSync(theirs.JAIRA_HOME, { recursive: true });
  writeFileSync(join(theirs.JAIRA_HOME, 'name'), `${name}\n`);
  const there = (cmd: string, ...args: string[]) => execFileSync(cmd, args, { cwd: dir, env: theirs, encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'] });
  there('git', 'clone', '-q', bare, '.');
  there('git', 'config', 'user.name', name);
  there('git', 'config', 'user.email', `${name}@example.invalid`);
  there(bin, 'init');
  const id = ticket('theirs to do');
  jaira('set', id, `assignee=${name}`);
  // Each makes the key the other one's messages are encrypted for, and reads
  // what the others made.
  const people = () => run('git', 'ls-remote', 'origin', 'refs/jaira/people');
  for (const read of [() => jaira('inbox'), () => there(bin, 'inbox')]) {
    const was = people();
    read();
    await until(() => people() !== was, 'the key never reached the remote');
  }
  jaira('inbox');
  // A question a chat asks on this computer, filed as the cockpit does.
  const asked = join(env.JAIRA_HOME!, 'questions', '2026-12');
  mkdirSync(asked, { recursive: true });
  const question = join(asked, `20261227T100000000Z-repo-${randomBytes(4).toString('hex')}.json`);
  writeFileSync(question, JSON.stringify({ asked: '2026-12-27T10:00:00Z', project: repo, ticket: null, title: 'chat', question: 'Blue or green here?', options: ['Blue it is', 'Green it is'], answered: null, settled: null }));
  t.after(() => rmSync(question, { force: true }));
  return { at, id, there, question };
}
// closed: settled without an answer, as the record says it.
const isClosed = (question: string) => JSON.parse(readFileSync(question, 'utf8')).settled === 'dismissed';
const inboxOf = (there: (cmd: string, ...args: string[]) => string) => there(bin, 'inbox', '--json');

test('Messages shows the open questions and the chat, writes back, and keeps an unsent text', async (t) => {
  const { at, id, there, question: record } = await withPerson(t, 'grace');
  const { handle } = show(id);
  jaira('milestone', 'create', 'runde-mail', id);
  there(bin, 'msg', 'e2e', `is @${handle} in @runde-mail? <img src=x onerror="window.pwned=1">`);
  jaira('fetch');
  await page.goto(at);
  const nav = page.getByRole('complementary', { name: 'Navigation' });
  const entry = nav.getByRole('button', { name: /^Messages/ });
  await until(async () => /Messages, \d+ unread/.test((await entry.getAttribute('aria-label')) ?? ''), 'no number beside Messages');
  const count = async () => Number(/\d+/.exec((await entry.getAttribute('aria-label')) ?? '0')![0]);
  const before = await count();
  assert.ok(before >= 2, `unread ${before}`);
  await entry.click();

  const messages = page.getByRole('region', { name: 'Messages' });
  const question = messages.getByRole('button', { name: /^question from a chat/ });
  await question.click();
  await messages.getByText('Green it is').waitFor();
  await messages.getByText('Answer it in the chat on the computer').waitFor();
  assert.equal(await question.getAttribute('aria-expanded'), 'true');

  await messages.getByRole('button', { name: /^(?!Done).*is @/s }).first().click();
  const talk = messages.getByRole('region', { name: 'Conversation' });
  await talk.getByRole('heading', { name: 'grace' }).waitFor();
  await page.waitForURL(/\/messages\?at=chat/);
  await talk.getByText('<img src=x').waitFor();
  assert.equal(await page.evaluate(() => (window as { pwned?: number }).pwned), undefined);
  await until(async () => (await count()) < before, 'the message stays unread');

  // What it names opens.
  await talk.getByRole('button', { name: `@${handle}` }).click();
  await panel().getByRole('heading', { name: 'theirs to do' }).waitFor();
  await page.keyboard.press('Escape');
  await panel().waitFor({ state: 'detached' });
  await talk.getByRole('button', { name: '@runde-mail' }).click();
  const milestone = page.getByRole('dialog', { name: 'runde-mail' });
  await milestone.getByText('0 of 1 done').waitFor();
  await milestone.getByRole('button', { name: new RegExp(handle) }).click();
  await panel().getByRole('heading', { name: 'theirs to do' }).waitFor();
  await page.keyboard.press('Escape');

  const box = talk.getByRole('textbox', { name: 'Message to grace' });
  await box.fill('kept over a reload');
  await page.reload();
  assert.equal(await box.inputValue(), 'kept over a reload');
  // Not sent: the text stays.
  await page.route('**/api/messages/send', (r) => r.fulfill({ status: 409, json: { error: 'the remote said no' } }));
  await talk.getByRole('button', { name: 'Send' }).click();
  await talk.getByRole('alert').filter({ hasText: 'the remote said no What you typed is kept.' }).waitFor();
  assert.equal(await box.inputValue(), 'kept over a reload');
  await page.unrouteAll();
  await talk.getByRole('button', { name: 'Send' }).click();
  await talk.getByText('Sent.').waitFor();
  assert.equal(await box.inputValue(), '');
  await talk.getByRole('listitem').filter({ hasText: 'kept over a reload' }).waitFor();
  there(bin, 'fetch');
  assert.match(inboxOf(there), /kept over a reload/);

  // Back leads to the notifications, and a question is closed, not marked done.
  await messages.getByRole('button', { name: /^Notifications/ }).click();
  await question.waitFor();
  await page.goBack();
  await talk.waitFor();
  await page.goForward();
  await messages.getByText('It is not known which session asked').waitFor();
  assert.equal(await messages.getByRole('button', { name: /^Done:.*Blue or green/ }).count(), 0);
  await messages.getByRole('button', { name: /^Close without an answer: Blue or green here/ }).click();
  await question.waitFor({ state: 'detached' });
  assert.ok(isClosed(record), readFileSync(record, 'utf8'));
  // The address the terminal's readers know.
  await page.goto(`${at}messages#chat`);
  await messages.getByRole('list', { name: 'People' }).waitFor();
  await page.waitForURL(/#\/.*\/messages\?at=chat$/);
});

test('Messages on a phone: locked until unlocked, one column, and a message sent with its signature', { skip: process.env.JAIRA_E2E_BROWSER === 'firefox' }, async (t) => {
  const { there, question } = await withPerson(t, 'linus');
  const fresh = question.replace('20261227T100000000Z', '20261227T110000000Z');
  writeFileSync(fresh, JSON.stringify({ ...JSON.parse(readFileSync(question, 'utf8')), asked: new Date().toISOString(), question: 'Round or square?' }));
  t.after(() => rmSync(fresh, { force: true }));
  there(bin, 'msg', 'e2e', 'are you there?');
  jaira('fetch');
  const { phone, carried } = await registered(t);
  await phone.goto('https://board.test/waiting');
  await phone.getByRole('link', { name: /^Messages, \d+ unread$/ }).click();
  const messages = phone.getByRole('region', { name: 'Messages' });
  await messages.getByText('Messages are shown only while the page is unlocked').waitFor();
  assert.equal(await phone.getByText('are you there?').count(), 0);
  const unlock = messages.getByRole('button', { name: 'Unlock to read' });
  await until(() => unlock.isEnabled(), 'Unlock stays off');
  await unlock.click();

  await messages.getByRole('button', { name: /^question from a chat.*Blue or green/s }).click();
  assert.match((await messages.getByRole('link', { name: 'Answer under Waiting' }).getAttribute('href'))!, /^\/waiting\?project=.+#waiting$/);
  const fits = () => phone.evaluate(() => document.documentElement.scrollWidth <= innerWidth && [...document.querySelectorAll('.view *')].every((e) => e.getBoundingClientRect().right <= innerWidth + 0.5));
  assert.ok(await fits(), 'the notifications are wider than the phone');
  await messages.getByRole('button', { name: /^Chat/ }).click();
  const people = messages.getByRole('list', { name: 'People' });
  await people.getByRole('button', { name: /^linus/ }).click();
  const talk = messages.getByRole('region', { name: 'Conversation' });
  await talk.getByText('are you there?').waitFor();
  assert.equal(await people.isVisible(), false);
  await talk.getByRole('textbox', { name: 'Message to linus' }).fill('from the phone, signed');
  await talk.getByRole('button', { name: 'Send' }).click();
  await talk.getByText('Sent.').waitFor();
  assert.ok(await fits(), 'the conversation is wider than the phone');
  assert.ok(carried.some((c) => c.includes('/api/changes')) && !carried.some((c) => c.includes('/api/messages/send')), 'not sent as a signed change');
  there(bin, 'fetch');
  assert.match(inboxOf(there), /from the phone, signed/);
  await talk.getByRole('button', { name: 'Back to the people' }).click();
  await people.getByRole('button', { name: /^linus/ }).waitFor();

  // Waiting closes several: ticked beforehand is only what is older than a day.
  await phone.goto('https://board.test/waiting');
  await phone.getByRole('button', { name: 'Close several questions… (2 open)' }).click();
  const several = phone.getByRole('dialog', { name: 'Close questions without an answer?' });
  assert.deepEqual([await several.getByRole('checkbox', { name: /Blue or green/ }).isChecked(), await several.getByRole('checkbox', { name: /Round or square/ }).isChecked()], [true, false]);
  assert.ok(await several.evaluate((e) => e.scrollWidth <= e.clientWidth && e.getBoundingClientRect().right <= innerWidth), 'the dialog is wider than the phone');
  const writes = () => carried.filter((c) => c.includes('/api/changes')).length;
  const before = writes();
  await several.getByRole('button', { name: 'Close 1 question' }).click();
  await phone.getByRole('button', { name: 'Close several questions… (1 open)' }).waitFor();
  assert.deepEqual([isClosed(question), isClosed(fresh), writes()], [true, false, before + 1]);
});

test('no page error in any of it', () => assert.deepEqual(errors, []));

// What this checkout holds of a ticket after a write of the page: nothing where it
// lay only on its ref, else one file, which may stay the older copy it was.
function assertSettled(id: string, place: string) {
  const files = readdirSync(join(repo, '.jaira', 'tickets')).filter((f) => f.startsWith(id));
  assert.equal(files.length, place === 'ref' ? 0 : 1, `${place}: ${files}`);
}

// A board with a remote and a server of its own, and tickets that have no
// current file in the served checkout: the panel decides them on their ref.
async function decidingBoard(t: TestContext) {
  const bare = join(root, `decide-${++remotes}.git`);
  run('git', 'init', '-q', '--bare', bare);
  run('git', 'remote', 'add', 'origin', bare);
  t.after(() => run('git', 'remote', 'remove', 'origin'));
  const [own, at] = await serve();
  t.after(() => own.kill());
  // In signoff or asking in human; 'ref' takes the file away, 'behind' puts the
  // one from before those moves back.
  const lies = (place: 'ref' | 'behind' | 'file', title: string, l: 'signoff' | 'human', { open: criteria = [] as string[], commit = true } = {}) => {
    const { id } = JSON.parse(jaira('create', title, '--goal', 'g', '--context', 'c', '--dod', 'd', '--assignee', 'e2e', '--json'));
    jaira('pull', id);
    const path = file(id);
    const before = readFileSync(path, 'utf8').replace(/^updated-at: .*\n/m, '').replace(/\n---\n/, '\nupdated-at: 2000-01-01T00:00:00Z\n---\n');
    if (l === 'human') jaira('move', id, '--to', 'human', '--question', 'Blue or green?');
    else {
      jaira('dod', id, '1', '--done', '--proof', 'x');
      if (commit) {
        writeFileSync(join(repo, id), 'x');
        run('git', 'add', id);
        run('git', 'commit', '-qm', `feat(${show(id).handle}): x`);
      }
      jaira('move', id, '--to', 'signoff', '--what', 'w', '--why', 'y', '--resolves', 'r', '--force');
      for (const text of criteria) jaira('dod', id, '--add', text);
    }
    if (place === 'ref') rmSync(path);
    else if (place === 'behind') writeFileSync(path, before);
    return { id, settled: () => assertSettled(id, place) };
  };
  const open = async (id: string) => {
    await page.goto(at);
    await page.reload();
    await openPanel(id);
    assert.equal(await panel().getByText('jaira pull').count(), 0);
  };
  // Another clone writes text on the ticket, as a note unless told, and sends it.
  const teammate = (id: string, text: string, write = ['note', id]) => {
    const other = join(root, `other-${++remotes}`);
    // A home of its own, or the server lists the clone as a repository.
    const theirs = { ...env, HOME: `${other}-home`, JAIRA_HOME: join(`${other}-home`, '.jaira') };
    mkdirSync(theirs.HOME, { recursive: true });
    execFileSync('git', ['clone', '-q', bare, other], { env: theirs, stdio: 'ignore' });
    const there = (cmd: string, ...args: string[]) => execFileSync(cmd, args, { cwd: other, env: theirs, stdio: 'ignore' });
    there('git', 'config', 'user.name', 'e2e');
    there('git', 'config', 'user.email', 'e2e@example.invalid');
    there(bin, 'init');
    there(bin, 'fetch');
    there(bin, 'pull', id);
    there(bin, ...write, text);
  };
  return { lies, open, teammate, bare };
}
let remotes = 0;

test('a card on its ref or behind it is dragged, moved, bulk moved and claimed like any other', async (t) => {
  const b = await decidingBoard(t);
  const make = (place: 'ref' | 'behind' | 'file', title: string) => {
    const id = ticket(title, 'backlog');
    jaira('pull', id);
    const path = file(id);
    const before = readFileSync(path, 'utf8').replace(/^updated-at: .*\n/m, '').replace(/\n---\n/, '\nupdated-at: 2000-01-01T00:00:00Z\n---\n');
    jaira('move', id, '--to', 'todo');
    if (place === 'ref') rmSync(path);
    else if (place === 'behind') writeFileSync(path, before);
    return { id, settled: () => assertSettled(id, place) };
  };
  const onRef = make('ref', 'dragged on its ref');
  const behind = make('behind', 'picked behind');
  const changed = make('ref', 'changed meanwhile');
  const plain = make('file', 'plain beside them');
  await b.open(onRef.id);

  // The panel: Claim, Release and Move.
  await panel().getByRole('button', { name: 'Claim', exact: true }).click();
  const claimed = () => run('git', 'show', `refs/jaira/tickets/${onRef.id}:${onRef.id}.md`).includes('web:e2e');
  await until(claimed, 'never claimed');
  await panel().getByRole('button', { name: 'Release', exact: true }).click();
  await until(() => !claimed(), 'never released');
  // The ref has it before the page does, and a move of the version before is refused.
  await panel().getByRole('button', { name: 'Claim', exact: true }).waitFor();
  await panel().getByRole('button', { name: /^Move/ }).click();
  await picker().getByRole('button', { name: 'Backlog', exact: true }).click();
  await onDisk(onRef.id, 'backlog');
  await page.keyboard.press('Escape');

  await drag(onRef.id, 'todo');
  await onDisk(onRef.id, 'todo');
  await inLane(behind.id, 'todo');
  await card(behind.id).getByRole('button').focus();
  await page.keyboard.press('m');
  await picker().getByRole('button', { name: 'Backlog', exact: true }).click();
  await onDisk(behind.id, 'backlog');
  // Its old file held something the ref never had: the page says where it is kept.
  await dialog().getByText('a copy is in').waitFor();
  await button('Close').click();

  // Another clone writes one of the cards while it is in the air.
  for (const id of [onRef.id, changed.id, plain.id]) await pick(id);
  await hold(changed.id, 'backlog');
  b.teammate(changed.id, 'from elsewhere');
  await page.mouse.up();
  await dialog().getByText('read it again').waitFor();
  await onDisk(onRef.id, 'backlog');
  await onDisk(plain.id, 'backlog');
  assert.equal(show(changed.id).status, 'todo');
  await page.reload();
  await drag(changed.id, 'backlog');
  await onDisk(changed.id, 'backlog');
  for (const c of [onRef, behind, changed]) c.settled();
});

// The refusals on screen are of the ticket before another clone wrote it: no
// override until the rules of what is there now have been listed.
for (const bulk of [false, true]) test(`after "changed since" no override before the new rules are listed${bulk ? ', in a bulk move' : ''}`, async (t) => {
  const b = await decidingBoard(t);
  const changed = b.lies('ref', `ruled meanwhile ${bulk}`, 'signoff', { open: ['second'] });
  const other = bulk ? b.lies('ref', 'ruled beside it', 'signoff', { open: ['second'] }) : null;
  await b.open(changed.id);
  await page.keyboard.press('Escape');
  if (other) for (const id of [other.id, changed.id]) await pick(id);
  await drag(changed.id, 'done');
  await button('Move anyway').waitFor();

  b.teammate(changed.id, 'added elsewhere', ['dod', changed.id, '--add']);
  await button('Move anyway').click();
  await override().click();
  await dialog().getByText('read it again').waitFor();
  // The card beside it was not written meanwhile: it is forced as asked.
  if (other) await onDisk(other.id, 'done');
  await until(() => button('Move it').isEnabled(), 'Move it never came back');
  assert.equal(await button('Move anyway').count(), 0);
  await page.keyboard.press('f');
  assert.equal(await override().count(), 0);
  assert.equal(show(changed.id).status, 'signoff');

  await button('Move it').click();
  await dialog().getByText('added elsewhere').waitFor();
  await button('Move anyway').click();
  await override().click();
  await onDisk(changed.id, 'done');
  changed.settled();
});

for (const place of ['ref', 'behind'] as const) {
  test(`accept, give back and answer a ticket that lies ${place}`, async (t) => {
    const b = await decidingBoard(t);
    const accepted = b.lies(place, `accept ${place}`, 'signoff');
    await b.open(accepted.id);
    await signoffBox().getByRole('button', { name: 'Accept', exact: true }).click();
    await onDisk(accepted.id, 'done');
    accepted.settled();

    const given = b.lies(place, `give back ${place}`, 'signoff');
    await b.open(given.id);
    await signoffBox().getByRole('button', { name: 'Give back' }).click();
    await asked('Give back').getByRole('textbox', { name: 'What is still open' }).fill(`edge of ${place}`);
    await asked('Give back').getByRole('button', { name: 'Give back' }).click();
    await onDisk(given.id, 'in-progress');
    assert.match(jaira('show', given.id), new RegExp(`edge of ${place}`));
    given.settled();

    const answered = b.lies(place, `answer ${place}`, 'human');
    await b.open(answered.id);
    await answerField().fill('green');
    await answerButton().click();
    await onDisk(answered.id, 'in-progress');
    assert.equal(show(answered.id).question, '');
    answered.settled();
  });
}

// 'file': the page shows a current file, which goes old under it.
for (const place of ['ref', 'file'] as const) test(`a decision on a ${place} ticket another clone wrote meanwhile keeps the text, and the next press lands`, async (t) => {
  const b = await decidingBoard(t);
  const { id, settled } = b.lies(place, `meanwhile ${place}`, 'human');
  // No live updates: the panel keeps what it showed.
  await page.route('**/api/events', (r) => r.abort());
  await b.open(id);
  await answerField().fill('my typed answer');

  b.teammate(id, 'written elsewhere');
  // The background fetch of the served checkout.
  if (place === 'file') jaira('fetch');

  await answerButton().click();
  await panel().getByRole('alert').filter({ hasText: 'read it again' }).waitFor();
  assert.equal(await answerField().inputValue(), 'my typed answer');
  assert.equal(show(id).status, 'human');
  await tab('Notes');
  await panel().getByText('written elsewhere').waitFor();
  await answerButton().click();
  await onDisk(id, 'in-progress');
  settled();
});

// The page is live here: a teammate's write reaches the panel behind the dialog
// or under the typed answer, and the press still must not land on it.
const begun = {
  'give back': {
    lane: 'signoff', to: 'in-progress',
    begin: async () => {
      await signoffBox().getByRole('button', { name: 'Give back' }).click();
      await asked('Give back').getByRole('textbox', { name: 'What is still open' }).fill('my typed text');
    },
    kept: () => asked('Give back').getByRole('textbox', { name: 'What is still open' }).inputValue(),
    press: () => asked('Give back').getByRole('button', { name: 'Give back' }).click(),
    refusal: () => asked('Give back').getByRole('alert'),
  },
  reject: {
    lane: 'signoff', to: '',
    begin: async () => {
      await more('Reject…');
      await asked('Reject').getByLabel('Reason to reject').fill('my typed text');
    },
    kept: () => asked('Reject').getByLabel('Reason to reject').inputValue(),
    press: () => asked('Reject').getByRole('button', { name: 'Reject', exact: true }).click(),
    refusal: () => asked('Reject').getByRole('alert'),
  },
  answer: {
    lane: 'human', to: 'in-progress',
    begin: () => answerField().fill('my typed text'),
    kept: () => answerField().inputValue(),
    press: () => answerButton().click(),
    refusal: () => questionBox().getByRole('alert'),
  },
} as const;

for (const place of ['ref', 'file'] as const) for (const [name, way] of Object.entries(begun)) {
  test(`${name} on a ${place} ticket written by a teammate after it was begun is refused, then lands`, async (t) => {
    const b = await decidingBoard(t);
    const { id } = b.lies(place, `${name} begun ${place}`, way.lane);
    await b.open(id);
    await way.begin();
    b.teammate(id, 'STOP do not touch this');
    jaira('fetch');
    await panel().locator('#panel-notes').getByText('STOP do not touch this').waitFor({ state: 'attached' });

    await way.press();
    await way.refusal().filter({ hasText: 'read it again' }).waitFor();
    assert.equal(await way.kept(), 'my typed text');
    assert.equal(show(id).status, way.lane);
    await way.press();
    if (way.to) await onDisk(id, way.to);
    else await card(id).waitFor({ state: 'detached' });
  });
}

// The own note fetches before it writes on a ref: the teammate's write comes in
// with it, unread. No fetch and no show in between, or the page would have it.
for (const place of ['ref', 'behind'] as const) test(`an own note on a ${place} ticket carries no unfetched write of a teammate into the answer`, async (t) => {
  const b = await decidingBoard(t);
  const { id, settled } = b.lies(place, `own note ${place}`, 'human');
  await b.open(id);
  await answerField().fill('my typed text');
  b.teammate(id, 'STOP do not touch this');
  await tab('Notes');
  assert.equal(await panel().getByText('STOP do not touch this').count(), 0);
  await panel().getByLabel('New note').fill('mine');
  await panel().getByRole('button', { name: 'Add note' }).click();
  await panel().getByText('STOP do not touch this').waitFor();

  await answerButton().click();
  await questionBox().getByRole('alert').filter({ hasText: 'read it again' }).waitFor();
  assert.equal(await answerField().inputValue(), 'my typed text');
  assert.equal(show(id).status, 'human');
  await answerButton().click();
  await onDisk(id, 'in-progress');
  settled();
});

test('closing the dialog or clearing the answer begins anew', async (t) => {
  const b = await decidingBoard(t);
  for (const [name, way] of Object.entries(begun)) {
    const { id } = b.lies('ref', `${name} anew`, way.lane);
    await b.open(id);
    await way.begin();
    if (name === 'answer') await answerField().fill('');
    else await closeAsked(name === 'reject' ? 'Reject' : 'Give back');
    b.teammate(id, 'read before beginning again');
    jaira('fetch');
    await panel().locator('#panel-notes').getByText('read before beginning again').waitFor({ state: 'attached' });
    await way.begin();
    await way.press();
    if (way.to) await onDisk(id, way.to);
    else await card(id).waitFor({ state: 'detached' });
  }
});

for (const place of ['file', 'behind'] as const) test(`a field the person saves after beginning refuses no decision (${place})`, async (t) => {
  const b = await decidingBoard(t);
  const assignee = () => panel().getByLabel('Assignee', { exact: true });

  // The answer is typed, then the assignee saved, then the answer sent.
  const answered = b.lies(place, `own save answer ${place}`, 'human');
  await b.open(answered.id);
  await answerField().fill('green');
  await tab('Overview');
  await assignee().fill('grace');
  await assignee().press('Control+Enter');
  await until(() => show(answered.id).assignee === 'grace', 'assignee not saved');
  await answerButton().click();
  await onDisk(answered.id, 'in-progress');

  // Saved by the very click that opens the dialog, or presses Accept.
  const given = b.lies(place, `own save give back ${place}`, 'signoff');
  await b.open(given.id);
  await tab('Overview');
  await assignee().fill('grace');
  await signoffBox().getByRole('button', { name: 'Give back' }).click();
  await until(() => show(given.id).assignee === 'grace', 'assignee not saved');
  await asked('Give back').getByRole('textbox', { name: 'What is still open' }).fill('an edge');
  await asked('Give back').getByRole('button', { name: 'Give back' }).click();
  await onDisk(given.id, 'in-progress');

  const accepted = b.lies(place, `own save accept ${place}`, 'signoff');
  await b.open(accepted.id);
  await tab('Overview');
  await assignee().fill('grace');
  await signoffBox().getByRole('button', { name: 'Accept', exact: true }).click();
  await onDisk(accepted.id, 'done');
  assert.equal(show(accepted.id).assignee, 'grace');
});

// The Accept dialog: the criteria still open, one box each.
const acceptDialog = () => asked('Accept');
const box = (text: string) => acceptDialog().getByRole('checkbox', { name: new RegExp(`^${text}`) });
const confirmAccept = () => acceptDialog().getByRole('button', { name: 'Accept', exact: true });
const pressAccept = () => signoffBox().getByRole('button', { name: 'Accept', exact: true }).click();

for (const place of ['ref', 'behind', 'file'] as const) {
  test(`Accept with open criteria asks for each one (${place})`, async (t) => {
    const b = await decidingBoard(t);
    const { id } = b.lies(place, `two checks ${place}`, 'signoff', { open: ['seen the dialog', 'seen the card'] });
    await b.open(id);
    await pressAccept();
    assert.equal(await box('seen the dialog').isChecked(), false);
    assert.equal(await box('seen the card').isChecked(), false);
    await confirmAccept().click();
    await acceptDialog().getByRole('alert').filter({ hasText: 'still open' }).waitFor();
    await box('seen the dialog').check();
    await confirmAccept().click();
    await acceptDialog().getByRole('alert').filter({ hasText: 'seen the card' }).waitFor();
    assert.equal(show(id).status, 'signoff');
    assert.equal(show(id).dod_items.filter((i: { done: boolean }) => i.done).length, 1);
    await box('seen the card').check();
    await confirmAccept().click();
    await onDisk(id, 'done');
    await acceptDialog().waitFor({ state: 'detached' });
    const items = show(id).dod_items as { done: boolean; proof: string }[];
    assert.deepEqual(items.map((i) => i.done), [true, true, true]);
    assert.match(items[1].proof, /^confirmed by e2e in the web board on \d{4}-\d\d-\d\d$/);
    assert.match(items[2].proof, /confirmed by e2e in the web board/);
  });
}

test('a criterion reworded meanwhile refuses the press and loses its tick', async (t) => {
  const b = await decidingBoard(t);
  const { id } = b.lies('file', 'reworded', 'signoff', { open: ['seen the old words'] });
  await b.open(id);
  await pressAccept();
  await box('seen the old words').check();
  jaira('dod', id, '2', '--text', 'seen the new words');
  await box('seen the new words').waitFor();
  assert.equal(await box('seen the new words').isChecked(), false);
  // The dialog opened on the version before the reword: that press is refused.
  await confirmAccept().click();
  await acceptDialog().getByRole('alert').waitFor();
  assert.equal(show(id).status, 'signoff');
  assert.equal(show(id).dod_items[1].done, false);
  await box('seen the new words').check();
  await confirmAccept().click();
  await onDisk(id, 'done');
});

test('Accept from the page fetches work that is only on the remote', async (t) => {
  const b = await decidingBoard(t);
  const { id } = b.lies('behind', 'merged on the server', 'signoff', { commit: false });
  await b.open(id);
  await pressAccept();
  const said = panel().getByRole('alert').filter({ hasText: 'push its branch' });
  await said.waitFor();
  // Pushing the branch and pressing again does it, and work committed without
  // the handle is moved by Move anyway: no command is named.
  assert.doesNotMatch(await said.innerText(), /jaira (dod|set|pull|move|claim)|--force/);
  // Another clone commits the work and pushes it; the checkout never fetches.
  const other = join(root, `server-${++remotes}`);
  run('git', 'push', '-q', 'origin', 'HEAD:refs/heads/main');
  execFileSync('git', ['clone', '-q', '-b', 'main', b.bare, other], { env, stdio: 'ignore' });
  const there = (...args: string[]) => execFileSync('git', args, { cwd: other, env, encoding: 'utf8' }).trim();
  there('config', 'user.name', 'e2e');
  there('config', 'user.email', 'e2e@example.invalid');
  writeFileSync(join(other, `server-${id}`), 'x');
  there('add', `server-${id}`);
  there('commit', '-qm', `feat(${show(id).handle}): on the server`);
  there('push', '-q', 'origin', 'HEAD:refs/heads/story');
  const sha = there('rev-parse', 'HEAD');
  await pressAccept();
  await onDisk(id, 'done');
  assert.ok((show(id).commits as string[]).includes(sha), JSON.stringify(show(id).commits));
});

// A ticket with no current file here, in the lane asked for.
function lying(place: 'ref' | 'behind', title: string, l = 'todo') {
  const id = ticket(title, 'backlog');
  jaira('pull', id);
  const path = file(id);
  const before = readFileSync(path, 'utf8').replace(/^updated-at: .*\n/m, '').replace(/\n---\n/, '\nupdated-at: 2000-01-01T00:00:00Z\n---\n');
  jaira('dod', id, '1', '--done', '--proof', 'x');
  if (l !== 'backlog') jaira('move', id, '--to', l, '--force', '--what', 'w', '--why', 'y', '--resolves', 'r');
  if (place === 'ref') rmSync(path);
  else writeFileSync(path, before);
  const held = () => readdirSync(join(repo, '.jaira', 'tickets')).filter((f) => f.startsWith(id));
  return { id, held, settled: () => assertSettled(id, place) };
}

const slotBox = (label: string) => panel().getByLabel(label, { exact: true });
// Typed into a saved box and written.
async function saveBox(label: string, text: string) {
  await slotBox(label).fill(text);
  await slotBox(label).press('Control+Enter');
}

for (const place of ['ref', 'behind'] as const) {
  test(`fields, checklist and tags of a ticket on its ${place} are edited in the panel`, async (t) => {
    const b = await decidingBoard(t);
    const { id, settled } = lying(place, `edit ${place}`);
    await b.open(id);
    const written = async (check: (s: ReturnType<typeof show>) => boolean, what: string) => {
      await until(() => check(show(id)), what);
      settled();
    };
    await saveBox('Goal', `goal of ${place}`);
    await written((s) => s.goal === `goal of ${place}`, 'goal');
    await saveBox('Context', `context of ${place}`);
    await written((s) => s.context === `context of ${place}`, 'context');
    await saveBox('Done when item 1 text', 'reworded here');
    await written((s) => s.dod_items[0].text === 'reworded here', 'item text');
    await saveBox('Done when item 1 proof', 'seen here');
    await written((s) => s.dod_items[0].proof === 'seen here', 'proof');
    await panel().getByLabel('New Done when item').fill('one more');
    await panel().getByLabel('New Done when item').press('Enter');
    await written((s) => s.dod_items.length === 2 && s.dod_items[1].text === 'one more', 'new item');
    await panel().getByRole('button', { name: 'Change tags' }).click();
    await panel().getByLabel('Filter tags').fill(`tag-${place}`);
    await panel().getByLabel('Filter tags').press('Enter');
    await written((s) => (s.tags ?? []).includes(`tag-${place}`), 'tag');
  });

  test(`a teammate writes a ticket on its ${place} while it is edited`, async (t) => {
    const b = await decidingBoard(t);
    let { id } = lying(place, `edit meanwhile ${place}`);
    // No live updates: the panel keeps what it showed.
    await page.route('**/api/events', (r) => r.abort());
    await b.open(id);

    // Another field: the typed one lands.
    b.teammate(id, 'context=theirs', ['set', id]);
    await saveBox('Goal', 'mine');
    await until(() => show(id).goal === 'mine' && show(id).context === 'theirs', 'goal beside their context');

    // The same field: both texts. On another ticket: the save above brought an
    // old file up, and a current one is merged when it is sent.
    ({ id } = lying(place, `edit both ${place}`));
    await b.open(id);
    b.teammate(id, 'goal=their goal', ['set', id]);
    await saveBox('Goal', 'my second goal');
    await panel().getByRole('button', { name: 'Use theirs' }).waitFor();
    assert.equal(await slotBox('Goal').inputValue(), 'my second goal');
    assert.equal(show(id).goal, 'their goal');
    await panel().getByRole('button', { name: 'Use theirs' }).click();

    // Delete is refused, the typed handle stays, the panel shows the new text.
    await b.open(id);
    await more('Delete…');
    const typed = asked('Delete').getByRole('textbox');
    await typed.fill(show(id).handle);
    b.teammate(id, 'goal=written under the dialog', ['set', id]);
    await asked('Delete').getByRole('button', { name: 'Delete for good' }).click();
    await asked('Delete').getByRole('alert').waitFor();
    assert.equal(await typed.inputValue(), show(id).handle);
    await until(async () => (await slotBox('Goal').inputValue()) === 'written under the dialog', 'panel never showed it');
    await asked('Delete').getByRole('button', { name: 'Delete for good' }).click();
    // Asked of the remote: with no live updates the board keeps its card.
    await until(() => run('git', 'ls-remote', b.bare, `refs/jaira/tickets/${id}`) === '', 'never deleted');
  });

  test(`archive, Undo, file away and delete a ticket on its ${place}`, async (t) => {
    const b = await decidingBoard(t);
    const { id, held } = lying(place, `archive ${place}`);
    await b.open(id);
    await more('Archive');
    await card(id).waitFor({ state: 'detached' });
    assert.deepEqual(held(), []);
    await toast().getByRole('button', { name: 'Restore', exact: true }).click();
    await inLane(id, 'todo');
    assert.equal(held().length, place === 'ref' ? 0 : 1);

    const done = lying(place, `file away ${place}`, 'done');
    await b.open(done.id);
    await more('File away');
    await card(done.id).waitFor({ state: 'detached' });
    assert.deepEqual(done.held(), []);
    assert.ok(show(done.id).filed_away.includes('logbook'));

    const gone = lying(place, `delete ${place}`);
    await b.open(gone.id);
    const { handle } = show(gone.id);
    await more('Delete…');
    await asked('Delete').getByRole('textbox').fill(handle);
    await asked('Delete').getByRole('button', { name: 'Delete for good' }).click();
    await card(gone.id).waitFor({ state: 'detached' });
    assert.deepEqual(gone.held(), []);
    assert.equal(run('git', 'ls-remote', b.bare, `refs/jaira/tickets/${gone.id}`), '');
  });

  test(`text typed on a ticket on its ${place} survives an unreachable remote and lands on the next press`, async (t) => {
    const b = await decidingBoard(t);
    const { id, settled } = lying(place, `offline ${place}`);
    await b.open(id);
    run('git', 'remote', 'set-url', 'origin', `${b.bare}-gone`);
    await saveBox('Goal', 'typed while away');
    if (place === 'behind') { // it has a file here, so the write waits for the remote
      await until(() => show(id).goal === 'typed while away', 'goal');
      run('git', 'remote', 'set-url', 'origin', b.bare);
      await panel().getByLabel('New Done when item').fill('item once back');
      await panel().getByLabel('New Done when item').press('Enter');
      await until(() => /typed while away[^]*item once back/.test(run('git', '-C', b.bare, 'show', `refs/jaira/tickets/${id}:${id}.md`)), 'the ref');
      settled();
      return;
    }
    await panel().getByText('nothing was written', { exact: false }).first().waitFor();
    await panel().getByLabel('New Done when item').fill('item while away');
    await panel().getByLabel('New Done when item').press('Enter');
    await until(async () => (await panel().getByText('nothing was written', { exact: false }).count()) > 1, 'item refusal');
    assert.equal(await slotBox('Goal').inputValue(), 'typed while away');
    assert.equal(await panel().getByLabel('New Done when item').inputValue(), 'item while away');
    run('git', 'remote', 'set-url', 'origin', b.bare);
    await slotBox('Goal').press('Control+Enter');
    await until(() => show(id).goal === 'typed while away', 'goal');
    await panel().getByLabel('New Done when item').press('Enter');
    await until(() => show(id).dod_items.length === 2, 'item');
    settled();
  });
}
