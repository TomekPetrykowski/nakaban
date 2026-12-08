<script>
  import Logo from './Logo.svelte'
  import ConnectionStatus from './ConnectionStatus.svelte'
  import SettingsMenu from './SettingsMenu.svelte'
  import NotificationsMenu from './NotificationsMenu.svelte'

  /** @type {{ crumbs?: import('svelte').Snippet, actions?: import('svelte').Snippet }} */
  let { crumbs, actions } = $props()
</script>

<header class="topbar">
  <a class="brand" href="#/" aria-label="All boards">
    <Logo />
    <span>nabakan</span>
  </a>
  {#if crumbs}
    <span class="sep" aria-hidden="true">/</span>
    {@render crumbs()}
  {/if}
  <div class="spacer"></div>
  {@render actions?.()}
  <ConnectionStatus />
  <NotificationsMenu />
  <SettingsMenu />
</header>

<style>
  .topbar {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-5);
    min-block-size: 3.5rem;
    border-block-end: var(--border) solid var(--divider);
    background: var(--chrome);

    @media (width < 40rem) {
      padding-inline: var(--space-3);
      flex-wrap: wrap;
    }
  }

  .brand {
    display: inline-flex;
    align-items: center;
    gap: 0.55rem;
    font-weight: var(--weight-strong);
    font-size: var(--step-1);
    letter-spacing: -0.03em;
    text-decoration: none;
  }

  /* On phones the board name is enough; the logo still links back to all boards. */
  @media (width < 40rem) {
    .brand:has(+ .sep) span,
    .sep {
      display: none;
    }
  }

  .sep {
    color: var(--line-strong);
    font-size: var(--step-1);
  }
</style>
