<script>
  import Icon from './Icon.svelte'
  import Markdown from './Markdown.svelte'
  import MarkdownEditor from './MarkdownEditor.svelte'
  import { resolveThread, replyToThread } from '../lib/store.svelte.js'
  import { relTime, dateTime, firstLinePlain } from '../lib/format.js'

  /** @type {{ card: any, thread: any, question?: boolean }} */
  let { card, thread, question = false } = $props()

  let replying = $state(false)
  let reply = $state('')
  let expanded = $state(false)

  const resolved = $derived(!!thread.resolvedAt)
  /** Who spoke last decides who the thread waits for. */
  const lastAuthor = $derived(thread.replies.at(-1)?.author ?? thread.author)
  const waitsForYou = $derived(!resolved && lastAuthor === 'agent')

  function send() {
    if (!reply.trim()) return
    replyToThread(card, thread, reply)
    reply = ''
    replying = false
  }
</script>

{#snippet message(author, at, body)}
  <div class="msg">
    <span class="who" class:agent={author === 'agent'}>
      <Icon name={author} size={14} />
      <b>{author === 'agent' ? 'Agent' : 'You'}</b>
      <time datetime={at} title={dateTime(at)}>{relTime(at)}</time>
    </span>
    <Markdown source={body} />
  </div>
{/snippet}

<article class="thread" class:resolved class:question class:waits-for-you={waitsForYou} class:collapsed={resolved && !expanded}>
  {#if resolved && !expanded}
    <button class="resolved-line" onclick={() => (expanded = true)}>
      <Icon name="check" size={14} />
      <span class="first">{firstLinePlain(thread.body)}</span>
      <span class="muted">Resolved {relTime(thread.resolvedAt)}</span>
    </button>
  {:else}
    {@render message(thread.author, thread.at, thread.body)}
    {#each thread.replies as r (r.id)}
      {@render message(r.author, r.at, r.body)}
    {/each}

    {#if replying}
      <div class="reply">
        <MarkdownEditor
          bind:value={reply}
          {card}
          rows={2}
          label="Reply"
          placeholder="Reply to this comment"
          autofocus
          onsubmit={send}
        />
        <div class="row">
          <button class="btn ghost" onclick={() => ((replying = false), (reply = ''))}>Cancel</button>
          <button class="btn primary" disabled={!reply.trim()} onclick={send}>Reply</button>
        </div>
      </div>
    {/if}

    <footer>
      {#if resolved}
        <span class="state done"><Icon name="check" size={13} />Resolved {relTime(thread.resolvedAt)}</span>
        <button class="btn ghost" onclick={() => (expanded = false)}>Collapse</button>
      {:else}
        <span class="state" class:you={waitsForYou}>
          {#if !waitsForYou}Waiting for the agent{:else if thread.replies.length}The agent replied{:else}Waiting for your answer{/if}
        </span>
        <span class="spacer"></span>
        {#if !replying}
          <button class="btn ghost" onclick={() => (replying = true)}>Reply</button>
        {/if}
        <button class="btn" onclick={() => resolveThread(card, thread)}><Icon name="check" size={14} />Resolve</button>
      {/if}
    </footer>
  {/if}
</article>

<style>
  .thread {
    border: var(--border) solid var(--line);
    border-inline-start: 3px solid var(--status-accepting);
    border-radius: var(--radius-control);
    background: var(--surface);
    overflow: hidden;

    &.question {
      border-inline-start-color: var(--agent);
    }

    &.waits-for-you {
      border-inline-start-color: var(--line-strong);
    }

    &.resolved {
      border-inline-start-color: var(--done);
    }

    &.collapsed {
      background: transparent;
    }
  }

  .msg {
    display: grid;
    gap: 0.3rem;
    padding: var(--space-3);

    & + .msg {
      border-block-start: 1px dashed var(--line);
    }
  }

  .who {
    display: flex;
    align-items: center;
    gap: 0.35rem;
    font-size: var(--step--1);
    color: var(--ink-2);

    b {
      color: var(--ink);
      font-weight: var(--weight-medium);
    }

    &.agent {
      color: var(--agent);

      b {
        color: var(--agent);
      }
    }

    time {
      color: var(--ink-3);
    }
  }

  .reply {
    display: grid;
    gap: var(--space-2);
    padding: 0 var(--space-3) var(--space-3);

    .row {
      display: flex;
      justify-content: flex-end;
      gap: var(--space-1);
    }
  }

  footer {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    padding: var(--space-2) var(--space-3);
    background: var(--surface-2);
    border-block-start: 1px solid var(--line);
  }

  .state {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    font-size: 0.78rem;
    color: var(--ink-2);

    &.done {
      color: var(--done);
      margin-inline-end: auto;
    }

    &.you {
      color: var(--you-strong);
      font-weight: var(--weight-medium);
    }
  }

  .resolved-line {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    inline-size: 100%;
    padding: var(--space-2) var(--space-3);
    font-size: var(--step--1);
    text-align: start;
    color: var(--done);

    .first {
      flex: 1;
      color: var(--ink-2);
      overflow: hidden;
      white-space: nowrap;
      text-overflow: ellipsis;
    }

    .muted {
      font-size: 0.75rem;
    }

    &:hover .first {
      color: var(--ink);
    }
  }
</style>
