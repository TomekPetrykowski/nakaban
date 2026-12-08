<script>
  import { untrack } from 'svelte'
  import TopBar from './TopBar.svelte'
  import Icon from './Icon.svelte'
  import Column from './Column.svelte'
  import SprintMenu from './SprintMenu.svelte'
  import CardPanel from './CardPanel.svelte'
  import AcceptDialog from './AcceptDialog.svelte'
  import RequestChangesDialog from './RequestChangesDialog.svelte'
  import BoardSettingsDialog from './BoardSettingsDialog.svelte'
  import SprintDialog from './SprintDialog.svelte'
  import CloseSprintDialog from './CloseSprintDialog.svelte'
  import { data, boardBySlug, cardsOf, cardById, moveCard, byPosition, activeSprint, sprintById, loadBoard, loadSprint } from '../lib/store.svelte.js'
  import { STATUSES } from '../lib/format.js'
  import { moveFocus } from '../lib/keys.js'

  /** @type {{ slug: string, cardId: string | null }} */
  let { slug, cardId } = $props()

  let columnsEl = $state()

  $effect(() => {
    const s = slug
    untrack(() => loadBoard(s))
  })

  const loadState = $derived(data.loaded[slug] ?? 'loading')
  const board = $derived(loadState === 'ready' ? boardBySlug(slug) : null)
  const active = $derived(activeSprint(board))

  /** A closed sprint picked from the sprint menu, or null for the current work. */
  let historyId = $state(null)
  const history = $derived(historyId ? sprintById(board, historyId) : null)

  $effect(() => {
    if (historyId) loadSprint(slug, historyId)
  })
  const viewing = $derived(history ?? active)
  const readonly = $derived(!!history)

  // The backlog is shared; every other column shows the sprint being viewed
  // (or the cards outside any sprint when there is no active sprint).
  const visible = $derived(cardsOf(slug).filter((c) => (c.status === 'backlog' ? !history : c.sprint === (viewing?.id ?? null))))
  const statuses = $derived(history ? STATUSES.filter((s) => s.id !== 'backlog') : STATUSES)
  const columns = $derived(statuses.map((s) => ({ status: s, cards: visible.filter((c) => c.status === s.id).sort(byPosition) })))

  let filter = $state('')
  let pending = $state(null)
  let dialog = $state(null)

  const q = $derived(filter.trim().toLowerCase())
  const matches = (card) => !q || card.id.toLowerCase().includes(q) || card.title.toLowerCase().includes(q)

  /** Every user move goes through here; two moves out of accepting open a dialog instead. */
  function requestMove(card, to, beforeId = null) {
    if (card.status === 'accepting' && to === 'finished') return (pending = { card, kind: 'accept' })
    if (card.status === 'accepting' && to === 'in-progress') return (pending = { card, kind: 'changes' })
    moveCard(card, to, beforeId)
  }

  function onMove(id, to, beforeId) {
    const card = cardById(id)
    if (card) requestMove(card, to, beforeId)
  }
</script>

<svelte:window onkeydown={(e) => columnsEl && moveFocus(e, columnsEl)} />

