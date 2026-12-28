<script lang="ts">
  import type { Snippet } from 'svelte';
  import { closeBeside } from '@/shared/lib/beside';

  // A menu under its button. A modal dialog, so Esc, the focus coming back, a
  // press beside it that presses nothing and no board key firing over it are
  // the browser's and closeBeside's, as for every other popup.
  let { label, anchor, width = 300, align = 'right', onclose, onkeydown, children }: {
    label: string;
    anchor: HTMLElement;
    width?: number;
    // Which edge of the menu lines up with the button's.
    align?: 'left' | 'right';
    onclose: () => void;
    onkeydown?: (e: KeyboardEvent & { currentTarget: HTMLDialogElement }) => void;
    children: Snippet;
  } = $props();

  let dlg: HTMLDialogElement;

  // Edges aligned with the button, kept inside the window.
  function place() {
    const b = anchor.getBoundingClientRect();
    const vw = document.documentElement.clientWidth;
    const narrow = vw < 760;
    const w = narrow ? vw - 24 : Math.min(width, vw - 16);
    const top = b.bottom + 6;
    Object.assign(dlg.style, {
      left: `${narrow ? 12 : Math.max(8, Math.min(align === 'left' ? b.left : b.right - w, vw - w - 8))}px`,
      top: `${top}px`,
      width: `${w}px`,
      maxHeight: `${Math.max(80, Math.min(460, innerHeight * 0.7, innerHeight - top - 8))}px`,
      transformOrigin: `top ${align}`,
    });
  }

  function open(el: HTMLDialogElement) {
    dlg = el;
    place();
    el.showModal();
  }

  // Unmounted with its button or data gone, it still counts as closed: the
  // owner's flag would otherwise open it by itself when they come back.
  $effect(() => () => onclose());
</script>

<svelte:window onresize={place} />

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<dialog class="pop" use:closeBeside use:open {onclose} {onkeydown} aria-label={label}>
  {@render children()}
</dialog>

<style>
  .pop {
    position: fixed; margin: 0; right: auto; bottom: auto; max-width: none; padding: 8px; overflow: auto; visibility: visible;
    color: var(--text); background: var(--pop); border: 0; border-radius: var(--r-box); box-shadow: var(--sh-high);
    animation: pop var(--med) var(--curve);
  }
  .pop::backdrop { background: transparent; }
  .pop :global(h3) { margin: 0; padding: 8px 8px 4px; font-size: 12px; font-weight: 600; color: var(--text2); }
  .pop :global(.item) {
    display: flex; align-items: center; gap: 10px; width: 100%; min-height: 32px; padding: 6px 8px;
    border: 0; border-radius: var(--r-in); background: none; text-align: left; cursor: pointer;
  }
  .pop :global(div.item) { cursor: default; }
  .pop :global(.item:is(button, label):hover), .pop :global(label.item:focus-within) { background: var(--hover); }
  @keyframes pop { from { opacity: 0; transform: scale(0.96) translateY(-4px); } }
  @media (max-width: 759px) { .pop :global(.item) { min-height: 44px; } }
  @media (forced-colors: active) { .pop { outline: 1px solid transparent; } }
</style>
