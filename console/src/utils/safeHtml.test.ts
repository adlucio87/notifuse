import { describe, it, expect } from 'vitest'
import { createInertDiv, isExternalWebUrl, sanitizeHtml } from './safeHtml'

describe('sanitizeHtml', () => {
  it('removes everything that can run code', () => {
    const html = sanitizeHtml(
      '<p onclick="steal()">Hi<img src="x" onerror="steal()"><script>steal()</script><a href="javascript:steal()">x</a></p>'
    )
    expect(html).not.toMatch(/onclick|onerror|script/i)
    expect(html).toContain('Hi')
  })

  it('keeps the formatting and the Liquid of a template', () => {
    const html =
      '<p style="color: red">Hi {{ contact.first_name }} <a href="{{ unsubscribe_url }}" target="_blank">bye</a></p>'
    expect(sanitizeHtml(html)).toBe(html)
  })
})

describe('createInertDiv', () => {
  it('belongs to a document that is not the page', () => {
    const div = createInertDiv()
    div.innerHTML = '<b>x</b>'
    expect(div.ownerDocument).not.toBe(document)
    expect(div.ownerDocument.defaultView).toBeNull()
    expect(div.textContent).toBe('x')
  })
})

describe('isExternalWebUrl', () => {
  it('accepts web pages only, and never the console itself', () => {
    expect(isExternalWebUrl('https://shop.example.com/a?b=c')).toBe(true)
    expect(isExternalWebUrl('javascript:alert(1)')).toBe(false)
    expect(isExternalWebUrl('data:text/html,x')).toBe(false)
    expect(isExternalWebUrl(`${window.location.origin}/console`)).toBe(false)
    expect(isExternalWebUrl('/relative')).toBe(false)
  })
})
