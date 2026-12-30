import { Marked, type Token } from 'marked';

// A picture the note carries itself; only that one is ever loaded.
const carried = (href: string) => /^data:image\//i.test(href);

// The href and alt of a picture still hold the character references the note
// was written with; their "&" is left alone, as marked does for its own links.
const escapeToken = (s: string) =>
  s.replace(/&(?!#\d+;|#x[\da-f]+;|\w+;)/gi, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

// A foreign picture inside a link becomes its description, or its address where
// it has none: a link in a link would be torn apart and lose the address the
// outer one points to.
function imagesAsText(tokens: Token[]): void {
  for (const t of tokens as { type: string; href?: string; text?: string; tokens?: Token[] }[]) {
    if (t.type === 'image') {
      if (carried(t.href!)) continue;
      t.type = 'text';
      t.text = t.text?.trim() || t.href || 'image';
      t.tokens = undefined;
    } else if (t.tokens) imagesAsText(t.tokens);
  }
}

// md turns a note into HTML. Raw HTML is not read at all, so it is shown as the
// text it is: once marked has seen a tag such as <code>, it hands on what
// follows unescaped. A note is never trusted with tags: a note is written by whoever can write the board, and the page runs
// on loopback with the right to change epics. A picture is loaded only when it
// is part of the note itself (data:); any other address would be asked by the
// mere opening of the note, so it is a link instead. No address is parsed here:
// there is no spelling of a foreign one to get past.
export const md = new Marked({
  gfm: true,
  breaks: true,
  tokenizer: { html: () => undefined, tag: () => undefined },
  renderer: {
    image: ({ href, text }) =>
      carried(href) ? false : `<a href="${escapeToken(href)}">${escapeToken(text?.trim() || href || 'image')}</a>`,
    link: ({ tokens }) => {
      imagesAsText(tokens);
      return false;
    },
  },
});
