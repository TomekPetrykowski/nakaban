<script>
  import BoardsPage from './components/BoardsPage.svelte'
  import BoardPage from './components/BoardPage.svelte'
  import Toasts from './components/Toasts.svelte'
  import Lightbox from './components/Lightbox.svelte'
  import ShortcutsDialog from './components/ShortcutsDialog.svelte'
  import { typing } from './lib/keys.js'
  import { route } from './lib/router.svelte.js'
  import { data, waitingCount, connect, loadBoards, loadNotifications } from './lib/store.svelte.js'

  // Listen for changes first, then load, so nothing falls in between.
  connect()
  loadBoards()
  loadNotifications()

  let shortcuts = $state(false)

  function keydown(e) {
    if (e.key === '?' && !e.ctrlKey && !e.metaKey && !e.altKey && !typing(e)) {
      e.preventDefault()
      shortcuts = true
    }
  }

  // Everything that needs the human, across all boards: shown in the tab title and favicon.
  const waiting = $derived(waitingCount())

  $effect(() => {
    const board = route.page === 'board' ? data.boards.find((b) => b.slug === route.slug) : null
    const name = route.card ? `${route.card}` : board ? board.name : 'Boards'
    document.title = `${waiting ? `(${waiting}) ` : ''}${name} · nākaban`

    const icon = /** @type {HTMLLinkElement} */ (document.getElementById('favicon'))
    if (icon) icon.href = waiting ? '/favicon-dot.svg' : '/favicon.svg'
  })
</script>

{#if route.page === 'board'}
  {#key route.slug}
    <BoardPage slug={route.slug} cardId={route.card} />
  {/key}
{:else}
  <BoardsPage />
{/if}

<svelte:window onkeydown={keydown} />

<Toasts />
<Lightbox />
{#if shortcuts}<ShortcutsDialog onClose={() => (shortcuts = false)} />{/if}
