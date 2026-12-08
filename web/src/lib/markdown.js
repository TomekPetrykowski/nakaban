import { marked } from 'marked'
import DOMPurify from 'dompurify'

marked.setOptions({ gfm: true, breaks: true })

/** Render card markdown to sanitized HTML. Images link to `/files/<id>` on this server. */
export function md(src) {
  return DOMPurify.sanitize(/** @type {string} */ (marked.parse(src ?? '', { async: false })))
}
