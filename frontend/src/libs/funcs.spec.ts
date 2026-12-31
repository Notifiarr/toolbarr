import { describe, expect, it } from 'vitest'
import { count } from './funcs'

describe('count', () => {
  it('counts selected rows', () => {
    expect(count({ 1: true, 2: false, 3: true })).toBe(2)
  })

  it('counts a nested key', () => {
    expect(count({ a: { keep: true }, b: { keep: false } }, 'keep')).toBe(1)
  })
})
