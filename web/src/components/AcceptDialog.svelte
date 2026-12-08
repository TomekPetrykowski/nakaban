<script>
  import { openThreads, openQuestions, submitReview } from '../lib/store.svelte.js'
  import { cardHref } from '../lib/router.svelte.js'
  import { firstLinePlain } from '../lib/format.js'

  /** @type {{ card: any, onClose: () => void }} */
  let { card, onClose } = $props()

  let dialog
  let note = $state('')
  // Accept waits for review comments and questions alike.
  const open = $derived([...openThreads(card), ...openQuestions(card)])

  $effect(() => {
    dialog.showModal()
  })

  async function accept(e) {
    e.preventDefault()
    if (await submitReview(card, 'accept', note)) dialog.close()
  }
</script>

<dialog class="modal" bind:this={dialog} onclose={onClose}>
  {#if open.length}
    <div class="modal-body">
      <h2>Resolve the comments first</h2>
      <p>
        <strong>{card.id}</strong> still has {open.length} open {open.length === 1 ? 'thread' : 'threads'}. Resolve them in the card, or ask the agent to address
        them. It can take the card back to in progress on its own.
      </p>
      <ul class="threads">
        {#each open as t (t.id)}
          <li>{firstLinePlain(t.body)}</li>
        {/each}
      </ul>
      <div class="modal-actions">
        <button class="btn" onclick={() => dialog.close()}>Close</button>
        <a class="btn primary" href={cardHref(card.board, card.id)} onclick={() => dialog.close()}>Open {card.id}</a>
      </div>
    </div>
  {:else}
    <form onsubmit={accept}>
      <h2>Accept {card.id}?</h2>
      <p>The card moves to finished. The agent cannot change it after that.</p>
      <p class="title">{card.title}</p>
      <label class="field">
        <span>Note for the agent <small class="muted">(optional)</small></span>
        <textarea bind:value={note} rows="3" placeholder="Anything worth remembering for the next task"></textarea>
      </label>
      <div class="modal-actions">
        <button type="button" class="btn" onclick={() => dialog.close()}>Cancel</button>
        <button class="btn accept">Accept</button>
      </div>
    </form>
  {/if}
</dialog>

<style>
  .title {
    font-weight: var(--weight-medium);
    padding: var(--space-3);
    background: var(--surface-2);
    border-radius: var(--radius-control);
  }

  .threads {
    display: grid;
    gap: var(--space-2);
    padding-inline-start: 1.2rem;
    color: var(--ink-2);

    li::marker {
      color: var(--changes);
    }
  }

  a.btn {
    text-decoration: none;
  }
</style>
