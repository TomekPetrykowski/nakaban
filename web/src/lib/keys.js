// Keyboard helpers shared by the board and the app shell.

/** True when a key press belongs to a text field, a menu or a dialog, not to the page. */
export function typing(e) {
  const t = /** @type {HTMLElement} */ (e.target)
  return !!t.closest?.('input, textarea, select, [contenteditable]') || !!document.querySelector('dialog[open]')
}

const visible = (el) => !el.hidden && el.offsetParent !== null

/** Cards of each column, in screen order, skipping hidden ones. */
function grid(root) {
  return [...root.querySelectorAll('section.column')].map((col) => [...col.querySelectorAll('[data-card]')].filter(visible))
}

/**
 * Arrow keys move the focus between cards: ←/→ to the nearest card in the next column that has
 * any, ↑/↓ within a column. Enter opens the focused card (cards are links).
 * @param {KeyboardEvent} e
 * @param {HTMLElement} root the board's columns
 */
export function moveFocus(e, root) {
  const dir = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[e.key]
  if (!dir || e.altKey || e.ctrlKey || e.metaKey || e.shiftKey || typing(e)) return
  // Only from a card or from nowhere: arrows elsewhere (the card panel) keep scrolling.
  const focused = /** @type {HTMLElement} */ (document.activeElement)
  const active = focused?.closest?.('[data-card]')
  if (!active && focused && focused !== document.body) return
  const cols = grid(root)
  if (!cols.some((c) => c.length)) return
  e.preventDefault()

  let ci = cols.findIndex((c) => c.includes(active))
  let target
  if (ci < 0) {
    // Start from the open card, or the first card on the board.
    target = root.querySelector('[data-card][aria-current]') ?? cols.find((c) => c.length)[0]
  } else {
    const ri = cols[ci].indexOf(active)
    if (dir[1]) {
      target = cols[ci][Math.min(Math.max(ri + dir[1], 0), cols[ci].length - 1)]
    } else {
      for (let i = ci + dir[0]; i >= 0 && i < cols.length; i += dir[0]) {
        if (cols[i].length) {
          target = cols[i][Math.min(ri, cols[i].length - 1)]
          break
        }
      }
      target ??= active
    }
  }
  target?.focus()
  target?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
}

/** Focus a card's tile after the panel closes, so arrow keys continue from it. */
export function focusCard(id) {
  requestAnimationFrame(() => /** @type {HTMLElement} */ (document.querySelector(`[data-card="${CSS.escape(id)}"]`))?.focus())
}
