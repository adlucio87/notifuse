import DOMPurify from 'dompurify'

/**
 * HTML that is safe to insert in the console page: no scripts, event handlers or script URLs.
 * Templates can come from an import or from another member, so they are never trusted.
 */
export function sanitizeHtml(html: string): string {
  return DOMPurify.sanitize(html, { ADD_ATTR: ['target'] })
}

/**
 * A div for parsing HTML that is never displayed. It belongs to a document that is not
 * rendered: a div of the page itself would load its images and run their onerror handlers
 * even while detached.
 */
export function createInertDiv(): HTMLDivElement {
  return document.implementation.createHTMLDocument('').createElement('div')
}

/** Whether a page visited by a contact can be opened: a web address, outside the console. */
export function isExternalWebUrl(url: string): boolean {
  try {
    const { protocol, origin } = new URL(url)
    return (protocol === 'https:' || protocol === 'http:') && origin !== window.location.origin
  } catch {
    return false
  }
}
