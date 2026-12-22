<script>
  import { untrack } from 'svelte'
  import { closeSprint, unfinishedInSprint, cardsInSprint, sprintsOf, byPosition } from '../lib/store.svelte.js'
  import { statusLabel } from '../lib/format.js'

  /** @type {{ board: any, sprint: any, onClose: () => void }} */
  let { board, sprint, onClose } = $props()

  let dialog
  const order = ['in-progress', 'accepting', 'todo']
  const unfinished = untrack(() =>
    unfinishedInSprint(board.slug, sprint.id).sort((a, b) => order.indexOf(a.status) - order.indexOf(b.status) || byPosition(a, b)),
  )
  const finishedCount = untrack(() => cardsInSprint(board.slug, sprint.id).length - unfinished.length)

  let decisions = $state(Object.fromEntries(unfinished.map((c) => [c.id, 'next'])))
  let startNext = $state(true)
  let nextName = $state(untrack(() => `Sprint ${sprintsOf(board).length + 1}`))
  let nextGoal = $state('')
  let nextEnds = $state('')

  const toNext = $derived(startNext ? unfinished.filter((c) => decisions[c.id] === 'next').length : 0)
  const toBacklog = $derived(unfinished.length - toNext)

  $effect(() => {
    dialog.showModal()
  })

  function setAll(value) {
    for (const c of unfinished) decisions[c.id] = value
  }

  function submit(e) {
    e.preventDefault()
    if (startNext && !nextName.trim()) return
    const next = startNext ? { name: nextName.trim(), goal: nextGoal.trim(), startsOn: new Date().toISOString().slice(0, 10), endsOn: nextEnds || null } : null
    closeSprint(board, sprint, startNext ? decisions : Object.fromEntries(unfinished.map((c) => [c.id, 'backlog'])), next)
    dialog.close()
  }
</script>

<dialog class="modal wide" bind:this={dialog} onclose={onClose}>
  <form onsubmit={submit}>
    <h2>Close {sprint.name}</h2>
    <p class="hint">
      {finishedCount}
      {finishedCount === 1 ? 'finished card stays' : 'finished cards stay'} in {sprint.name}, where you can still look them up.
      {#if unfinished.length}Choose where the unfinished {unfinished.length === 1 ? 'card goes' : 'cards go'}.{/if}
    </p>

    <label class="toggle">
      <input type="checkbox" bind:checked={startNext} />
      <span>Start the next sprint right away</span>
    </label>

    {#if startNext}
      <div class="next">
        <label class="field">
          <span>Next sprint name</span>
          <input bind:value={nextName} required />
        </label>
        <label class="field">
          <span>Ends <small class="muted">(optional)</small></span>
          <input type="date" bind:value={nextEnds} />
        </label>
        <label class="field goal">
          <span>Goal</span>
          <input bind:value={nextGoal} placeholder="What should be true when it ends?" />
        </label>
      </div>
    {/if}

    {#if unfinished.length}
      <div class="cards-head">
        <h3>Unfinished cards</h3>
        {#if startNext}
          <button type="button" class="link" onclick={() => setAll('next')}>All to next sprint</button>
          <button type="button" class="link" onclick={() => setAll('backlog')}>All to backlog</button>
        {/if}
      </div>
      <ul class="cards">
        {#each unfinished as card (card.id)}
          <li>
            <span class="card-key">{card.id}</span>
            <span class="title">{card.title}</span>
            <span class="status">{statusLabel(card.status)}</span>
            {#if startNext}
              <span class="choice" role="radiogroup" aria-label="Where {card.id} goes">
                <label>
                  <input type="radio" name="d-{card.id}" value="next" bind:group={decisions[card.id]} />
                  <span>Next sprint</span>
                </label>
                <label>
                  <input type="radio" name="d-{card.id}" value="backlog" bind:group={decisions[card.id]} />
                  <span>Backlog</span>
                </label>
              </span>
            {:else}
              <span class="status">To backlog</span>
            {/if}
          </li>
        {/each}
      </ul>
      <p class="summary">
        {#if toNext}{toNext} to {nextName || 'the next sprint'} with their status kept{/if}{#if toNext && toBacklog},
        {/if}{#if toBacklog}{toBacklog} back to the backlog{/if}.
      </p>
    {/if}

    <div class="modal-actions">
      <button type="button" class="btn" onclick={() => dialog.close()}>Cancel</button>
      <button class="btn primary" disabled={startNext && !nextName.trim()}>
        {startNext ? `Close and start ${nextName || 'next sprint'}` : 'Close sprint'}
      </button>
    </div>
  </form>
</dialog>

<style>
  .wide {
    inline-size: min(44rem, calc(100vw - 2rem));
  }

  .toggle {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    font-size: var(--step--1);
    font-weight: var(--weight-medium);
  }

  .next {
    display: grid;
    grid-template-columns: 1fr 11rem;
    gap: var(--space-3);
    padding: var(--space-3);
    background: var(--surface-2);
    border-radius: var(--radius-control);

    .goal {
      grid-column: 1 / -1;
    }
  }

  .cards-head {
    display: flex;
    align-items: baseline;
    gap: var(--space-3);

    h3 {
      font-size: var(--step--1);
      margin-inline-end: auto;
    }
  }

  .link {
    font-size: var(--step--2);
    color: var(--agent);
  }

  .cards {
    list-style: none;
    padding: 0;
    border: var(--border) solid var(--line);
    border-radius: var(--radius-control);

    li {
      display: grid;
      grid-template-columns: 3.5rem 1fr auto auto;
      align-items: center;
      gap: var(--space-3);
      padding: var(--space-2) var(--space-3);

      & + li {
        border-block-start: 1px solid var(--line);
      }

      @media (width < 40rem) {
        grid-template-columns: 3.5rem 1fr;

        .choice {
          grid-column: 1 / -1;
        }
      }
    }
  }

  .title {
    font-size: var(--step--1);
    min-inline-size: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .status {
    font-size: var(--step--2);
    color: var(--ink-3);
  }

  .choice {
    display: inline-flex;
    background: var(--surface-3);
    border-radius: var(--radius-control);
    padding: 2px;

    label {
      position: relative;
    }

    input {
      position: absolute;
      opacity: 0;
    }

    span {
      display: block;
      padding: 0.2rem 0.55rem;
      border-radius: 4px;
      font-size: var(--step--2);
      cursor: pointer;
    }

    input:checked + span {
      background: var(--surface);
      font-weight: var(--weight-medium);
      box-shadow: var(--shadow-card);
    }

    input:focus-visible + span {
      outline: 2px solid var(--focus);
    }
  }

  .summary {
    font-size: var(--step--1);
    color: var(--ink-2);
  }
</style>
