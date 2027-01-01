import { render } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import Paginate from './paginate.svelte'

function pageButtons() {
  return [...document.querySelectorAll('.pagination .page-item')].flatMap(item => {
    if (item.querySelector('#items, [id$="-items"]')) return []
    const active = item.querySelector('#page, [id$="-page"]')
    const text = (active ?? item.querySelector('a.page-link'))?.textContent?.trim() ?? ''
    return /^\d+$/.test(text) ? [text] : []
  })
}

describe('Paginate', () => {
  it('recalculates numbered buttons when the page count shrinks', async () => {
    const view = render(Paginate, {
      props: { page: 1, pageSize: 25, pages: 8, records: 25, total: 200 },
    })

    expect(pageButtons()).toEqual(['1', '2', '3', '4', '5', '6'])

    await view.rerender({ page: 1, pageSize: 100, pages: 2, records: 100, total: 200 })

    expect(pageButtons()).toEqual(['1', '2'])
  })

  it('gives each paginator unique control ids', () => {
    render(Paginate, {
      props: { page: 1, pageSize: 25, pages: 2, records: 25, total: 40 },
    })
    render(Paginate, {
      props: { page: 1, pageSize: 25, pages: 2, records: 25, total: 40 },
    })

    const ids = [...document.querySelectorAll('.paginate [id]')].map(el => el.id)
    expect(ids.length).toBeGreaterThan(0)
    expect(new Set(ids).size).toBe(ids.length)
  })
})
