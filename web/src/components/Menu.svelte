<!--
  A menu anchored under its trigger. It is a modal <dialog> with a transparent backdrop, so a click
  outside only closes the menu and never reaches the card underneath.
-->
<script>
  /**
   * @type {{
   *   open: boolean,
   *   anchor: HTMLElement | undefined,
   *   label: string,
   *   width?: string,
   *   variant?: string,
   *   align?: 'start' | 'end',
   *   children: import('svelte').Snippet,
   * }}
   */
  let { open = $bindable(false), anchor, label, width = '20rem', variant = '', align = 'end', children } = $props()

  let dialog
  let top = $state(0)
  let right = $state(0)
  let left = $state(0)

  $effect(() => {
    if (open) {
      const r = anchor?.getBoundingClientRect()
      if (r) {
        top = r.bottom + 6
        right = Math.max(8, window.innerWidth - r.right)
        left = Math.max(8, r.left)
      }
      if (!dialog.open) dialog.showModal()
    } else if (dialog.open) {
      dialog.close()
    }
  })
</script>

<dialog
  bind:this={dialog}
  class="menu {variant}"
  style:top="{top}px"
  style:right={align === 'end' ? `${right}px` : 'auto'}
  style:left={align === 'start' ? `${left}px` : 'auto'}
  style:inline-size={width}
  aria-label={label}
  onclose={() => (open = false)}
  onclick={(e) => e.target === dialog && dialog.close()}
>
  <div class="inner">
    {@render children()}
  </div>
</dialog>

<style>
  .menu {
    position: fixed;
    margin: 0;
    inset-block-end: auto;
    max-inline-size: calc(100vw - 1rem);
    max-block-size: min(32rem, calc(100dvh - 5rem));
    padding: 0;
    background: var(--surface);
    border: var(--border) solid var(--line);
    border-radius: var(--radius-overlay);
    box-shadow: var(--shadow-overlay);
    overflow: auto;

    &::backdrop {
      background: transparent;
    }

    &[open] {
      animation: menu-in 120ms var(--ease-out);
    }

    &.dashed {
      border: var(--border) dashed color-mix(in oklch, var(--agent) 55%, transparent);
    }
  }

  .inner {
    display: grid;
  }

  @keyframes menu-in {
    from {
      opacity: 0;
      transform: translateY(-4px);
    }
  }
</style>
