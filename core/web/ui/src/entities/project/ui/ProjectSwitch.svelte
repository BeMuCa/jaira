<script lang="ts">
  import { projectHref } from '../model/address';
  import { elsewhereText } from '../model/elsewhere';
  import type { Project } from '../model/types';

  let { projects, current }: { projects: Project[]; current: string } = $props();

  const here = $derived(projects.find((p) => p.key === current));
  const elsewhere = $derived(elsewhereText(projects, current));
</script>

<!-- Links, not buttons: another project is another page, which can be shared. -->
<details>
  <summary>
    <b>{here?.name ?? 'Choose a project'}</b>
    {#if elsewhere}<span class="muted">{elsewhere}</span>{/if}
  </summary>
  <ul>
    {#each projects as p (p.key)}
      <li>
        <a href={projectHref(location.pathname, p.key)} aria-current={p.key === current ? 'page' : undefined}>
          <span>{p.name}</span>
          {#if !p.error}<span class="count" class:some={p.waiting}>{p.waiting === null ? 'not counted' : `${p.waiting} waiting`}</span>{/if}
        </a>
        {#if p.error}<p class="error">Cannot be opened: {p.error}</p>{/if}
        {#if p.problem}<p class="error">{p.waiting === null ? 'Not counted' : 'More may wait here'}: {p.problem}</p>{/if}
      </li>
    {/each}
  </ul>
</details>

<style>
  details { max-width: 640px; margin: 0 auto 0.75rem; background: var(--panel); border: 1px solid var(--line); border-radius: 10px; font-size: 1rem; overflow-wrap: anywhere; }
  summary, a { min-height: 44px; box-sizing: border-box; padding: 0.55rem 0.8rem; cursor: pointer; }
  summary .muted { display: inline-block; margin-left: 0.5rem; }
  ul { margin: 0; padding: 0; list-style: none; }
  li { border-top: 1px solid var(--line); }
  a { display: flex; justify-content: space-between; align-items: center; gap: 0.75rem; color: inherit; text-decoration: none; }
  a[aria-current] { font-weight: 600; background: var(--track); }
  .muted, .count { color: var(--muted); }
  .count { flex: none; }
  .count.some { color: var(--waiting); }
  .error { margin: 0; padding: 0 0.8rem 0.6rem; color: var(--error); white-space: pre-line; }
  summary:focus-visible, a:focus-visible { outline: 3px solid var(--accent); outline-offset: -3px; border-radius: 10px; }
</style>
