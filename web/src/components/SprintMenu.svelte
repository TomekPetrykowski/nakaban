<!--
  Sprint switcher next to the board name. The button shows the sprint being viewed; the menu holds
  its details (goal, dates, progress), the actions, and the list of past sprints.
-->
<script>
  import Icon from './Icon.svelte'
  import Menu from './Menu.svelte'
  import { sprintsOf, activeSprint, cardsInSprint } from '../lib/store.svelte.js'
  import { daysLeft, shortDate, relTime } from '../lib/format.js'

  /**
   * @type {{
   *   board: any,
   *   viewing: any,
   *   onView: (sprintId: string | null) => void,
   *   onStart: () => void,
   *   onEdit: (sprint: any) => void,
   *   onClose: (sprint: any) => void,
   * }}
   */
  let { board, viewing, onView, onStart, onEdit, onClose } = $props()

  let open = $state(false)
  let button = $state()

  const sprints = $derived([...sprintsOf(board)].reverse())
  const active = $derived(activeSprint(board))
  const isHistory = $derived(viewing?.status === 'closed')
  const cards = $derived(viewing ? cardsInSprint(board.slug, viewing.id) : [])
  const finished = $derived(cards.filter((c) => c.status === 'finished').length)
  const left = $derived(viewing?.endsOn && !isHistory ? daysLeft(viewing.endsOn) : null)
  const leftText = $derived(
    left === null
      ? ''
      : left > 1
        ? `${left} days left`
        : left === 1
          ? '1 day left'
          : left === 0
            ? 'Ends today'
            : `${-left} ${left === -1 ? 'day' : 'days'} over`,
  )

  function act(fn) {
    open = false
    fn()
  }
</script>

