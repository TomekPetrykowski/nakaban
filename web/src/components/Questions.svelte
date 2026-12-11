<script>
  import Thread from './Thread.svelte'
  import MarkdownEditor from './MarkdownEditor.svelte'
  import Icon from './Icon.svelte'
  import { askQuestion } from '../lib/store.svelte.js'

  /** @type {{ card: any }} */
  let { card } = $props()

  let writing = $state(false)
  let body = $state('')
  let sending = $state(false)

  const finished = $derived(card.status === 'finished')

  async function send() {
    if (!body.trim() || sending) return
    sending = true
    const ok = await askQuestion(card, body)
    sending = false
    if (!ok) return
    body = ''
    writing = false
  }
</script>

<section class="questions" aria-labelledby="questions-{card.id}">
  <div class="head">
    <h3 id="questions-{card.id}">Questions</h3>
    {#if !finished && !writing}
      <button type="button" class="btn ghost" onclick={() => (writing = true)}><Icon name="comment" size={14} />Ask the agent</button>
    {/if}
  </div>

  {#if !card.questions.length && !writing}
    <p class="empty">
      {finished ? 'No questions were asked.' : 'Questions about this card, from you or the agent. The agent answers yours when it next reads the card.'}
    </p>
  {/if}

  {#each card.questions as thread (thread.id)}
    <Thread {card} {thread} question />
  {/each}

  {#if writing}
    <div class="compose">
      <MarkdownEditor
        bind:value={body}
        {card}
        rows={3}
        label="Question"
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
  .questions {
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
