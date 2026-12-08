<script>
  import { md } from '../lib/markdown.js'
  import { openLightbox } from '../lib/ui.svelte.js'

  /** @type {{ source: string, empty?: string }} */
  let { source, empty = '' } = $props()

  function click(e) {
    const img = e.target.closest?.('img')
    if (img) openLightbox(img.src, img.alt)
  }
</script>

{#if source?.trim()}
  <!-- Images inside open in the lightbox; the content is sanitized by DOMPurify. -->
  <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
  <div class="prose" onclick={click}>{@html md(source)}</div>
{:else if empty}
  <p class="empty">{empty}</p>
{/if}

<style>
  .empty {
    color: var(--ink-3);
    font-size: var(--step--1);
  }
</style>
