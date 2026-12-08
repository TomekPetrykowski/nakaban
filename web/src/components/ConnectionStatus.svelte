<script>
  import { connection } from '../lib/store.svelte.js'
</script>

<span class="conn" data-status={connection.status} role="status">
  <span class="dot" aria-hidden="true"></span>
  <span class="label">{connection.status === 'live' ? 'Live' : 'Reconnecting…'}</span>
</span>

<style>
  .conn {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    font-size: var(--step--1);
    color: var(--ink-2);
    white-space: nowrap;
  }

  @media (width < 40rem) {
    [data-status='live'] .label {
      position: absolute;
      inline-size: 1px;
      block-size: 1px;
      overflow: hidden;
      clip-path: inset(50%);
    }
  }

  .dot {
    inline-size: 0.5rem;
    block-size: 0.5rem;
    border-radius: 50%;
    background: var(--done);
  }

  [data-status='reconnecting'] {
    color: var(--you-strong);

    .dot {
      background: var(--you);
      animation: blink 1s steps(2, jump-none) infinite;
    }
  }

  @keyframes blink {
    50% {
      opacity: 0.2;
    }
  }
</style>
