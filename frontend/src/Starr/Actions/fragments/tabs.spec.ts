import { fireEvent, render, screen } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import Tabs, { startTab, type Tab } from './tabs.svelte'

function tabLink(name: string) {
  return screen.getByRole('link', { name })
}

describe('Actions tool menu', () => {
  it('switches tools when no save is running', async () => {
    const tab = { ...startTab }
    render(Tabs, { props: { starrApp: 'Radarr', mutating: false, tab } })

    await fireEvent.click(tabLink('Download Clients'))

    expect(tabLink('Download Clients')).toHaveClass('active')
    expect(tabLink('Indexers')).not.toHaveClass('active')
  })

  it('keeps the current tool while a save is running', async () => {
    const tab: Tab = { ...startTab }
    render(Tabs, { props: { starrApp: 'Radarr', mutating: true, tab } })

    await fireEvent.click(tabLink('Download Clients'))

    expect(tabLink('Indexers')).toHaveClass('active')
    expect(tabLink('Download Clients')).not.toHaveClass('active')
  })
})
