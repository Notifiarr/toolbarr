import { fireEvent, render, screen } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import ConfigForm from './ConfigForm.svelte'

describe('ConfigForm', () => {
  it('keeps an edit and enables Save', async () => {
    render(ConfigForm, {
      props: {
        info: {
          id: 1,
          renameMovies: true,
          replaceIllegalCharacters: false,
          colonReplacementFormat: 'delete',
          standardMovieFormat: '{Movie Title}',
          movieFolderFormat: '{Movie Title}',
        },
        instance: { App: 'Radarr', Name: 'LiveRadarr', URL: 'http://127.0.0.1' },
        tab: { id: 'Naming' },
        updating: false,
        mutating: false,
      },
    })

    const rename = screen.getAllByRole('combobox')[0]
    await fireEvent.change(rename, { target: { value: 'false' } })

    expect(rename).toHaveValue('false')
    expect(screen.getByRole('button', { name: 'Save' })).toBeEnabled()
  })

  it('names help buttons as help toggles', () => {
    render(ConfigForm, {
      props: {
        info: {
          id: 1,
          renameMovies: true,
          replaceIllegalCharacters: false,
          colonReplacementFormat: 'delete',
          standardMovieFormat: '{Movie Title}',
          movieFolderFormat: '{Movie Title}',
        },
        instance: { App: 'Radarr', Name: 'LiveRadarr', URL: 'http://127.0.0.1' },
        tab: { id: 'Naming' },
        updating: false,
        mutating: false,
      },
    })

    expect(
      screen.getByRole('button', { name: 'Help for Rename Movies' }),
    ).toBeInTheDocument()
  })
})
