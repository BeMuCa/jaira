import DOMPurify from 'dompurify';
import { Marked } from 'marked';

const escapeHTML = (s: string) =>
  s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

// Raw HTML in a note is shown as the text it is, never rendered: a note is
// written by whoever can write the board, and the page runs on loopback with
// the right to change epics.
const md = new Marked({
  gfm: true,
  breaks: true,
  renderer: { html: ({ text }) => escapeHTML(text) },
});

// The page fetches nothing from outside: a picture from an address becomes a
// link the reader may follow. Done on the parsed page, so address and alt text
// are exactly what marked's own renderer made of them. A data: picture is in
// the note itself and stays.
function unfetch(body: HTMLElement) {
  for (const img of body.querySelectorAll('img')) {
    const src = img.getAttribute('src') ?? '';
    if (/^data:image\//i.test(src)) continue;
    // A link cannot hold a link, and the link must pass what any link passes.
    let link = img.closest('a');
    if (src && !link && DOMPurify.isValidAttribute('a', 'href', src)) {
      link = body.ownerDocument.createElement('a');
      link.href = src;
      link.textContent = img.alt || src;
      img.replaceWith(link);
    } else img.replaceWith(img.alt || (link ? src : ''));
    // The picture's title stays on hover, unless the link brought its own.
    if (link && img.title) link.title ||= img.title;
  }
}

// renderMarkdown turns a note into HTML that is safe to insert. Escaping the
// raw HTML above is the first wall; DOMPurify is the second and also strips
// javascript: links and event attributes that markdown itself can produce.
export function renderMarkdown(text: string): string {
  // RETURN_DOM: a body in an inert document, where no picture is loaded.
  const body = DOMPurify.sanitize(md.parse(text, { async: false }) as string, { RETURN_DOM: true }) as HTMLElement;
  unfetch(body);
  // A link in a note opens beside the page instead of replacing it.
  for (const a of body.querySelectorAll('a[href]')) {
    a.setAttribute('target', '_blank');
    a.setAttribute('rel', 'noopener noreferrer');
  }
  return body.innerHTML;
}
