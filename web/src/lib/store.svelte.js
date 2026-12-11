// Client-side state, loaded from the REST API and kept current by the SSE stream.
//
// Mutations update this state right away (so drag and drop feels instant), send the change to
// the server and then take the server's version of the card. If the server refuses (a workflow
// rule, a conflict), a toast shows its message and the board reloads.
import { api } from './api.js'
import { notify } from './ui.svelte.js'
import { cardHref } from './router.svelte.js'

export const data = $state({
  /** Boards from /api/boards; a board page adds `sprints`. */
  boards: [],
  /** Cards of the boards that have been opened. */
  cards: [],
  /** Notifications collected from the event stream while the page is open. */
  notifications: [],
  /** Whether the board list has loaded. */
  ready: false,
  /** Load state per board slug: 'loading' | 'ready' | 'missing'. */
  loaded: {},
})

/** SSE connection state shown in the top bar: 'connecting' | 'live' | 'offline'. */
export const connection = $state({ status: 'connecting' })

const now = () => new Date().toISOString()

export const byPosition = (a, b) => a.position - b.position

export const boardBySlug = (slug) => data.boards.find((b) => b.slug === slug && !b.archivedAt)
export const activeBoards = () => data.boards.filter((b) => !b.archivedAt)
export const cardsOf = (slug) => data.cards.filter((c) => c.board === slug)
export const cardById = (id) => data.cards.find((c) => c.id === id)
export const fileUrl = (id) => `/files/${id}`

export const threadsOf = (card) => card.timeline.filter((e) => e.type === 'review').flatMap((e) => e.threads)
export const openThreads = (card) => threadsOf(card).filter((t) => !t.resolvedAt)
/** Questions are threads outside the review, on a card in any state. */
export const openQuestions = (card) => (card.questions ?? []).filter((t) => !t.resolvedAt)
/** Open questions where the agent spoke last: they wait for the human. */
export const questionsForYou = (card) => openQuestions(card).filter((t) => (t.replies.at(-1)?.author ?? t.author) === 'agent')

/** Why a card needs the human right now, or null. Attention beats review. */
export function needsYou(card) {
  if (card.attention) return 'attention'
  if (questionsForYou(card).length) return 'question'
  if (card.status === 'accepting') return 'review'
  return null
}

const EMPTY_COUNTS = { backlog: 0, todo: 0, 'in-progress': 0, accepting: 0, finished: 0 }

/** Counts for the board list, as the server computed them: the backlog plus the active sprint. */
export function boardStats(slug) {
  const board = data.boards.find((b) => b.slug === slug)
  const stats = board?.stats ?? { counts: EMPTY_COUNTS, attention: 0, review: 0, lastAt: '' }
  return {
    counts: stats.counts,
    total: Object.values(stats.counts).reduce((a, b) => a + b, 0),
    sprint: board?.sprints ? activeSprint(board) : (board?.sprint ?? null),
    attention: stats.attention,
    review: stats.review,
    questions: stats.questions ?? 0,
    lastAt: stats.lastAt || board?.createdAt,
  }
}

/** How many cards wait for the human across all boards. */
export const waitingCount = () => activeBoards().reduce((n, b) => n + (b.stats?.attention ?? 0) + (b.stats?.review ?? 0) + (b.stats?.questions ?? 0), 0)

// ---------- loading ----------

/** Server card → client card. */
function normalize(card) {
  return { timeline: [], files: [], checklist: [], ...card }
}

function upsertCard(raw) {
  const card = normalize(raw)
  const existing = cardById(card.id)
  if (existing) Object.assign(existing, card)
  else data.cards.push(card)
  return cardById(card.id)
}

function removeCard(id) {
  const i = data.cards.findIndex((c) => c.id === id)
  if (i >= 0) data.cards.splice(i, 1)
}

function upsertBoard(raw) {
  const existing = data.boards.find((b) => b.slug === raw.slug)
  if (existing) Object.assign(existing, raw)
  else data.boards.push(raw)
  return data.boards.find((b) => b.slug === raw.slug)
}

function upsertSprint(slug, sprint) {
  const board = data.boards.find((b) => b.slug === slug)
  if (!board?.sprints) return
  const existing = board.sprints.find((s) => s.id === sprint.id)
  if (existing) Object.assign(existing, sprint)
  else board.sprints.push(sprint)
}

export async function loadBoards() {
  try {
    const list = await api.get('/api/boards')
    for (const b of list) upsertBoard(b)
    const slugs = new Set(list.map((b) => b.slug))
    for (const b of data.boards) if (!slugs.has(b.slug)) b.archivedAt ??= now()
  } catch (err) {
    notify({ kind: 'error', title: 'Boards did not load', body: err.message })
  } finally {
    data.ready = true
  }
}

