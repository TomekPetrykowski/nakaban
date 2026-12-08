<script>
  import Icon from './Icon.svelte'
  import Menu from './Menu.svelte'
  import { data, unreadNotifications, markNotificationRead, markAllNotificationsRead } from '../lib/store.svelte.js'
  import { cardHref, boardHref, go } from '../lib/router.svelte.js'
  import { relTime } from '../lib/format.js'

  let open = $state(false)
  let button = $state()
  let onlyUnread = $state(false)

  const unread = $derived(unreadNotifications())
  const list = $derived(data.notifications.filter((n) => !onlyUnread || !n.read))
  const boardName = (slug) => data.boards.find((b) => b.slug === slug)?.name ?? slug

  const icons = { attention: 'terminal', review: 'comment', reply: 'comment', 'taken-back': 'arrowBack', created: 'agent', question: 'comment' }

  function openNotification(n) {
    markNotificationRead(n)
    open = false
    // The card's board may not be loaded yet; the board page loads it. Deleted cards lead to the board.
    go((n.card ? cardHref(n.board, n.card) : boardHref(n.board)).slice(1))
  }
</script>

<button
  bind:this={button}
  class="btn ghost icon bell"
  onclick={() => (open = !open)}
  aria-label={unread ? `Notifications, ${unread} unread` : 'Notifications'}
  title="Notifications"
  aria-expanded={open}
>
  <Icon name="bell" size={18} />
  {#if unread}<span class="badge">{unread}</span>{/if}
</button>

<Menu bind:open anchor={button} label="Notifications" width="25rem">
  <header>
    <h2>Notifications</h2>
    <label class="filter"><input type="checkbox" bind:checked={onlyUnread} /> Unread only</label>
    <button class="link" onclick={markAllNotificationsRead} disabled={!unread}>Mark all as read</button>
  </header>

  {#if list.length === 0}
    <p class="empty">{onlyUnread ? 'You have read everything.' : 'Nothing yet. You will see here when the agent needs you.'}</p>
  {:else}
    <ul>
      {#each list as n (n.id)}
        <li>
          <button class="item" class:unread={!n.read} data-kind={n.kind} onclick={() => openNotification(n)}>
            <span class="kind-icon"><Icon name={icons[n.kind] ?? 'bell'} size={15} /></span>
            <span class="text">
              <span class="line"><b>{n.card || 'A deleted card'}</b> {n.text}</span>
              <span class="meta">{boardName(n.board)}, {relTime(n.at)}</span>
            </span>
            {#if !n.read}<span class="dot" aria-label="Unread"></span>{/if}
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</Menu>

<style>
  .bell {
    position: relative;
  }

  .badge {
    position: absolute;
    inset: -1px -3px auto auto;
    min-inline-size: 1.05rem;
    block-size: 1.05rem;
    padding-inline: 0.25rem;
    display: grid;
    place-items: center;
    border-radius: var(--radius-pill);
    background: var(--you);
    color: var(--you-ink);
    font-size: 0.68rem;
    font-weight: var(--weight-strong);
    box-shadow: 0 0 0 2px var(--surface);
  }

  header {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-4);
    border-block-end: 1px solid var(--line);
    position: sticky;
    top: 0;
    background: var(--surface);
  }

  h2 {
    font-size: var(--step-0);
    margin-inline-end: auto;
  }

  .filter {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    font-size: var(--step--2);
    color: var(--ink-2);
  }

  .link {
    font-size: var(--step--2);
    color: var(--agent);

    &:disabled {
      color: var(--ink-3);
      cursor: default;
    }
  }

  ul {
    list-style: none;
    padding: var(--space-1);
  }

  .item {
    display: grid;
    grid-template-columns: auto 1fr auto;
    gap: var(--space-3);
    align-items: start;
    inline-size: 100%;
    padding: var(--space-2) var(--space-3);
    border-radius: var(--radius-control);
    text-align: start;
    color: var(--ink-2);

    &:hover {
      background: var(--surface-2);
    }

    &.unread {
      color: var(--ink);
    }
  }

  .kind-icon {
    display: grid;
    place-items: center;
    inline-size: 1.75rem;
    block-size: 1.75rem;
    border-radius: 50%;
    background: var(--surface-3);
    color: var(--ink-2);
  }

  [data-kind='attention'] .kind-icon {
    background: var(--you);
    color: var(--you-ink);
  }

  [data-kind='review'] .kind-icon,
  [data-kind='question'] .kind-icon {
    background: var(--you-soft);
    color: var(--you-strong);
    box-shadow: inset 0 0 0 var(--border) var(--you);
  }

  [data-kind='reply'] .kind-icon,
  [data-kind='taken-back'] .kind-icon,
  [data-kind='created'] .kind-icon {
    background: var(--agent-soft);
    color: var(--agent);
  }

  .text {
    display: grid;
    gap: 0.1rem;
    font-size: var(--step--1);
  }

  .line b {
    font-weight: var(--weight-medium);
  }

  .meta {
    font-size: var(--step--2);
    color: var(--ink-3);
  }

  .dot {
    inline-size: 0.5rem;
    block-size: 0.5rem;
    margin-block-start: 0.45rem;
    border-radius: 50%;
    background: var(--agent);
  }

  .empty {
    padding: var(--space-5) var(--space-4);
    color: var(--ink-3);
    font-size: var(--step--1);
  }
</style>
