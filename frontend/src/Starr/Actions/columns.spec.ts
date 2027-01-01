import { afterEach, describe, expect, it } from 'vitest'
import {
  columnShown,
  defaultColumns,
  loadColumns,
  saveColumns,
  type ColumnOption,
} from './columns'

const options: ColumnOption[] = [
  { id: 'name', label: 'Name', locked: true },
  { id: 'indexer', label: 'Indexer' },
  { id: 'date', label: 'Date' },
]

afterEach(() => {
  localStorage.clear()
})

describe('selectable columns', () => {
  it('shows every column by default', () => {
    expect(defaultColumns(options)).toEqual({ name: true, indexer: true, date: true })
  })

  it('restores saved visibility and keeps locked columns on', () => {
    saveColumns('BlockLists', { name: false, indexer: false, date: true })
    expect(loadColumns('BlockLists', options)).toEqual({
      name: true,
      indexer: false,
      date: true,
    })
  })

  it('treats a missing column as visible', () => {
    expect(columnShown({ indexer: false }, 'date')).toBe(true)
    expect(columnShown({ indexer: false }, 'indexer')).toBe(false)
  })

  it('keeps saved choices for columns the current app does not show', () => {
    saveColumns('Exclusions', { id: true, title: true, year: false })
    saveColumns('Exclusions', { id: false, title: true })
    expect(
      loadColumns('Exclusions', [
        { id: 'id', label: 'TMDb ID' },
        { id: 'title', label: 'Movie Title', locked: true },
        { id: 'year', label: 'Year' },
      ]),
    ).toEqual({ id: false, title: true, year: false })
  })

  it('ignores storage write failures', () => {
    const setItem = localStorage.setItem
    localStorage.setItem = () => {
      throw new Error('quota')
    }
    try {
      expect(() => saveColumns('Indexers', { name: true, indexer: false })).not.toThrow()
    } finally {
      localStorage.setItem = setItem
    }
  })
})