/** Load a board with its sprints, the backlog and the active sprint's cards. */
export async function loadBoard(slug) {
  if (!data.loaded[slug]) data.loaded[slug] = 'loading'
  try {
    const view = await api.get(`/api/boards/${encodeURIComponent(slug)}`)
    upsertBoard({ ...view.board, sprints: view.sprints })
    // Replace the board's current cards; cards of closed sprints stay cached for history.
    const fresh = new Set(view.cards.map((c) => c.id))
    for (const c of cardsOf(slug)) {
      const historic = c.status === 'finished' && c.sprint && c.sprint !== view.viewing?.id
      if (!fresh.has(c.id) && !historic) removeCard(c.id)
    }
    for (const c of view.cards) upsertCard(c)
    data.loaded[slug] = 'ready'
  } catch (err) {
    if (err.status === 404) data.loaded[slug] = 'missing'
    else {
      data.loaded[slug] = data.loaded[slug] === 'loading' ? 'missing' : data.loaded[slug]
      notify({ kind: 'error', title: 'Board did not load', body: err.message })
    }
  }
}

/** Load the cards of a closed sprint, for the history view. */
export async function loadSprint(slug, sprintId) {
  try {
    const view = await api.get(`/api/boards/${encodeURIComponent(slug)}?sprint=${sprintId}`)
    for (const c of view.cards) upsertCard(c)
  } catch (err) {
    notify({ kind: 'error', title: 'Sprint did not load', body: err.message })
  }
}

/** Show the server's refusal and get back in step with it. */
function failed(title, slug) {
  return (err) => {
    notify({ kind: 'error', title, body: err.message })
    if (slug) loadBoard(slug)
    return null
  }
}

// ---------- live updates ----------

let source = null
let refreshTimer = null

/** Board counts change with almost every event; refetch them once things settle. */
function refreshBoardsSoon() {
  clearTimeout(refreshTimer)
  refreshTimer = setTimeout(loadBoards, 400)
}

export function connect() {
  if (source) return
  source = new EventSource('/api/events')
  source.onopen = () => {
    connection.status = 'live'
  }
  source.onerror = () => {
    if (connection.status === 'live') {
      notify({ kind: 'error', title: 'Lost connection to the server', body: 'Changes from the agent will appear once it reconnects.' })
    }
    connection.status = 'offline'
    // The browser retries by itself unless the server answered with an error.
    if (source.readyState === EventSource.CLOSED) {
      source = null
      setTimeout(connect, 3000)
    }
  }
  source.addEventListener('change', (e) => apply(JSON.parse(e.data)))
  source.addEventListener('resync', () => {
    loadBoards()
    loadNotifications()
    for (const slug of Object.keys(data.loaded)) if (data.loaded[slug] === 'ready') loadBoard(slug)
  })
}

function apply({ type, board, payload }) {
  if (!type.startsWith('notification.')) refreshBoardsSoon()
  const loaded = data.loaded[board] === 'ready'
  switch (type) {
    case 'notification.created':
      received(payload)
      return
    case 'notification.read': {
      const n = data.notifications.find((x) => x.id === payload.id)
      if (n) n.read = true
      return
    }
    case 'notification.read-all':
      for (const n of data.notifications) n.read = true
      return
    case 'board.created':
    case 'board.updated':
      upsertBoard(payload)
      return
    case 'board.archived': {
      const b = data.boards.find((x) => x.slug === payload.slug)
      if (b) b.archivedAt = now()
      return
    }
    case 'sprint.started':
    case 'sprint.updated':
    case 'sprint.closed':
      upsertSprint(board, payload)
      return
    case 'card.deleted':
      removeCard(payload.id)
      return
  }
  if (!/^(card|checklist|attention|review|comment|thread)\./.test(type)) return

  if (loaded) upsertCard(payload)
}

/** A notification the server stored: add it to the bell, and toast what needs you now. */
function received(n) {
  if (data.notifications.some((x) => x.id === n.id)) return
  data.notifications.unshift(n)
  const href = cardHref(n.board, n.card)
  const title = cardById(n.card)?.title ?? ''
  switch (n.kind) {
    case 'attention':
      notify({ kind: 'attention', title: `${n.card} is waiting for you`, body: n.text.replace(/^is waiting for you: /, ''), href })
      break
    case 'review':
      notify({ kind: 'review', title: `${n.card} is ready for review`, body: title, href })
      break
    case 'taken-back':
      notify({ kind: 'info', title: `Agent took ${n.card} back to make changes`, body: title, href })
      break
    case 'question':
      notify({ kind: 'attention', title: `The agent asks about ${n.card}`, body: n.text.replace(/^has a question from the agent: /, ''), href })
      break
    case 'reply':
      notify({ kind: 'info', title: `Agent replied on ${n.card}`, body: n.text.replace(/^has a new reply from the agent: /, ''), href })
      break
  }
}

