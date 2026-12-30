import assert from 'node:assert/strict';
import { test } from 'node:test';
import { md } from './md.ts';

const render = (s: string) => md.parse(s, { async: false }) as string;

test('a picture with a foreign address is a link, not a picture', () => {
  for (const s of [
    '![cat](https://example.com/c.png)',
    '![cat](http://example.com/c.png "title")',
    '![cat](//example.com/c.png)',
    '![cat](\\\\example.com/c.png)',
    '![cat](c.png)',
    '![cat][r]\n\n[r]: https://example.com/c.png',
    '| a |\n|---|\n| ![cat](https://example.com/c.png) |',
    '- **![cat](https://example.com/c.png)**',
  ]) {
    const html = render(s);
    assert.ok(!html.includes('<img'), s);
    assert.match(html, /<a href="[^"]+">cat<\/a>/, s);
  }
});

test('without a description the address is the text of the link', () => {
  assert.match(render('![](https://example.com/c.png)'), /<a href="https:\/\/example\.com\/c\.png">https:\/\/example\.com\/c\.png<\/a>/);
});

test('a picture inside a link keeps the link and loads nothing', () => {
  for (const s of ['[![cat](https://example.com/c.png)](https://example.com/page)', '[**![cat](https://example.com/c.png)**](https://example.com/page)']) {
    const html = render(s);
    assert.ok(!html.includes('<img'), s);
    assert.equal(html.match(/<a /g)?.length, 1, s);
    assert.ok(html.includes('href="https://example.com/page"'), s);
    assert.ok(html.includes('cat'), s);
  }
});

test('a picture the note carries itself stays a picture', () => {
  assert.match(render('![dot](data:image/png;base64,iVBORw0KGgo=)'), /<img src="data:image\/png/);
});

test('the alt text and the address cannot break out', () => {
  const html = render('![<img src=x>](https://example.com/"><img src=y>)');
  assert.ok(!html.includes('<img'), html);
});

test('raw HTML stays text', () => {
  assert.ok(!render('<img src=https://example.com/c.png>').includes('<img'));
});
