<script>
  /** @type {{ onClose: () => void }} */
  let { onClose } = $props()

  let dialog
  $effect(() => {
    dialog.showModal()
  })

  const mod = /Mac|iPhone|iPad/.test(navigator.platform) ? '⌘' : 'Ctrl'
  const groups = [
    {
      title: 'Board',
      keys: [
        [['←', '→', '↑', '↓'], 'Move between cards'],
        [['Enter'], 'Open the card'],
        [['Esc'], 'Close the card'],
        [['Tab'], 'Next control'],
      ],
    },
    {
      title: 'Writing',
      keys: [
        [[mod, 'Enter'], 'Send a comment, reply or review; save a description'],
        [['Esc'], 'Leave the text field'],
      ],
    },
    { title: 'Anywhere', keys: [[['?'], 'Show these shortcuts']] },
  ]
</script>

<dialog class="modal" bind:this={dialog} onclose={onClose} aria-labelledby="shortcuts-title">
  <div class="modal-body">
    <h2 id="shortcuts-title">Keyboard shortcuts</h2>
    {#each groups as g (g.title)}
      <section>
        <h3>{g.title}</h3>
        <dl>
          {#each g.keys as [keys, what] (what)}
            <dt>
              {#each keys as k (k)}<kbd>{k}</kbd>{/each}
            </dt>
            <dd>{what}</dd>
          {/each}
        </dl>
      </section>
    {/each}
    <div class="modal-actions">
      <button type="button" class="btn" onclick={() => dialog.close()}>Close</button>
    </div>
  </div>
</dialog>

<style>
  h3 {
    font-size: var(--step--1);
    font-weight: var(--weight-medium);
    color: var(--ink-3);
    margin-block-end: var(--space-2);
  }

  dl {
    display: grid;
    grid-template-columns: 8rem 1fr;
    gap: var(--space-2) var(--space-4);
    align-items: baseline;
  }

  dt {
    display: flex;
    gap: 0.25rem;
  }

  dd {
    color: var(--ink-2);
  }

  kbd {
    min-inline-size: 1.6em;
    padding: 0.1em 0.4em;
    text-align: center;
    background: var(--surface-2);
    border: var(--border) solid var(--line);
    border-block-end-width: 2px;
    border-radius: 4px;
  }
</style>
