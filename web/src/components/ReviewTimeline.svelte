<script>
  import Icon from './Icon.svelte'
  import Markdown from './Markdown.svelte'
  import Thread from './Thread.svelte'
  import { relTime, dateTime } from '../lib/format.js'

  /** @type {{ card: any }} */
  let { card } = $props()

  const verdicts = {
    comment: { label: 'commented', cls: '' },
    request_changes: { label: 'requested changes', cls: 'changes' },
    accept: { label: 'accepted', cls: 'done' },
  }
</script>

<ol class="timeline">
  {#each card.timeline as entry (entry.id)}
    {#if entry.type === 'submission'}
      {@const agent = entry.author === 'agent'}
      <li class="entry" class:agent class:you={!agent}>
        <span class="node"><Icon name={agent ? 'agent' : 'user'} size={14} /></span>
        <div class="body">
          <p class="line">
            <b>{agent ? 'Agent' : 'You'}</b> submitted for review
            <span class="chip agent">Round {entry.round}</span>
            <time datetime={entry.at} title={dateTime(entry.at)}>{relTime(entry.at)}</time>
          </p>
          {#if entry.body}
            <div class="box">
              <Markdown source={entry.body} />
            </div>
          {/if}
        </div>
      </li>
    {:else if entry.type === 'review'}
      {@const v = verdicts[entry.verdict]}
      <li class="entry you {v.cls}">
        <span class="node"><Icon name={entry.verdict === 'accept' ? 'check' : entry.verdict === 'request_changes' ? 'x' : 'user'} size={14} /></span>
        <div class="body">
          <p class="line">
            <b>You</b>
            {v.label}
            <time datetime={entry.at} title={dateTime(entry.at)}>{relTime(entry.at)}</time>
          </p>
          {#if entry.body}
            <div class="box"><Markdown source={entry.body} /></div>
          {/if}
          {#if entry.threads.length}
            <div class="threads">
              {#each entry.threads as thread (thread.id)}
                <Thread {card} {thread} />
              {/each}
            </div>
          {/if}
        </div>
      </li>
    {:else if entry.type === 'taken-back'}
      <li class="entry event">
        <span class="node small"></span>
        <p class="line">
          <b>{entry.author === 'agent' ? 'Agent' : 'You'}</b> took the card back to make changes <time datetime={entry.at}>{relTime(entry.at)}</time>
        </p>
      </li>
    {/if}
  {/each}
</ol>

<style>
  .timeline {
    list-style: none;
    padding: 0;
    display: grid;
    gap: var(--space-4);
    position: relative;

    &::before {
      content: '';
      position: absolute;
      inset-block: 0.75rem;
      inset-inline-start: 0.8rem;
      inline-size: 2px;
      background: var(--line);
    }
  }

  .entry {
    display: grid;
    grid-template-columns: 1.75rem 1fr;
    gap: var(--space-3);
    position: relative;
  }

  .node {
    display: grid;
    place-items: center;
    inline-size: 1.75rem;
    block-size: 1.75rem;
    border-radius: 50%;
    background: var(--surface-3);
    color: var(--ink-2);
    box-shadow: 0 0 0 3px var(--surface);

    &.small {
      inline-size: 0.6rem;
      block-size: 0.6rem;
      margin: 0.45rem auto 0;
      background: var(--line-strong);
    }
  }

  .agent .node {
    background: var(--agent-soft);
    color: var(--agent);
  }

  .changes .node {
    background: var(--changes-soft);
    color: var(--changes);
  }

  .done .node {
    background: var(--done-soft);
    color: var(--done);
  }

  .body {
    display: grid;
    gap: var(--space-2);
    min-inline-size: 0;
  }

  .line {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.35rem;
    font-size: var(--step--1);
    color: var(--ink-2);
    min-block-size: 1.75rem;

    b {
      color: var(--ink);
    }

    time {
      color: var(--ink-3);
    }
  }

  .agent .line b {
    color: var(--agent);
  }

  .box {
    padding: var(--space-3);
    background: var(--surface);
    border: var(--border) solid var(--line);
    border-radius: var(--radius-control);
  }

  .threads {
    display: grid;
    gap: var(--space-2);
  }

  .event .line {
    min-block-size: auto;
  }
</style>
