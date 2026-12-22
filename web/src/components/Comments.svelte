<script>
  import Thread from './Thread.svelte'
  import MarkdownEditor from './MarkdownEditor.svelte'
  import Icon from './Icon.svelte'
  import { addComment } from '../lib/store.svelte.js'

  /** @type {{ card: any }} */
  let { card } = $props()

  let writing = $state(false)
  let body = $state('')
  let sending = $state(false)

  const finished = $derived(card.status === 'finished')

  async function send() {
    if (!body.trim() || sending) return
    sending = true
    const ok = await addComment(card, body)
    sending = false
    if (!ok) return
    body = ''
    writing = false
  }
</script>

<section class="comments" aria-labelledby="comments-{card.id}">
  <div class="head">
    <h3 id="comments-{card.id}">Comments</h3>
    {#if !finished && !writing}
      <button type="button" class="btn ghost" onclick={() => (writing = true)}><Icon name="comment" size={14} />Add comment</button>
    {/if}
  </div>

  {#if !card.comments.length && !writing}
    <p class="empty">
      {finished ? 'No comments were added.' : 'Comments about this card, from you or the agent.'}
    </p>
  {/if}

  {#each card.comments as thread (thread.id)}
    <Thread {card} {thread} comment />
  {/each}

  {#if writing}
    <div class="compose">
      <MarkdownEditor
        bind:value={body}
        {card}
        rows={3}
        label="Comment"
        placeholder="Ask about scope, a choice, or anything unclear"
        autofocus
        onsubmit={send}
      />
      <div class="row">
        <button type="button" class="btn ghost" onclick={() => ((writing = false), (body = ''))}>Cancel</button>
        <button type="button" class="btn primary" disabled={!body.trim() || sending} onclick={send}>Ask</button>
      </div>
    </div>
  {/if}
</section>

<style>
  .comments {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--space-3);
  }

  .head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    min-block-size: 2rem;
  }

  h3 {
    font-size: var(--step--1);
    font-weight: var(--weight-strong);
    color: var(--ink-2);
  }

  .empty {
    font-size: var(--step--1);
    color: var(--ink-3);
  }

  .compose {
    display: grid;
    gap: var(--space-2);
  }

  .row {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
  }
</style>
