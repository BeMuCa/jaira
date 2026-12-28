// Closes a modal dialog on a press beside it, as Esc does: use:closeBeside.
// Not closedby="any": Firefox then hands a tap on to the button under it.
// Closing on click, the last event of a tap, leaves nothing to hand on. A click
// on the dialog's own padding also has the dialog as its target, so the place
// decides; a drag that starts inside (selecting text) does not count.
export function closeBeside(dlg: HTMLDialogElement) {
  const beside = (e: MouseEvent) => {
    const b = dlg.getBoundingClientRect();
    return e.target === dlg && (e.clientX < b.left || e.clientX > b.right || e.clientY < b.top || e.clientY > b.bottom);
  };
  let from = false;
  dlg.addEventListener('pointerdown', (e) => (from = beside(e)));
  // A dialog that says aria-busy is writing and stays.
  dlg.addEventListener('click', (e) => from && beside(e) && dlg.getAttribute('aria-busy') !== 'true' && dlg.close());
}