<button bind:this={button} class="trigger" class:history={isHistory} onclick={() => (open = !open)} aria-expanded={open} aria-label="Sprint">
  <Icon name="flag" size={14} />
  {#if viewing}
    <span class="name">{viewing.name}</span>
    {#if isHistory}
      <span class="tag">closed</span>
    {:else if leftText}
      <span class="left" class:late={left < 0}>{leftText}</span>
    {/if}
  {:else}
    <span class="none">{sprints.length ? 'No active sprint' : 'No sprint'}</span>
  {/if}
  <Icon name="chevronDown" size={12} />
</button>

<Menu bind:open anchor={button} label="Sprint" width="24rem" align="start">
  {#if viewing}
    <section class="current">
      <div class="title-row">
        <h2>{viewing.name}</h2>
        <span class="status" class:closed={isHistory}>{isHistory ? `Closed ${relTime(viewing.closedAt)}` : 'Active'}</span>
      </div>
      {#if viewing.goal}
        <p class="goal">{viewing.goal}</p>
      {:else if !isHistory}
        <p class="goal muted">No goal yet. A goal tells the agent what this sprint is for.</p>
      {/if}

      <dl class="facts">
        {#if viewing.startsOn || viewing.endsOn}
          <div>
            <dt><Icon name="calendar" size={13} /> Dates</dt>
            <dd>
              {viewing.startsOn ? shortDate(viewing.startsOn) : '…'} to {viewing.endsOn ? shortDate(viewing.endsOn) : 'open end'}
              {#if leftText}<span class:late={left < 0}>({leftText.toLowerCase()})</span>{/if}
            </dd>
          </div>
        {/if}
        <div>
          <dt><Icon name="check" size={13} /> Progress</dt>
          <dd class="progress">
            <span class="track"><span class="fill" style:inline-size="{cards.length ? (finished / cards.length) * 100 : 0}%"></span></span>
            {finished} of {cards.length} finished
          </dd>
        </div>
      </dl>

      {#if isHistory}
        <p class="note">You are looking at the history. Cards cannot be moved here.</p>
        <div class="actions">
          <button class="btn primary" onclick={() => act(() => onView(null))}>{active ? `Back to ${active.name}` : 'Back to the board'}</button>
        </div>
      {:else}
        <div class="actions">
          <button class="btn" onclick={() => act(() => onEdit(viewing))}><Icon name="edit" size={13} />Edit</button>
          <button class="btn" onclick={() => act(() => onClose(viewing))}>Close sprint</button>
        </div>
      {/if}
    </section>
  {:else}
    <section class="current">
      <p class="goal">
        {#if sprints.length}
          No sprint is active. Cards that leave the backlog are not part of any sprint.
        {:else}
          Group the work you plan next into a sprint to keep the board short. The backlog stays shared.
        {/if}
      </p>
      <div class="actions">
        <button class="btn primary" onclick={() => act(onStart)}><Icon name="plus" size={13} />Start a sprint</button>
      </div>
    </section>
  {/if}

  {#if sprints.length}
    <section class="list">
      <h3>All sprints</h3>
      <ul>
        {#each sprints as s (s.id)}
          <li>
            <button onclick={() => act(() => onView(s.status === 'active' ? null : s.id))} aria-current={viewing?.id === s.id ? 'true' : undefined}>
              <span class="s-name">{s.name}</span>
              <span class="s-meta">
                {#if s.status === 'active'}Active{#if s.endsOn}, until {shortDate(s.endsOn)}{/if}{:else}Closed {shortDate(s.closedAt)}{/if}
              </span>
            </button>
          </li>
        {/each}
      </ul>
      <!-- With an active sprint, the next one starts from "Close sprint". -->
      {#if !active && viewing}
        <button class="btn start" onclick={() => act(onStart)}><Icon name="plus" size={13} />Start a sprint</button>
      {/if}
    </section>
  {/if}
</Menu>

<style>
  .trigger {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    padding: 0.3rem 0.55rem;
    border-radius: var(--radius-control);
    border: var(--border) solid var(--line);
    background: var(--surface-2);
    font-size: var(--step--1);
    color: var(--ink-2);
    white-space: nowrap;
    max-inline-size: 22rem;

    &:hover,
    &[aria-expanded='true'] {
      border-color: var(--line-strong);
      color: var(--ink);
    }

    &.history {
      background: var(--surface-3);
      border-style: dashed;
    }
  }

  .name {
    color: var(--ink);
    font-weight: var(--weight-medium);
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .left,
  .tag {
    font-size: var(--step--2);
    color: var(--ink-3);
  }

  .late {
    color: var(--changes);
  }

  .tag {
    padding: 0 0.35rem;
    border-radius: var(--radius-pill);
    background: var(--surface);
  }

  .none {
    color: var(--ink-3);
  }

  section {
    display: grid;
    gap: var(--space-3);
    padding: var(--space-4);
  }

  .title-row {
    display: flex;
    align-items: baseline;
    gap: var(--space-2);

    h2 {
      font-size: var(--step-1);
      margin-inline-end: auto;
    }
  }

  .status {
    font-size: var(--step--2);
    color: var(--done);

    &.closed {
      color: var(--ink-3);
    }
  }

  .goal {
    font-size: var(--step--1);
    color: var(--ink-2);
    line-height: 1.5;
  }

  .facts {
    display: grid;
    gap: var(--space-2);
    font-size: var(--step--1);

    div {
      display: grid;
      grid-template-columns: 6rem 1fr;
      align-items: center;
    }

    dt {
      display: inline-flex;
      align-items: center;
      gap: 0.35rem;
      color: var(--ink-3);
    }

    dd {
      margin: 0;
    }
  }

  .progress {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .track {
    inline-size: 5rem;
    block-size: 4px;
    border-radius: 2px;
    background: var(--surface-3);
    overflow: hidden;
  }

  .fill {
    display: block;
    block-size: 100%;
    background: var(--done);
  }

  .note {
    font-size: var(--step--2);
    color: var(--ink-3);
  }

  .actions {
    display: flex;
    gap: var(--space-2);
  }

  .list {
    border-block-start: 1px solid var(--line);
    padding: var(--space-3) var(--space-2) var(--space-2);
    gap: var(--space-1);

    h3 {
      font-size: var(--step--2);
      color: var(--ink-3);
      font-weight: var(--weight-medium);
      padding-inline: var(--space-2);
    }

    ul {
      list-style: none;
      padding: 0;
    }

    li button {
      display: grid;
      inline-size: 100%;
      text-align: start;
      padding: var(--space-2);
      border-radius: var(--radius-control);

      &:hover {
        background: var(--surface-2);
      }

      &[aria-current='true'] {
        background: var(--agent-soft);
      }
    }

    .start {
      justify-self: start;
      margin: var(--space-1) var(--space-2) var(--space-1);
    }
  }

  .s-name {
    font-size: var(--step--1);
    font-weight: var(--weight-medium);
  }

  .s-meta {
    font-size: var(--step--2);
    color: var(--ink-3);
  }
</style>
