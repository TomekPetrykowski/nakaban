<script>
  import CardTile from './CardTile.svelte'
  import Icon from './Icon.svelte'
  import { drag } from '../lib/ui.svelte.js'
  import { createCard } from '../lib/store.svelte.js'

  /**
   * @type {{
   *   status: { id: string, label: string },
   *   cards: any[],
   *   slug: string,
   *   matches: (card: any) => boolean,
   *   onMove: (cardId: string, status: string, beforeId: string | null) => void,
   *   readonly?: boolean,
   * }}
   */
  let { status, cards, slug, matches, onMove, readonly = false } = $props()

  const FINISHED_LIMIT = 6

  let list
  let over = $state(false)
  let before = $state(null)
  let showAll = $state(false)
  let adding = $state(false)
  let newTitle = $state('')

  const canAdd = $derived(!readonly && (status.id === 'backlog' || status.id === 'todo'))
  const collapsed = $derived(status.id === 'finished' && !showAll && cards.length > FINISHED_LIMIT)
  const visible = $derived(collapsed ? cards.slice(-FINISHED_LIMIT) : cards)
  const hint = {
    backlog: 'Ideas and proposals. The agent adds cards here.',
    todo: 'Approved work. The agent takes cards from here.',
    'in-progress': 'The agent is working on these.',
    accepting: 'Waiting for your review.',
    finished: 'Accepted work.',
  }

  function dragOver(e) {
    if (readonly || drag.kind !== 'card') return
    e.preventDefault()
    e.dataTransfer.dropEffect = 'move'
    over = true
    before = null
    for (const el of list.querySelectorAll('[data-card]')) {
      if (el.dataset.card === drag.id || el.hidden) continue
      const r = el.getBoundingClientRect()
      if (e.clientY < r.top + r.height / 2) {
        before = el.dataset.card
        break
      }
    }
  }

  function dragLeave(e) {
    if (!e.currentTarget.contains(e.relatedTarget)) over = false
  }

  function drop(e) {
    if (readonly) return
    e.preventDefault()
    const id = drag.id ?? e.dataTransfer.getData('text/plain')
    over = false
    if (id) onMove(id, status.id, before)
    before = null
  }

  function add(e) {
    e.preventDefault()
    const title = newTitle.trim()
    if (!title) return
    createCard(slug, status.id, title)
    newTitle = ''
  }

  function addKey(e) {
    if (e.key === 'Enter' && !e.shiftKey) add(e)
    if (e.key === 'Escape') {
      adding = false
      newTitle = ''
    }
  }
</script>

<section class="column" data-status={status.id} class:over aria-labelledby="col-{status.id}">
  <header>
    <h2 id="col-{status.id}">{status.label}</h2>
    <span class="count">{cards.length}</span>
    <span class="spacer"></span>
    {#if canAdd}
      <button class="btn ghost icon" onclick={() => (adding = true)} aria-label="Add a card to {status.label}" title="Add a card">
        <Icon name="plus" size={15} />
      </button>
    {/if}
  </header>

  <div class="list" bind:this={list} ondragover={dragOver} ondragleave={dragLeave} ondrop={drop} role="list">
    {#if collapsed}
      <button class="more" onclick={() => (showAll = true)}>Show {cards.length - FINISHED_LIMIT} earlier</button>
    {/if}

    {#each visible as card (card.id)}
      {#if over && before === card.id}<div class="drop-line" aria-hidden="true"></div>{/if}
      <div role="listitem">
        <CardTile {card} hidden={!matches(card)} {readonly} />
      </div>
    {/each}
    {#if over && before === null}<div class="drop-line" aria-hidden="true"></div>{/if}

    {#if cards.length === 0 && !adding}
      <p class="empty">{hint[status.id]}</p>
    {/if}

    {#if adding}
      <form class="quick-add" onsubmit={add}>
        <!-- svelte-ignore a11y_autofocus -->
        <textarea bind:value={newTitle} onkeydown={addKey} placeholder="Card title" rows="2" autofocus aria-label="New card title"></textarea>
        <div class="row">
          <button class="btn primary" disabled={!newTitle.trim()}>Add card</button>
          <button type="button" class="btn ghost" onclick={() => ((adding = false), (newTitle = ''))}>Cancel</button>
        </div>
      </form>
    {/if}
  </div>
</section>

<style>
  /* Columns are framed panels with the title set into the top edge. */
  .column {
    --status: var(--status-backlog);
    display: flex;
    flex-direction: column;
    min-block-size: 0;
    border: var(--border) solid var(--line);
    border-radius: var(--radius-overlay);
    scroll-snap-align: start;
    transition: background 120ms;

    &.over {
      background: color-mix(in oklab, var(--status) 8%, transparent);
    }
  }

  [data-status='todo'] {
    --status: var(--status-todo);
  }

  [data-status='in-progress'] {
    --status: var(--status-in-progress);
  }

  [data-status='accepting'] {
    --status: var(--status-accepting);
  }

  [data-status='finished'] {
    --status: var(--status-finished);
  }

  header {
    display: flex;
    align-items: center;
    block-size: 1.6rem;
    margin-block: -0.85rem 0.2rem;
    padding-inline: 0.55rem 0.4rem;

    .btn {
      block-size: 1.6rem;
      min-block-size: 0;
    }

    /* Cut the frame line behind the title, the count and the add button. */
    > :not(.spacer) {
      background: var(--paper);
    }
  }

  h2 {
    padding-inline: 0.4rem 0.35rem;
    font-size: var(--step--1);
    font-weight: var(--weight-strong);
    color: var(--status);
    text-transform: lowercase;
  }

  .count {
    padding-inline-end: 0.4rem;
    font-size: var(--step--2);
    color: var(--ink-3);

    &::before {
      content: '[';
    }

    &::after {
      content: ']';
    }
  }

  .list {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 0.45rem;
    padding: 0.35rem 0.6rem 0.75rem;
    overflow-y: auto;
    min-block-size: 6rem;
  }

  .drop-line {
    block-size: 2px;
    margin-block: -0.15rem;
    border-radius: 1px;
    background: var(--status);
  }

  .empty {
    color: var(--ink-3);
    font-size: var(--step--1);
    padding: var(--space-3) 0.35rem;
  }

  .more {
    font-size: var(--step--1);
    color: var(--ink-2);
    padding: 0.35rem;
    border-radius: var(--radius-control);
    text-decoration: underline;
    text-underline-offset: 0.2em;

    &:hover {
      color: var(--ink);
    }
  }

  .quick-add {
    display: grid;
    gap: var(--space-2);

    textarea {
      min-block-size: 3.5rem;
      resize: none;
      font-size: var(--step--1);
    }

    .row {
      display: flex;
      gap: var(--space-1);
    }
  }
</style>
