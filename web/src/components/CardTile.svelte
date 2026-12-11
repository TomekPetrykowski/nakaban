<script>
  import Icon from './Icon.svelte'
  import { openThreads, questionsForYou, fileUrl } from '../lib/store.svelte.js'
  import { drag } from '../lib/ui.svelte.js'
  import { cardHref, route } from '../lib/router.svelte.js'
  import { relTime } from '../lib/format.js'

  /** @type {{ card: any, hidden?: boolean, readonly?: boolean }} */
  let { card, hidden = false, readonly = false } = $props()

  const done = $derived(card.checklist.filter((i) => i.done).length)
  const total = $derived(card.checklist.length)
  const open = $derived(openThreads(card).length)
  /** Questions the agent asked that wait for an answer. */
  const asks = $derived(questionsForYou(card).length)
  const finished = $derived(card.status === 'finished')
  const thumb = $derived(!finished && card.files.length ? fileUrl(card.files[0].id) : null)
  const selected = $derived(route.card === card.id)
  /** Ready for review: in accepting with nothing left for the agent to answer. */
  const toReview = $derived(card.status === 'accepting' && !open)

  function dragStart(e) {
    drag.id = card.id
    drag.kind = 'card'
    e.dataTransfer.effectAllowed = 'move'
    e.dataTransfer.setData('text/plain', card.id)
  }

  function dragEnd() {
    drag.id = null
    drag.kind = null
  }
</script>

<a
  class="tile"
  class:finished
  class:selected
  class:attention={!!card.attention}
  class:to-review={toReview || asks > 0}
  class:dragging={drag.id === card.id}
  {hidden}
  href={cardHref(card.board, card.id)}
  draggable={readonly ? 'false' : 'true'}
  ondragstart={dragStart}
  ondragend={dragEnd}
  data-card={card.id}
  style:--status="var(--status-{card.status})"
  aria-current={selected ? 'true' : undefined}
>
  {#if card.attention}
    <span class="waiting">
      <Icon name="terminal" size={13} />
      <span>Waiting for you in the CLI</span>
      <span class="since">{relTime(card.attention.since)}</span>
    </span>
  {/if}

  {#if thumb}
    <img class="thumb" src={thumb} alt="" loading="lazy" />
  {/if}

  <span class="head">
    <span class="card-key">{card.id}</span>
    {#if card.createdBy === 'agent'}
      <span class="by agent" title="Created by the agent"><Icon name="agent" size={13} label="Created by the agent" /></span>
    {/if}
    <span class="spacer"></span>
    {#if card.files.length > 1 && !finished}
      <span class="meta" title="{card.files.length} images"><Icon name="image" size={13} />{card.files.length}</span>
    {/if}
  </span>

  <span class="title">{card.title}</span>

  {#if !finished && (toReview || card.reviewState === 'changes_requested' || open || asks)}
    <span class="flags">
      {#if asks}
        <span class="chip question"><Icon name="comment" size={12} />{asks === 1 ? 'Question for you' : `${asks} questions for you`}</span>
      {/if}
      {#if toReview}
        <span class="chip review">Ready for review</span>
      {/if}
      {#if card.reviewState === 'changes_requested'}
        <span class="chip changes">Changes requested</span>
      {/if}
      {#if open}
        <span class="chip" class:changes={card.status === 'accepting'}><Icon name="comment" size={12} />{open} open {open === 1 ? 'comment' : 'comments'}</span>
      {/if}
    </span>
  {/if}

  {#if total && !finished}
    <span class="progress" title="{done} of {total} checklist items done">
      <span class="track"><span class="fill" style:inline-size="{(done / total) * 100}%"></span></span>
      <span class="count">{done}/{total}</span>
    </span>
  {/if}

  {#if finished}
    <span class="foot">Finished {relTime(card.finishedAt)}</span>
  {/if}
</a>

<style>
  .tile {
    display: grid;
    gap: 0.35rem;
    padding: 0.6rem 0.7rem 0.65rem;
    background: var(--surface);
    border: var(--border) solid var(--line);
    border-radius: var(--radius-card);
    box-shadow: var(--shadow-card);
    text-decoration: none;
    cursor: grab;
    overflow: hidden;
    transition:
      border-color 120ms,
      background 120ms;

    &:hover {
      border-color: var(--line-strong);
    }

    &:active {
      cursor: grabbing;
    }

    &.dragging {
      opacity: 0.4;
    }

    &[hidden] {
      display: none;
    }

    &[draggable='false'] {
      cursor: pointer;
    }
  }

  /* The open card is filled and outlined in ink; the keyboard focus ring stays separate. */
  .selected {
    background: var(--surface-3);
    border-color: var(--ink-3);

    &:hover {
      border-color: var(--ink-2);
    }

    & .track {
      background: var(--progress-selected);
    }
  }

  .tile:focus-visible {
    outline-offset: 3px;
  }

  .tile .card-key {
    color: var(--status);
    font-weight: var(--weight-strong);

    &::before {
      content: '#';
      opacity: 0.55;
    }
  }

  .to-review {
    border-color: var(--you);
  }

  .attention {
    border-color: var(--you);
    padding-block-start: 0;

    &:hover {
      border-color: var(--you-strong);
    }
  }

  .waiting {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    margin-inline: -0.7rem;
    margin-block-end: 0.15rem;
    padding: 0.3rem 0.7rem;
    background: var(--you);
    color: var(--you-ink);
    font-size: var(--step--2);
    font-weight: var(--weight-medium);

    .since {
      margin-inline-start: auto;
      font-weight: var(--weight-regular);
      opacity: 0.75;
    }
  }

  .thumb {
    inline-size: 100%;
    aspect-ratio: 16 / 7;
    object-fit: cover;
    object-position: top left;
    border-radius: 3px;
    border: var(--border) solid var(--line);
    background: var(--surface-2);
  }

  .head {
    display: flex;
    align-items: center;
    gap: 0.35rem;
  }

  .by.agent {
    color: var(--agent);
  }

  .meta {
    display: inline-flex;
    align-items: center;
    gap: 0.2rem;
    font-size: var(--step--2);
    color: var(--ink-3);
  }

  .title {
    font-size: var(--step--1);
    font-weight: var(--weight-medium);
    line-height: 1.4;
    text-wrap: pretty;
  }

  .flags {
    display: flex;
    flex-wrap: wrap;
    gap: 0.25rem;
  }

  .chip.review,
  .chip.question {
    background: var(--you-soft);
    color: light-dark(var(--you-ink), var(--you));
    box-shadow: inset 0 0 0 var(--border) var(--you);
  }

  .progress {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .track {
    flex: 1;
    block-size: 3px;
    border-radius: 2px;
    background: var(--surface-3);
    overflow: hidden;
  }

  .fill {
    display: block;
    block-size: 100%;
    background: var(--status);
    border-radius: 2px;
  }

  .count {
    font-size: var(--step--2);
    color: var(--ink-3);
  }

  .finished {
    background: color-mix(in oklch, var(--surface) 55%, transparent);
    box-shadow: none;
    padding-block: 0.45rem;
    gap: 0.1rem;

    .title {
      font-weight: var(--weight-regular);
      color: var(--ink-2);
    }
  }

  .finished.selected {
    background: var(--surface);
  }

  .foot {
    font-size: var(--step--2);
    color: var(--ink-3);
  }
</style>
