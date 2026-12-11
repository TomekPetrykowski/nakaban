<script>
  import { focusCard } from '../lib/keys.js'
  import Icon from './Icon.svelte'
  import Markdown from './Markdown.svelte'
  import MarkdownEditor from './MarkdownEditor.svelte'
  import Checklist from './Checklist.svelte'
  import ReviewTimeline from './ReviewTimeline.svelte'
  import ReviewBox from './ReviewBox.svelte'
  import Questions from './Questions.svelte'
  import { cardById, updateCard, deleteCard, dismissAttention, fileUrl, openThreads, openQuestions } from '../lib/store.svelte.js'
  import { STATUSES, relTime, dateTime } from '../lib/format.js'
  import { go, boardHref } from '../lib/router.svelte.js'
  import { openLightbox } from '../lib/ui.svelte.js'

  /** @type {{ id: string, slug: string, onRequestMove: (card: any, to: string) => void }} */
  let { id, slug, onRequestMove } = $props()

  const card = $derived(cardById(id))

  let title = $state('')
  let editingDescription = $state(false)
  let draft = $state('')
  let confirmDelete = $state(false)

  $effect(() => {
    title = card?.title ?? ''
  })

  // Esc closes the panel, unless a dialog is open or you are typing.
  function keydown(e) {
    if (e.key !== 'Escape' || e.defaultPrevented) return
    if (document.querySelector('dialog[open]')) return
    const t = /** @type {HTMLElement} */ (e.target)
    if (t.closest('input, textarea, select, [contenteditable]')) return t.blur()
    close()
  }

  const open = $derived(card ? openThreads(card).length : 0)
  const questions = $derived(card ? openQuestions(card).length : 0)

  function close() {
    go(boardHref(slug).slice(1))
    focusCard(id)
  }

  function saveTitle() {
    if (title.trim() && title.trim() !== card.title) updateCard(card, { title: title.trim() })
    else title = card.title
  }

  function startEdit() {
    draft = card.description
    editingDescription = true
  }

  function saveDescription() {
    updateCard(card, { description: draft })
    editingDescription = false
  }

  function changeStatus(e) {
    const to = e.currentTarget.value
    onRequestMove(card, to)
    e.currentTarget.value = card.status
  }

  function remove() {
    deleteCard(card)
    close()
  }
</script>

<svelte:window onkeydown={keydown} />

