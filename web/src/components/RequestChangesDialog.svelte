<script>
  import Icon from './Icon.svelte'
  import MarkdownEditor from './MarkdownEditor.svelte'
  import { submitReview } from '../lib/store.svelte.js'

  /** @type {{ card: any, onClose: () => void }} */
  let { card, onClose } = $props()

  let dialog
  let comments = $state([''])
  const valid = $derived(comments.some((c) => c.trim()))

  $effect(() => {
    dialog.showModal()
  })

  async function submit(e) {
    e.preventDefault()
    if (!valid) return
    if (await submitReview(card, 'request_changes', '', comments)) dialog.close()
  }
</script>

<dialog class="modal wide" bind:this={dialog} onclose={onClose}>
  <form onsubmit={submit}>
    <h2>Request changes on {card.id}</h2>
    <p class="hint">The card goes back to in progress. Each comment becomes a thread the agent answers; you resolve it when you are happy.</p>

    {#each comments as _, i (i)}
      <div class="comment">
        <MarkdownEditor bind:value={comments[i]} {card} placeholder="What should change?" rows={3} label="Comment {i + 1}" />
        {#if comments.length > 1}
          <button type="button" class="btn ghost icon" aria-label="Remove comment {i + 1}" onclick={() => comments.splice(i, 1)}>
            <Icon name="x" size={14} />
          </button>
        {/if}
      </div>
    {/each}

    <button type="button" class="btn ghost add" onclick={() => comments.push('')}>
      <Icon name="plus" size={14} />
      Add another comment
    </button>

    <div class="modal-actions">
      <button type="button" class="btn" onclick={() => dialog.close()}>Cancel</button>
      <button class="btn changes" disabled={!valid}>Request changes</button>
    </div>
  </form>
</dialog>

<style>
  .wide {
    inline-size: min(40rem, calc(100vw - 2rem));
  }

  .comment {
    display: grid;
    grid-template-columns: 1fr auto;
    gap: var(--space-1);
    align-items: start;
  }

  .add {
    justify-self: start;
  }
</style>
