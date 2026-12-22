// A textarea as tall as its text. Takes the text so a change from outside
// (a live update) resizes it too.
export function autogrow(node: HTMLTextAreaElement, _text: string) {
  const fit = () => {
    node.style.height = 'auto';
    node.style.height = `${Math.min(node.scrollHeight + 2, innerHeight * 0.6)}px`;
  };
  const ro = new ResizeObserver(() => node.offsetWidth !== width && ((width = node.offsetWidth), fit()));
  let width = 0;
  ro.observe(node);
  fit();
  return {
    update: () => queueMicrotask(fit),
    destroy: () => ro.disconnect(),
  };
}
