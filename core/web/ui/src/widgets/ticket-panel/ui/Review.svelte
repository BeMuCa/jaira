<script lang="ts">
  import { commitsLabel, type FullTicket } from '@/entities/ticket';
  import { gapsOf } from '@/shared/lib/gaps';
  import Val from './Val.svelte';

  let { ticket }: { ticket: FullTicket } = $props();

  const p = $derived(ticket.panel);
  const owed = (field: string) => p.owed[field] ?? '';
  // A declared field is shown when it has a value, or when a lane still owes it.
  const declared = (field: string, value: string) => !!value.trim() || !!owed(field);
  const outcome = $derived(
    [
      ['what', 'outcome-what', ticket.outcome.what],
      ['why', 'outcome-why', ticket.outcome.why],
      ['resolves', 'outcome-resolves', ticket.outcome.resolves],
    ].filter(([, f, v]) => declared(f, v)),
  );
  const rows = $derived(
    [
      ['summary', 'review-summary', ticket.review.summary],
      ['verdict', 'review-verdict', ticket.review.verdict],
      ['check', 'review-check', ticket.review.check],
    ].filter(([, f, v]) => declared(f, v)),
  );
  const gaps = $derived(gapsOf(ticket.review.gaps));
  const reviewed = $derived(rows.length > 0 || gaps.length > 0 || !!owed('review-gaps'));
  const commits = $derived(p.commits.shas.length > 0);
</script>

{#if outcome.length > 0}
  <section>
    <h3>Outcome</h3>
    <dl class="meta">
      {#each outcome as [label, field, value]}
        <dt>{label}</dt>
        <dd><Val {p} {field} {value} from /></dd>
      {/each}
    </dl>
  </section>
{/if}

{#if reviewed}
  <section>
    <h3>Review</h3>
    <dl class="meta">
      {#each rows.slice(0, 1) as [label, field, value]}
        <dt>{label}</dt>
        <dd><Val {p} {field} {value} /></dd>
      {/each}
      {#if gaps.length > 0 || owed('review-gaps')}
        <dt>gaps</dt>
        <dd>
          {#each gaps as g}
            <p class="gap {g.cls}">
              {#if g.cls}<span class="tag">{g.cls}</span>{/if}<span class="text">{g.text}</span>
            </p>
          {:else}
            <span class="muted">owed by {owed('review-gaps')}</span>
          {/each}
        </dd>
      {/if}
      {#each rows.slice(1) as [label, field, value]}
        <dt>{label}</dt>
        <dd><Val {p} {field} {value} /></dd>
      {/each}
    </dl>
  </section>
{/if}

{#if p.lane_fields.length > 0}
  <section>
    <h3>Lane fields</h3>
    <dl class="meta">
      {#each p.lane_fields as f}
        <dt>{f.field}</dt>
        <dd><Val {p} field={f.field} value={f.value} from /></dd>
      {/each}
    </dl>
  </section>
{/if}

{#if ticket.executed_by}
  <section><h3>Last model</h3><p>{ticket.executed_by}</p></section>
{/if}

{#if commits}
  <section>
    <h3>Commits {#if commitsLabel(p.commits.source)}<small>{commitsLabel(p.commits.source)}</small>{/if}</h3>
    {#if p.commits.stat}
      <pre class="stat">{p.commits.stat}</pre>
    {:else}
      <p class="shas">{p.commits.shas.join(' ')}</p>
    {/if}
  </section>
{/if}

{#if !outcome.length && !reviewed && !p.lane_fields.length && !ticket.executed_by && !commits}
  <p class="muted">Nothing to review yet. The implementing agent writes what was done, then a second model judges the diff.</p>
{/if}

<style>
  h3 { margin: 0 0 0.35rem; }
  h3 small { font-weight: normal; color: var(--text2); margin-left: 0.35rem; }
  p { margin: 0; overflow-wrap: anywhere; }
  .muted { color: var(--text2); }
  .meta { display: grid; grid-template-columns: max-content minmax(0, 1fr); gap: 0.35rem 1rem; margin: 0; }
  .meta dt { color: var(--text2); }
  .meta dd { margin: 0; min-width: 0; overflow-wrap: anywhere; display: flex; flex-wrap: wrap; align-items: baseline; gap: 0.1rem 0.5rem; }
  .gap { margin: 0 0 0.3rem; flex-basis: 100%; }
  .gap .tag { display: inline-block; margin-right: 0.5rem; padding: 0 0.35rem; font-size: 0.75rem; border: 1px solid currentColor; border-radius: 4px; }
  .gap.blocker .tag { color: var(--err-t); }
  .gap.edge .tag { color: var(--t-orange); }
  .gap.limit .tag { color: var(--text2); }
  .gap.elsewhere .tag { color: var(--info-t); }
  .text { white-space: pre-wrap; }
  .stat, .shas { font: 12px/18px var(--mono); margin: 0; overflow-x: auto; white-space: pre; }
  .stat { padding: 12px; border-radius: var(--r-el); background: var(--body); }
  .shas { white-space: normal; overflow-wrap: anywhere; }
</style>
