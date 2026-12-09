// Thin fetch wrapper for the REST API. Errors carry the server's message, which is written
// for people ("resolve the 2 open comments before accepting").

export class ApiError extends Error {
  /** @param {string} message @param {number} status */
  constructor(message, status) {
    super(message)
    this.status = status
  }
}

/**
 * @param {string} method
 * @param {string} path
 * @param {any} [body] JSON body, or FormData for uploads
 */
export async function request(method, path, body) {
  /** @type {RequestInit} */
  const init = { method, headers: {} }
  if (body instanceof FormData) {
    init.body = body
  } else if (body !== undefined) {
    init.body = JSON.stringify(body)
    init.headers = { 'Content-Type': 'application/json' }
  }
  let res
  try {
    res = await fetch(path, init)
  } catch {
    throw new ApiError('The server cannot be reached. Check that nākaban is running.', 0)
  }
  if (res.status === 204) return null
  const text = await res.text()
  let json = null
  try {
    json = text ? JSON.parse(text) : null
  } catch {
    // not JSON: fall through with the raw text
  }
  if (!res.ok) throw new ApiError(json?.error ?? (text || res.statusText), res.status)
  return json
}

export const api = {
  get: (path) => request('GET', path),
  post: (path, body = {}) => request('POST', path, body),
  patch: (path, body) => request('PATCH', path, body),
  del: (path) => request('DELETE', path),
}
