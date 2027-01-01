import { describe, expect, it } from 'vitest'
import { count, escapeHtml } from './funcs'

describe('count', () => {
  it('counts selected rows', () => {
    expect(count({ 1: true, 2: false, 3: true })).toBe(2)
  })

  it('counts a nested key', () => {
    expect(count({ a: { keep: true }, b: { keep: false } }, 'keep')).toBe(1)
  })
})

describe('escapeHtml', () => {
  it('escapes markup in API messages', () => {
    expect(escapeHtml('<img src=x onerror=alert(1)>')).toBe(
      '&lt;img src=x onerror=alert(1)&gt;',
    )
  })
})
