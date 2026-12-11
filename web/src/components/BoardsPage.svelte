<script>
  import TopBar from './TopBar.svelte'
  import Icon from './Icon.svelte'
  import NewBoardDialog from './NewBoardDialog.svelte'
  import { data, activeBoards, boardStats } from '../lib/store.svelte.js'
  import { STATUSES, relTime } from '../lib/format.js'
  import { boardHref } from '../lib/router.svelte.js'

  let creating = $state(false)

  const boards = $derived(
    activeBoards()
      .map((b) => {
        const stats = boardStats(b.slug)
        return { ...b, stats, last: stats.lastAt }
      })
      .sort((a, b) => b.stats.attention - a.stats.attention || b.stats.review - a.stats.review || (a.last < b.last ? 1 : -1)),
  )
</script>

<TopBar>
  {#snippet actions()}
    <button class="btn primary" onclick={() => (creating = true)}>
      <Icon name="plus" size={14} />
      New board
    </button>
  {/snippet}
</TopBar>

<main>
  <h1>Boards</h1>

  {#if !data.ready}
    <p class="loading" aria-busy="true"></p>
  {:else if boards.length === 0}
    <div class="empty">
      <p>
        <strong>No boards yet.</strong> Create one for each repository an agent works in, then connect the agent with the MCP command shown after creating it.
      </p>
      <button class="btn primary" onclick={() => (creating = true)}>Create the first board</button>
    </div>
  {:else}
    <ul class="boards">
      {#each boards as b (b.slug)}
        <li>
          <a class="board" href={boardHref(b.slug)}>
            <span class="key">{b.key}</span>
            <span class="info">
              <span class="name">{b.name}</span>
              {#if b.stats.sprint}
                <span class="sprint"><Icon name="flag" size={12} />{b.stats.sprint.name}</span>
              {/if}
              {#if b.stats.sprint?.goal || b.description}
                {@const text = b.stats.sprint?.goal || b.description}
                <span class="desc" title={text}>{text}</span>
              {/if}
            </span>

            <span class="needs">
              {#if b.stats.attention}
                <span class="chip you"><Icon name="terminal" size={12} />{b.stats.attention} waiting for you</span>
              {/if}
              {#if b.stats.review}
                <span class="chip you-outline">{b.stats.review} to review</span>
              {/if}
            </span>

            <span class="flow" aria-label="Cards per column">
              {#if b.stats.total === 0}
                <span class="no-cards">No cards yet</span>
              {:else}
                <span class="bar">
                  {#each STATUSES as s (s.id)}
                    {#if b.stats.counts[s.id]}
                      <span class="seg" data-status={s.id} style:flex-grow={b.stats.counts[s.id]} title="{s.label}: {b.stats.counts[s.id]}"></span>
                    {/if}
                  {/each}
                </span>
                <span class="legend">
                  {#each STATUSES as s (s.id)}
                    <span data-status={s.id}><b>{b.stats.counts[s.id]}</b> {s.label.toLowerCase()}</span>
                  {/each}
                </span>
              {/if}
            </span>

            <span class="when">Updated {relTime(b.last)}</span>
          </a>
        </li>
      {/each}
    </ul>
  {/if}
</main>

{#if creating}
  <NewBoardDialog onClose={() => (creating = false)} />
{/if}

<style>
  main {
    max-inline-size: 70rem;
    margin-inline: auto;
    padding: var(--space-6) var(--space-5) var(--space-7);

    @media (width < 40rem) {
      padding: var(--space-5) var(--space-3);
    }
  }

  h1 {
    font-size: var(--step-3);
    font-weight: var(--weight-strong);
    letter-spacing: -0.02em;
    margin-block-end: var(--space-5);
  }

  .boards {
    list-style: none;
    padding: 0;
    display: grid;
    gap: var(--space-2);
  }

  .board {
    container-type: inline-size;
    display: grid;
    position: relative;
    grid-template-columns: 3.25rem minmax(14rem, 1.3fr) minmax(14rem, 1.5fr);
    grid-template-areas: 'key info flow' 'key needs flow';
    align-items: center;
    column-gap: var(--space-4);
    row-gap: var(--space-1);
    padding: var(--space-4);
    background: var(--surface);
    border: var(--border) solid var(--line);
    border-radius: var(--radius-card);
    box-shadow: var(--shadow-card);
    text-decoration: none;
    transition: border-color 120ms;

    &:hover {
      border-color: var(--line-strong);
    }

    &:has(.chip.you) {
      box-shadow:
        var(--shadow-card),
        inset 3px 0 0 var(--you);
    }

    @media (width < 52rem) {
      grid-template-columns: 3.25rem 1fr;
      grid-template-areas: 'key info' 'key needs' 'flow flow';
      row-gap: var(--space-2);
    }
  }

  .key {
    grid-area: key;
    align-self: start;
    display: grid;
    place-items: center;
    block-size: 3.25rem;
    border-radius: var(--radius-control);
    background: var(--surface-3);
    font-weight: var(--weight-strong);
    font-size: var(--step-0);
    color: var(--ink-2);
  }

  .info {
    grid-area: info;
    display: grid;
    gap: 0.15rem;
    min-inline-size: 0;
    padding-inline-end: var(--space-2);
  }

  .sprint {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    font-size: var(--step--1);
    font-weight: var(--weight-medium);
    color: var(--ink-2);

    :global(svg) {
      flex-shrink: 0;
    }
  }

  .name {
    font-weight: var(--weight-strong);
    font-size: var(--step-1);

    /* Keep clear of the update time in the corner. */
    @media (width < 52rem) {
      padding-inline-end: 7rem;
    }
  }

  /* Wraps instead of being cut off; very long texts stop after three lines (full text on hover). */
  .desc {
    color: var(--ink-2);
    font-size: var(--step--1);
    line-height: 1.45;
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 3;
    line-clamp: 3;
    overflow: hidden;
    overflow-wrap: anywhere;
  }

  .needs {
    grid-area: needs;
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);

    &:empty {
      display: none;
    }
  }

  .you-outline {
    background: var(--you-soft);
    color: light-dark(var(--you-ink), var(--you));
    box-shadow: inset 0 0 0 var(--border) var(--you);
  }

  .flow {
    grid-area: flow;
    display: grid;
    gap: 0.4rem;
    padding-block-start: var(--space-3);
  }

  .bar {
    display: flex;
    gap: 2px;
    block-size: 0.5rem;
  }

  .seg {
    border-radius: 2px;
    background: var(--status-backlog);
    min-inline-size: 0.5rem;
  }

  [data-status='todo'].seg {
    background: var(--status-todo);
  }

  [data-status='in-progress'].seg {
    background: var(--status-in-progress);
  }

  [data-status='accepting'].seg {
    background: var(--status-accepting);
  }

  [data-status='finished'].seg {
    background: var(--status-finished);
  }

  .legend {
    display: flex;
    flex-wrap: wrap;
    gap: 0.2rem var(--space-3);
    font-size: 0.75rem;
    color: var(--ink-3);

    b {
      color: var(--ink-2);
      font-weight: var(--weight-medium);
    }
  }

  .no-cards {
    font-size: var(--step--1);
    color: var(--ink-3);
  }

  /* Tucked into the corner so it takes no room from the content. */
  .when {
    position: absolute;
    inset: var(--space-2) var(--space-3) auto auto;
    font-size: var(--step--2);
    color: var(--ink-3);
    white-space: nowrap;
  }

  .empty {
    display: grid;
    justify-items: start;
    gap: var(--space-4);
    padding: var(--space-6);
    border: var(--border) dashed var(--line-strong);
    border-radius: var(--radius-overlay);
    max-inline-size: 40rem;
  }
</style>