<aside class="panel" aria-labelledby="card-title">
  {#if !card}
    <div class="missing">
      <p>Card <strong>{id}</strong> does not exist on this board. It may have been deleted.</p>
      <button class="btn" onclick={close}>Back to the board</button>
    </div>
  {:else}
    <header>
      <div class="top">
        <span class="card-key">{card.id}</span>
        <span class="by" class:agent={card.createdBy === 'agent'}>
          <Icon name={card.createdBy} size={14} />
          {card.createdBy === 'agent' ? 'Created by the agent' : 'Created by you'}
          {relTime(card.createdAt)}
        </span>
        <span class="spacer"></span>
        <button class="btn ghost icon" onclick={close} aria-label="Close card" title="Close (Esc)"><Icon name="x" size={18} /></button>
      </div>

      <textarea
        id="card-title"
        class="title"
        rows="1"
        bind:value={title}
        onblur={saveTitle}
        onkeydown={(e) => {
          if (e.key === 'Enter') {
            e.preventDefault()
            e.currentTarget.blur()
          }
        }}
        aria-label="Title"></textarea>

      <div class="status-row">
        <label class="status" data-status={card.status}>
          <span class="visually-hidden">Status</span>
          <select value={card.status} onchange={changeStatus}>
            {#each STATUSES as s (s.id)}
              <option value={s.id}>{s.label}</option>
            {/each}
          </select>
        </label>
        {#if card.reviewState === 'changes_requested'}<span class="chip changes">Changes requested</span>{/if}
        {#if open}<span class="chip"><Icon name="comment" size={12} />{open} open {open === 1 ? 'comment' : 'comments'}</span>{/if}
        {#if questions}<span class="chip"><Icon name="comment" size={12} />{questions} open {questions === 1 ? 'question' : 'questions'}</span>{/if}
        {#if card.reviewRound > 0}<span class="chip">Review round {card.reviewRound}</span>{/if}
        <span class="spacer"></span>
        <span class="dates">
          {#if card.finishedAt}Finished {dateTime(card.finishedAt)}{:else if card.submittedAt}Submitted {dateTime(
              card.submittedAt,
            )}{:else if card.startedAt}Started {dateTime(card.startedAt)}{:else}Updated {relTime(card.updatedAt)}{/if}
        </span>
      </div>
    </header>

    <div class="content">
      {#if card.attention}
        <section class="attention" aria-live="polite">
          <Icon name="terminal" size={20} />
          <div>
            <p class="what">The agent is waiting for your answer in the terminal <span>{relTime(card.attention.since)}</span></p>
            <blockquote>{card.attention.message}</blockquote>
          </div>
          <button class="btn" onclick={() => dismissAttention(card)}>Dismiss</button>
        </section>
      {/if}

      <section>
        <div class="section-head">
          <h3>Description</h3>
          {#if !editingDescription}
            <button class="btn ghost" onclick={startEdit}><Icon name="edit" size={14} />Edit</button>
          {/if}
        </div>
        {#if editingDescription}
          <MarkdownEditor
            bind:value={draft}
            {card}
            rows={8}
            label="Description"
            placeholder="What needs to be done, and how you will know it is done."
            autofocus
            onsubmit={saveDescription}
            action="save"
          />
          <div class="row-end">
            <button class="btn ghost" onclick={() => (editingDescription = false)}>Cancel</button>
            <button class="btn primary" onclick={saveDescription}>Save</button>
          </div>
        {:else}
          <Markdown source={card.description} empty="No description yet. Add what needs to be done, mocks included." />
        {/if}
      </section>

      <section>
        <h3>Checklist</h3>
        <Checklist {card} />
      </section>

      {#if card.status !== 'finished' || card.questions.length}
        <Questions {card} />
      {/if}

      {#if card.files.length}
        <section>
          <h3>Images <span class="muted">{card.files.length}</span></h3>
          <ul class="gallery">
            {#each card.files as file (file.id)}
              <li>
                <button onclick={() => openLightbox(fileUrl(file.id), file.name)} title={file.name}>
                  <img src={fileUrl(file.id)} alt={file.name} loading="lazy" />
                </button>
              </li>
            {/each}
          </ul>
        </section>
      {/if}

      <section>
        <h3>Review</h3>
        {#if card.timeline.length}
          <ReviewTimeline {card} />
        {:else}
          <p class="muted small">The review starts when the agent submits this card for acceptance.</p>
        {/if}
        {#if card.status === 'accepting'}
          <ReviewBox {card} />
        {/if}
      </section>

      <footer>
        {#if !confirmDelete}
          <button class="btn ghost danger" onclick={() => (confirmDelete = true)}><Icon name="trash" size={14} />Delete card</button>
        {:else}
          <span>Delete {card.id} with its checklist, images and review?</span>
          <button class="btn" onclick={() => (confirmDelete = false)}>Keep card</button>
          <button class="btn changes" onclick={remove}>Delete card</button>
        {/if}
      </footer>
    </div>
  {/if}
</aside>

<style>
  .panel {
    display: flex;
    flex-direction: column;
    min-block-size: 0;
    min-inline-size: 0;
    /* Boxes inside the open card sit on their own surface. */
    --surface: var(--panel-surface);
    background: var(--panel);
    border-inline-start: var(--border) solid var(--divider);
    overflow: hidden;

    /* Below the split breakpoint the panel covers the board. */
    @media (width < 60rem) {
      position: fixed;
      inset: 0;
      z-index: 5;
      border: 0;
    }
  }

  header {
    display: grid;
    gap: var(--space-2);
    padding: var(--space-3) var(--space-5) var(--space-4);
    background: var(--panel);
    border-block-end: var(--border) dashed var(--line);

    @media (width < 40rem) {
      padding-inline: var(--space-4);
    }
  }

  .top {
    display: flex;
    align-items: center;
    gap: var(--space-3);
  }

  .by {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    font-size: 0.78rem;
    color: var(--ink-3);

    &.agent {
      color: var(--agent);
    }
  }

  .title {
    font-size: var(--step-2);
    font-weight: var(--weight-strong);
    letter-spacing: -0.012em;
    line-height: 1.2;
    border: 0;
    padding: 0.1rem 0.25rem;
    margin-inline: -0.25rem;
    background: transparent;
    resize: none;
    min-block-size: 0;
    field-sizing: content;
    border-radius: var(--radius-control);

    &:hover {
      background: var(--surface-2);
    }

    &:focus-visible {
      outline: 2px solid var(--focus);
      background: var(--surface);
    }
  }

  .status-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
  }

  header .card-key {
    color: var(--agent);

    &::before {
      content: '#';
      opacity: 0.55;
    }
  }

  .status select {
    inline-size: auto;
    padding: 0.25rem 1.8rem 0.25rem 0.6rem;
    font-size: var(--step--1);
    font-weight: var(--weight-medium);
    border-radius: var(--radius-pill);
    cursor: pointer;
  }

  .status[data-status='accepting'] select {
    background: var(--you-soft);
    color: var(--you-strong);
    border-color: transparent;
  }

  .status[data-status='in-progress'] select {
    background: var(--agent-soft);
    color: var(--agent);
    border-color: transparent;
  }

  .status[data-status='finished'] select {
    background: var(--done-soft);
    color: var(--done);
    border-color: transparent;
  }

  .dates {
    font-size: 0.78rem;
    color: var(--ink-3);
  }

  .content {
    flex: 1;
    overflow-y: auto;
    display: grid;
    /* minmax(0, …): wide code scrolls inside its block instead of widening the panel. */
    grid-template-columns: minmax(0, 1fr);
    align-content: start;
    gap: var(--space-5);
    padding: var(--space-5) var(--space-5) var(--space-7);

    @media (width < 40rem) {
      padding-inline: var(--space-4);
    }
  }

  section {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--space-3);
    min-inline-size: 0;
  }

  h3 {
    font-size: var(--step--1);
    font-weight: var(--weight-strong);
    color: var(--ink-2);

    .muted {
      font-weight: var(--weight-regular);
    }
  }

  .section-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .row-end {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-1);
  }

  .attention {
    display: grid;
    grid-template-columns: auto 1fr auto;
    gap: var(--space-3);
    align-items: start;
    padding: var(--space-4);
    background: var(--you);
    color: var(--you-ink);
    border-radius: var(--radius-control);

    .what {
      font-weight: var(--weight-strong);

      span {
        font-weight: var(--weight-regular);
        opacity: 0.75;
        margin-inline-start: 0.25rem;
      }
    }

    blockquote {
      margin-block-start: 0.35rem;
      font-size: var(--step-0);
      line-height: 1.45;
    }

    .btn {
      background: color-mix(in oklch, white 70%, var(--you));
      border-color: transparent;
      color: var(--you-ink);
    }

    @media (width < 40rem) {
      grid-template-columns: auto 1fr;

      .btn {
        grid-column: 2;
        justify-self: start;
      }
    }
  }

  .gallery {
    list-style: none;
    padding: 0;
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(9rem, 1fr));
    gap: var(--space-2);

    button {
      display: block;
      inline-size: 100%;
      cursor: zoom-in;
      border-radius: var(--radius-control);
      overflow: hidden;
      border: var(--border) solid var(--line);
      background: var(--surface);
    }

    img {
      inline-size: 100%;
      aspect-ratio: 4 / 3;
      object-fit: cover;
      object-position: top left;
    }
  }

  .small {
    font-size: var(--step--1);
  }

  footer {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    padding-block-start: var(--space-4);
    border-block-start: 1px solid var(--line);
    font-size: var(--step--1);
  }

  .missing {
    display: grid;
    gap: var(--space-4);
    justify-items: start;
    padding: var(--space-6);
  }
</style>
