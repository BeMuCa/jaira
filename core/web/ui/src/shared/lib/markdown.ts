import DOMPurify from 'dompurify';
import { md } from './md';

// A link in a note opens beside the page instead of replacing it.
DOMPurify.addHook('afterSanitizeAttributes', (node) => {
  if (node.tagName === 'A' && node.hasAttribute('href')) {
    node.setAttribute('target', '_blank');
    node.setAttribute('rel', 'noopener noreferrer');
  }
});

// renderMarkdown turns a note into HTML that is safe to insert. What md
// does is the first wall; DOMPurify is the second and also strips
// javascript: links and event attributes that markdown itself can produce.
export function renderMarkdown(text: string): string {
  return DOMPurify.sanitize(md.parse(text, { async: false }) as string);
}
