<script>
  import Icon from './Icon.svelte'
  import { toasts, dismissToast } from '../lib/ui.svelte.js'

  const icons = { attention: 'terminal', review: 'comment', info: 'check', error: 'x' }
</script>

<div class="toasts" role="status" aria-live="polite">
  {#each toasts as t (t.id)}
    <div class="toast" data-kind={t.kind}>
      <span class="icon"><Icon name={icons[t.kind]} size={16} /></span>
      <div class="text">
        <p class="title">{t.title}</p>
        {#if t.body}<p class="body">{t.body}</p>{/if}
        {#if t.href}<a href={t.href} onclick={() => dismissToast(t.id)}>Open card</a>{/if}
      </div>
      <button class="close" onclick={() => dismissToast(t.id)} aria-label="Dismiss"><Icon name="x" size={14} /></button>
    </div>
  {/each}
</div>

<style>
  .toasts {
    position: fixed;
    inset: auto var(--space-4) var(--space-4) auto;
    display: grid;
    gap: var(--space-2);
    inline-size: min(24rem, calc(100vw - 2rem));
    z-index: 10;
  }

  .toast {
    display: grid;
    grid-template-columns: auto 1fr auto;
    gap: var(--space-3);
    align-items: start;
    padding: var(--space-3) var(--space-3) var(--space-3) var(--space-4);
    background: var(--ink);
    color: var(--paper);
    border-radius: var(--radius-control);
    box-shadow: var(--shadow-overlay);
    animation: toast-in 220ms var(--ease-out);

    &[data-kind='attention'] {
      background: var(--you);
      color: var(--you-ink);
    }

    &[data-kind='error'] .icon {
      color: var(--changes);
    }
  }

  @keyframes toast-in {
    from {
      opacity: 0;
      transform: translateY(0.75rem);
    }
  }

  .icon {
    margin-block-start: 0.1rem;
  }

  .title {
    font-weight: var(--weight-medium);
    font-size: var(--step--1);
  }

  .body {
    font-size: 0.8rem;
    opacity: 0.85;
    display: -webkit-box;
    -webkit-line-clamp: 3;
    line-clamp: 3;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  a {
    font-size: 0.8rem;
    font-weight: var(--weight-medium);
  }

  .close {
    opacity: 0.7;
    padding: 0.15rem;

    &:hover {
      opacity: 1;
    }
  }
</style>
