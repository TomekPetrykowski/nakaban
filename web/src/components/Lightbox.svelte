<script>
  import Icon from './Icon.svelte'
  import { lightbox } from '../lib/ui.svelte.js'

  let dialog

  $effect(() => {
    if (lightbox.src && !dialog.open) dialog.showModal()
  })

  function close() {
    lightbox.src = null
  }
</script>

<dialog class="lightbox" bind:this={dialog} onclose={close} onclick={(e) => e.target === dialog && dialog.close()} aria-label="Image">
  {#if lightbox.src}
    <figure>
      <img src={lightbox.src} alt={lightbox.caption} />
      {#if lightbox.caption}<figcaption>{lightbox.caption}</figcaption>{/if}
    </figure>
    <button class="close" onclick={() => dialog.close()} aria-label="Close image"><Icon name="x" size={20} /></button>
  {/if}
</dialog>

<style>
  .lightbox {
    margin: auto;
    max-inline-size: calc(100vw - 2rem);
    max-block-size: calc(100dvh - 2rem);
    background: transparent;
    overflow: visible;

    &::backdrop {
      background: oklch(10% 0.01 250 / 0.85);
    }
  }

  figure {
    display: grid;
    gap: var(--space-2);
    justify-items: center;
  }

  img {
    max-inline-size: calc(100vw - 4rem);
    max-block-size: calc(100dvh - 6rem);
    border-radius: var(--radius-control);
    background: white;
  }

  figcaption {
    color: oklch(85% 0.01 250);
    font-size: var(--step--1);
  }

  .close {
    position: fixed;
    inset: var(--space-4) var(--space-4) auto auto;
    color: white;
    padding: var(--space-2);
    border-radius: 50%;
    background: oklch(30% 0.01 250 / 0.6);
  }
</style>
