import { render, screen } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import SystemStatus from './SystemStatus.svelte'

const info = {
  appName: 'Radarr',
  databaseType: 'sqlite',
  isMono: false,
  startTime: '2027-01-01T00:00:00Z',
}

describe('SystemStatus', () => {
  it('scopes tooltip targets to the application and keeps labels focusable', () => {
    render(SystemStatus, {
      props: {
        info,
        instance: { App: 'Radarr', Name: 'Radarr', URL: 'http://127.0.0.1:7878' },
      },
    })

    const appName = screen.getByText('App Name')
    expect(appName).toHaveAttribute('id', 'status-Radarr-appName')
    expect(appName).toHaveAttribute('tabindex', '0')

    const databaseType = screen.getByText('Database Type')
    expect(databaseType).toHaveAttribute('id', 'status-Radarr-databaseType')
    expect(databaseType).toHaveAttribute('tabindex', '0')
    expect(screen.getByText('sqlite')).toBeInTheDocument()
  })

  it('uses a different tooltip target for another application', () => {
    render(SystemStatus, {
      props: {
        info: { appName: 'Sonarr' },
        instance: { App: 'Sonarr', Name: 'Sonarr', URL: 'http://127.0.0.1:8989' },
      },
    })

    expect(screen.getByText('App Name')).toHaveAttribute('id', 'status-Sonarr-appName')
  })
})
