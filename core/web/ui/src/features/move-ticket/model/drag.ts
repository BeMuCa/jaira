// A move drag has a type of its own: a drop of text, a file or a ticket of the
// epic page does not carry it.
const MOVE_MIME = 'application/x-jaira-move';

export const carriesMove = (e: DragEvent) => e.dataTransfer?.types.includes(MOVE_MIME) ?? false;

// The drag image: a tilted copy of the card under the pointer, with the number
// of cards when several go.
export function startMoveDrag(e: DragEvent, ids: string[]) {
  const t = e.dataTransfer;
  if (!t) return;
  t.setData(MOVE_MIME, ids.join(' '));
  t.effectAllowed = 'move';
  const card = (e.currentTarget as HTMLElement).querySelector<HTMLElement>('.card');
  if (!card) return;
  const box = card.getBoundingClientRect();
  const img = document.createElement('div');
  img.className = 'drag-image';
  const copy = img.appendChild(card.cloneNode(true) as HTMLElement);
  copy.style.contentVisibility = 'visible';
  img.style.width = `${box.width}px`;
  img.style.setProperty('--lane', getComputedStyle(card).getPropertyValue('--lane'));
  if (ids.length > 1) img.appendChild(document.createElement('b')).textContent = String(ids.length);
  document.body.appendChild(img);
  // The image's padding, and the pointer where it took the card.
  t.setDragImage(img, e.clientX - box.left + 12, e.clientY - box.top + 12);
  // The browser has taken its picture by the next task.
  setTimeout(() => img.remove());
}
