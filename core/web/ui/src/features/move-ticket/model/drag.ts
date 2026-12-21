// A move drag has a type of its own: a drop of text, a file or a ticket of the
// epic page does not carry it.
export const MOVE_MIME = 'application/x-jaira-move';

export const carriesMove = (e: DragEvent) => e.dataTransfer?.types.includes(MOVE_MIME) ?? false;

// The drag image: the card's title, with the number of cards when several go.
export function startMoveDrag(e: DragEvent, ids: string[], title: string) {
  const t = e.dataTransfer;
  if (!t) return;
  t.setData(MOVE_MIME, ids.join(' '));
  t.effectAllowed = 'move';
  const img = document.createElement('div');
  img.className = 'drag-image';
  const text = img.appendChild(document.createElement('span'));
  text.textContent = title;
  if (ids.length > 1) img.appendChild(document.createElement('b')).textContent = String(ids.length);
  document.body.appendChild(img);
  t.setDragImage(img, 12, 12);
  // The browser has taken its picture by the next task.
  setTimeout(() => img.remove());
}
