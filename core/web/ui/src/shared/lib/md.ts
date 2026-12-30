import { Marked, type Token } from 'marked';

const escapeHTML = (s: string) =>
  s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

// An image inside a link stays text: a link in a link would be torn apart and
// lose the address the outer one points to.
function imagesAsText(tokens: Token[]): void {
  for (const t of tokens as { type: string; tokens?: Token[] }[]) {
    if (t.type === 'image') {
      t.type = 'text';
      t.tokens = undefined;
    } else if (t.tokens) imagesAsText(t.tokens);
  }
}

// md turns a note into HTML. Raw HTML is shown as the text it is, never
// rendered: a note is written by whoever can write the board, and the page runs
// on loopback with the right to change epics. A picture is loaded only when it
// is part of the note itself (data:); any other address would be asked by the
// mere opening of the note, so it is a link instead. No address is parsed here:
// there is no spelling of a foreign one to get past.
export const md = new Marked({
  gfm: true,
  breaks: true,
  renderer: {
    html: ({ text }) => escapeHTML(text),
    image: ({ href, text }) =>
      /^data:image\//i.test(href) ? false : `<a href="${escapeHTML(href)}">${escapeHTML(text || href)}</a>`,
    link: ({ tokens }) => {
      imagesAsText(tokens);
      return false;
    },
  },
});