// ---------- sprints ----------
// A sprint is a named stage of a board. The backlog is shared by the whole board; every other
// column shows the cards of one sprint. A card joins the active sprint when it leaves the backlog.

export const sprintsOf = (board) => board?.sprints ?? []
export const activeSprint = (board) => sprintsOf(board).find((s) => s.status === 'active') ?? null
export const sprintById = (board, id) => sprintsOf(board).find((s) => s.id === id) ?? null
export const cardsInSprint = (slug, sprintId) => cardsOf(slug).filter((c) => c.sprint === sprintId)
export const unfinishedInSprint = (slug, sprintId) => cardsInSprint(slug, sprintId).filter((c) => c.status !== 'finished')

const boardOf = (slug) => data.boards.find((b) => b.slug === slug)

/** Sprint the card should belong to after moving to `status` (mirrors the server). */
function sprintFor(card, status) {
  if (status === 'backlog') return null
  if (status === 'finished' && card.status === 'finished') return card.sprint
  const board = boardOf(card.board)
  const current = card.sprint ? sprintById(board, card.sprint) : null
  if (current?.status === 'active') return current.id
  return activeSprint(board)?.id ?? null
}

export async function startSprint(board, values) {
  const sprint = await api.post(`/api/boards/${board.slug}/sprints`, values).catch(failed('Sprint not started'))
  if (sprint) {
    upsertSprint(board.slug, sprint)
    loadBoard(board.slug) // work in progress joined the sprint
  }
  return sprint
}

/**
 * Close the active sprint.
 * decisions: { [cardId]: 'next' | 'backlog' } for every unfinished card
 * next: settings for the following sprint, or null to not start one
 */
export async function closeSprint(board, sprint, decisions, next) {
  const res = await api.post(`/api/sprints/${sprint.id}/close`, { decisions, next }).catch(failed('Sprint not closed', board.slug))
  if (res) await loadBoard(board.slug)
  return res?.next ?? null
}

export async function updateSprint(sprint, patch) {
  const old = { ...sprint }
  Object.assign(sprint, patch)
  const saved = await api
    .patch(`/api/sprints/${sprint.id}`, { ...old, ...patch, id: undefined, status: undefined, startedAt: undefined, closedAt: undefined })
    .catch((err) => {
      Object.assign(sprint, old)
      return failed('Sprint not saved')(err)
    })
  if (saved) Object.assign(sprint, saved)
}

// ---------- notifications ----------

export const unreadNotifications = () => data.notifications.filter((n) => !n.read).length

export async function loadNotifications() {
  try {
    const list = await api.get('/api/notifications')
    const fresh = new Set(list.map((n) => n.id))
    data.notifications = [...list, ...data.notifications.filter((n) => !fresh.has(n.id))].sort((a, b) => b.id - a.id)
  } catch (err) {
    notify({ kind: 'error', title: 'Notifications did not load', body: err.message })
  }
}

export async function markNotificationRead(n) {
  if (n.read) return
  n.read = true
  await api.post(`/api/notifications/${n.id}/read`).catch(() => {})
}

export async function markAllNotificationsRead() {
  for (const n of data.notifications) n.read = true
  await api.post('/api/notifications/read-all').catch(failed('Notifications not marked as read'))
}

// ---------- cards ----------

export async function createCard(slug, status, title) {
  const card = await api.post(`/api/boards/${slug}/cards`, { title, status }).catch(failed('Card not created'))
  return card ? upsertCard(card) : null
}

export async function updateCard(card, patch) {
  Object.assign(card, patch, { updatedAt: now() })
  const saved = await api.patch(`/api/cards/${card.id}`, patch).catch(failed('Card not saved', card.board))
  if (saved) upsertCard(saved)
}

export async function deleteCard(card) {
  removeCard(card.id)
  await api.del(`/api/cards/${card.id}`).catch(failed('Card not deleted', card.board))
}

