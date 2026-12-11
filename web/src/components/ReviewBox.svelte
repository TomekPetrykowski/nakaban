<script>
  import Icon from './Icon.svelte'
  import MarkdownEditor from './MarkdownEditor.svelte'
  import { openThreads, openQuestions, submitReview } from '../lib/store.svelte.js'

  /** @type {{ card: any }} */
  let { card } = $props()

  let verdict = $state('comment')
  let body = $state('')
  let comments = $state([])

  // Accept waits for review comments and questions alike.
  const open = $derived(openThreads(card).length + openQuestions(card).length)
  const openText = $derived(`${open} open ${open === 1 ? 'thread' : 'threads'}`)
  const newComments = $derived(comments.filter((c) => c.trim()).length)

  const problem = $derived.by(() => {
    if (verdict === 'accept' && open) return `Resolve the ${openText} before accepting.`
    if (verdict === 'accept' && newComments) return 'Accepting closes the card, so new comments would never be answered. Remove them or choose another option.'
    if (verdict === 'request_changes' && !newComments) return 'Add at least one comment that says what to change.'
    if (verdict === 'comment' && !newComments && !body.trim()) return 'Write a summary or add a comment.'
    return null
  })

  const labels = { comment: 'Comment', request_changes: 'Request changes', accept: 'Accept' }
  const buttonClass = { comment: 'primary', request_changes: 'changes', accept: 'accept' }

  let sending = $state(false)

  async function submit(e) {
    e.preventDefault()
    if (problem || sending) return
    sending = true
    const ok = await submitReview(card, verdict, body, comments)
    sending = false
    if (!ok) return
    body = ''
    comments = []
    verdict = 'comment'
  }
</script>

<form class="review" onsubmit={submit}>
  <h3>Your review</h3>

  <MarkdownEditor bind:value={body} {card} rows={2} label="Review summary" placeholder="Overall impression (optional)" />

  {#each comments as _, i (i)}
    <div class="comment">
      <MarkdownEditor
        bind:value={comments[i]}
        {card}
        rows={2}
        label="Comment {i + 1}"
        placeholder="One thing to change. It becomes its own thread."
        autofocus
      />
      <button type="button" class="btn ghost icon" aria-label="Remove comment {i + 1}" onclick={() => comments.splice(i, 1)}>
        <Icon name="x" size={14} />
      </button>
    </div>
  {/each}
  <button type="button" class="btn ghost add" onclick={() => comments.push('')}>
    <Icon name="comment" size={14} />
    Add a comment
  </button>

  <fieldset>
    <legend class="visually-hidden">Verdict</legend>
    <label>
      <input type="radio" bind:group={verdict} value="comment" />
      <span><b>Comment</b><small>Leave feedback without changing the status. Tell the agent in the CLI when to pick it up.</small></span>
    </label>
    <label>
      <input type="radio" bind:group={verdict} value="request_changes" />
      <span><b>Request changes</b><small>Send the card back to in progress right away.</small></span>
    </label>
    <label class:blocked={open > 0}>
      <input type="radio" bind:group={verdict} value="accept" />
      <span><b>Accept</b><small>{open ? `Blocked by ${openText}.` : 'Move the card to finished.'}</small></span>
    </label>
  </fieldset>

  {#if problem}<p class="problem" role="alert">{problem}</p>{/if}

  <div class="actions">
    <button class="btn {buttonClass[verdict]}" disabled={!!problem || sending}>{labels[verdict]}</button>
  </div>
</form>

<style>
  .review {
    display: grid;
    gap: var(--space-3);
    padding: var(--space-4);
    background: var(--surface);
    border: var(--border) solid var(--line);
    border-radius: var(--radius-control);
  }

  h3 {
    font-size: var(--step-0);
    font-weight: var(--weight-strong);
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

  fieldset {
    border: 0;
    padding: 0;
    display: grid;
    gap: var(--space-2);
  }

  fieldset label {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: var(--space-2);
    align-items: start;
    padding: var(--space-2) var(--space-3);
    border-radius: var(--radius-control);
    cursor: pointer;

    &:has(input:checked) {
      background: var(--surface-2);
      box-shadow: inset 0 0 0 var(--border) var(--line-strong);
    }

    input {
      margin-block-start: 0.2rem;
    }

    span {
      display: grid;
    }

    b {
      font-size: var(--step--1);
    }

    small {
      color: var(--ink-2);
      font-size: 0.78rem;
    }

    &.blocked small {
      color: var(--changes);
    }
  }

  .problem {
    font-size: var(--step--1);
    color: var(--changes);
  }

  .actions {
    display: flex;
    justify-content: flex-end;
  }
</style>