{#if loadState === 'loading'}
  <TopBar />
  <main class="missing" aria-busy="true"></main>
{:else if !board}
  <TopBar />
  <main class="missing">
    <h1>No board at this address</h1>
    <p>There is no board called <strong>{slug}</strong>, or it has been archived.</p>
    <a class="btn primary" href="#/">See all boards</a>
  </main>
{:else}
  <div class="page">
    <TopBar>
      {#snippet crumbs()}
        <h1 class="board-name">{board.name}</h1>
        <SprintMenu
          {board}
          {viewing}
          onView={(id) => (historyId = id)}
          onStart={() => (dialog = { kind: 'sprint' })}
          onEdit={(sprint) => (dialog = { kind: 'sprint', sprint })}
          onClose={(sprint) => (dialog = { kind: 'close-sprint', sprint })}
        />
      {/snippet}
      {#snippet actions()}
        <label class="filter">
          <Icon name="search" size={14} />
          <span class="visually-hidden">Filter cards</span>
          <input type="search" bind:value={filter} placeholder="Filter cards" />
        </label>
        <button class="btn ghost icon" onclick={() => (dialog = { kind: 'board' })} aria-label="Board settings" title="Board settings">
          <Icon name="cog" size={18} />
        </button>
      {/snippet}
    </TopBar>

    <div class="workspace" class:split={!!cardId}>
      <div class="columns" style:--count={columns.length} bind:this={columnsEl}>
        {#each columns as col (col.status.id)}
          <Column status={col.status} cards={col.cards} {slug} {matches} {onMove} {readonly} />
        {/each}
      </div>

      {#if cardId}
        {#key cardId}
          <CardPanel id={cardId} {slug} onRequestMove={(card, to) => requestMove(card, to)} />
        {/key}
      {/if}
    </div>
  </div>

  {#if pending?.kind === 'accept'}
    <AcceptDialog card={pending.card} onClose={() => (pending = null)} />
  {:else if pending?.kind === 'changes'}
    <RequestChangesDialog card={pending.card} onClose={() => (pending = null)} />
  {/if}

  {#if dialog?.kind === 'board'}
    <BoardSettingsDialog {board} onClose={() => (dialog = null)} />
  {:else if dialog?.kind === 'sprint'}
    <SprintDialog {board} sprint={dialog.sprint} onClose={() => (dialog = null)} />
  {:else if dialog?.kind === 'close-sprint'}
    <CloseSprintDialog {board} sprint={dialog.sprint} onClose={() => (dialog = null)} />
  {/if}
{/if}

<style>
  .page {
    display: flex;
    flex-direction: column;
    block-size: 100dvh;
  }

  .board-name {
    font-size: var(--step-1);
    font-weight: var(--weight-strong);
    letter-spacing: -0.01em;
  }

  .filter {
    position: relative;
    display: flex;
    align-items: center;
    color: var(--ink-3);

    :global(svg) {
      position: absolute;
      inset-inline-start: 0.55rem;
      pointer-events: none;
    }

    input {
      inline-size: 13rem;
      padding-block: 0.3rem;
      padding-inline-start: 1.9rem;
      font-size: var(--step--1);
      background: var(--surface-2);
      border-color: var(--line);
    }

    @media (width < 40rem) {
      order: 10;
      flex-basis: 100%;

      input {
        inline-size: 100%;
      }
    }
  }

  /* Board on the left, the open card on the right. The board keeps working while a card is open. */
  .workspace {
    flex: 1;
    min-block-size: 0;
    display: grid;
    grid-template-columns: minmax(0, 1fr);

    &.split {
      grid-template-columns: minmax(0, 1fr) clamp(26rem, 42%, 44rem);

      @media (width < 60rem) {
        grid-template-columns: minmax(0, 1fr);
      }
    }
  }

  .columns {
    min-block-size: 0;
    display: grid;
    grid-template-columns: repeat(var(--count), minmax(15rem, 1fr));
    gap: var(--space-4);
    padding: 1.3rem var(--space-5) var(--space-4);
    overflow-x: auto;
    scroll-snap-type: x proximity;
    scroll-padding-inline: var(--space-5);

    @media (width < 40rem) {
      grid-template-columns: repeat(var(--count), 85vw);
      padding-inline: var(--space-3);
      scroll-padding-inline: var(--space-3);
      scroll-snap-type: x mandatory;
    }
  }

  .split .columns {
    grid-template-columns: repeat(var(--count), minmax(14rem, 1fr));
    padding-inline: var(--space-4);
  }

  .missing {
    display: grid;
    justify-items: start;
    gap: var(--space-4);
    max-inline-size: 40rem;
    margin: var(--space-7) auto;
    padding-inline: var(--space-5);

    h1 {
      font-size: var(--step-3);
    }

    a {
      text-decoration: none;
    }
  }
</style>