/** Move a card into `status`, placed before `beforeId` (or at the end). */
export async function moveCard(card, status, beforeId = null) {
  const col = cardsOf(card.board)
    .filter((c) => c.status === status && c.id !== card.id && (status === 'backlog' || c.sprint === sprintFor(card, status)))
    .sort(byPosition)
  let position
  const i = beforeId ? col.findIndex((c) => c.id === beforeId) : -1
  if (i >= 0) {
    const prev = col[i - 1]
    position = prev ? (prev.position + col[i].position) / 2 : col[i].position - 1
  } else {
    position = col.length ? col.at(-1).position + 1 : 1
  }
  card.sprint = sprintFor(card, status)
  card.status = status
  card.position = position
  card.updatedAt = now()

  const saved = await api.post(`/api/cards/${card.id}/move`, { status, before: i >= 0 ? beforeId : '' }).catch(failed(`${card.id} not moved`, card.board))
  if (saved) upsertCard(saved)
}

export async function dismissAttention(card) {
  card.attention = null
  const saved = await api.del(`/api/cards/${card.id}/attention`).catch(failed('Not dismissed', card.board))
  if (saved) upsertCard(saved)
}

// ---------- checklist ----------

async function checklistCall(card, title, promise) {
  const saved = await promise.catch(failed(title, card.board))
  if (saved) upsertCard(saved)
}

export function addChecklistItem(card, text) {
  return checklistCall(card, 'Step not added', api.post(`/api/cards/${card.id}/checklist`, { items: [text] }))
}

export function toggleChecklistItem(card, item) {
  item.done = !item.done
  return checklistCall(card, 'Step not saved', api.patch(`/api/checklist/${item.id}`, { done: item.done }))
}

export function editChecklistItem(card, item, text) {
  item.text = text
  return checklistCall(card, 'Step not saved', api.patch(`/api/checklist/${item.id}`, { text }))
}

export function removeChecklistItem(card, item) {
  card.checklist.splice(card.checklist.indexOf(item), 1)
  return checklistCall(card, 'Step not removed', api.del(`/api/checklist/${item.id}`))
}

export function reorderChecklist(card, fromId, beforeId) {
  const list = card.checklist
  const from = list.findIndex((i) => i.id === fromId)
  if (from < 0) return
  const [item] = list.splice(from, 1)
  const to = beforeId ? list.findIndex((i) => i.id === beforeId) : list.length
  list.splice(to < 0 ? list.length : to, 0, item)
  return checklistCall(card, 'Steps not reordered', api.patch(`/api/checklist/${fromId}`, { move: true, before: beforeId ?? 0 }))
}

// ---------- files ----------

/** Upload an image to a card; resolves to the attachment id for a `/files/<id>` link. */
export async function uploadImage(card, file) {
  if (!file.type.startsWith('image/')) throw new Error('Only images can be attached.')
  const form = new FormData()
  form.append('file', file, file.name || 'image.png')
  const att = await api.post(`/api/cards/${card.id}/attachments`, form)
  if (!card.files.some((f) => f.id === att.id)) card.files.push(att)
  return att.id
}

// ---------- review ----------

/**
 * Submit a review as the user. Each comment starts a thread.
 * @param {any} card @param {string} verdict 'comment' | 'request_changes' | 'accept'
 * @param {string} body @param {string[]} [comments]
 */
export async function submitReview(card, verdict, body, comments = []) {
  const saved = await api.post(`/api/cards/${card.id}/reviews`, { verdict, body, comments }).catch(failed('Review not submitted', card.board))
  if (saved) upsertCard(saved)
  return !!saved
}

export async function resolveThread(card, thread) {
  thread.resolvedAt = now()
  const saved = await api.post(`/api/threads/${thread.id}/resolve`).catch(failed('Comment not resolved', card.board))
  if (saved) upsertCard(saved)
}

/** Ask the agent something, or leave a remark, on a card outside the review. */
export async function askQuestion(card, body) {
  const saved = await api.post(`/api/cards/${card.id}/questions`, { body }).catch(failed('Question not sent', card.board))
  if (saved) upsertCard(saved)
  return !!saved
}

export async function replyToThread(card, thread, body) {
  const saved = await api.post(`/api/threads/${thread.id}/replies`, { body }).catch(failed('Reply not sent', card.board))
  if (saved) upsertCard(saved)
  return !!saved
}

// ---------- boards ----------

export async function createBoard({ name, slug, key, description = '' }) {
  const board = await api.post('/api/boards', { name, slug, key, description })
  return upsertBoard({ ...board, stats: { counts: { ...EMPTY_COUNTS }, attention: 0, review: 0, lastAt: board.createdAt }, sprint: null })
}

export async function updateBoard(board, patch) {
  Object.assign(board, patch)
  const saved = await api.patch(`/api/boards/${board.slug}`, patch).catch(failed('Board not saved', board.slug))
  if (saved) upsertBoard(saved)
}

export async function archiveBoard(board) {
  board.archivedAt = now()
  await api.del(`/api/boards/${board.slug}`).catch(failed('Board not archived'))
}
