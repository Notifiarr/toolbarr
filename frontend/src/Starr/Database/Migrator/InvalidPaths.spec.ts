import { render, screen } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import InvalidPaths from './InvalidPaths.svelte'

const instance = { App: 'Radarr', Name: 'Radarr' }

function info(
  invalid: Record<string, Array<{ ID: number; Path: string; Name?: string }>>,
) {
  return {
    RootFolders: ['/movies/', '/archive/'],
    Table: {
      MovieFiles: { Column: 'Path', Name: 'RelativePath' },
      Collections: { Column: 'Path', Name: '""' },
      ImportLists: { Column: 'RootFolderPath', Name: '""' },
    },
    Invalid: invalid,
  }
}

describe('InvalidPaths', () => {
  it('keeps a completed table visible after its last invalid row is fixed', async () => {
    const view = render(InvalidPaths, {
      props: {
        info: info({ MovieFiles: [{ ID: 1, Path: '/old/movie.mkv', Name: 'Movie' }] }),
        instance,
        updating: false,
        open: { MovieFiles: true },
        msg: '',
        msgTable: '',
        onsave: () => {},
      },
    })

    expect(screen.getByRole('button', { name: /MovieFiles/ })).toBeInTheDocument()

    await view.rerender({
      info: info({}),
      instance,
      updating: false,
      open: { MovieFiles: true },
      msg: 'Updated 1 items.',
      msgType: 'success',
      msgTable: 'MovieFiles',
      onsave: () => {},
    })

    expect(screen.getByRole('button', { name: /MovieFiles/ })).toBeInTheDocument()
    expect(screen.getByText('Updated 1 items.')).toBeInTheDocument()
  })

  it('renders a newly added table without throwing', async () => {
    const view = render(InvalidPaths, {
      props: {
        info: info({ MovieFiles: [{ ID: 1, Path: '/old/movie.mkv', Name: 'Movie' }] }),
        instance,
        updating: false,
        open: { MovieFiles: true, Collections: true },
        onsave: () => {},
      },
    })

    await view.rerender({
      info: info({
        MovieFiles: [{ ID: 1, Path: '/old/movie.mkv', Name: 'Movie' }],
        Collections: [{ ID: 2, Path: '/old/collection' }],
      }),
      instance,
      updating: false,
      open: { MovieFiles: true, Collections: true },
      onsave: () => {},
    })

    expect(screen.getByRole('button', { name: /Collections/ })).toBeInTheDocument()
    expect(screen.getByText('/old/collection')).toBeInTheDocument()
  })

  it('gives each table paginator unique control ids', () => {
    render(InvalidPaths, {
      props: {
        info: info({
          MovieFiles: [{ ID: 1, Path: '/old/movie.mkv', Name: 'Movie' }],
          Collections: [{ ID: 2, Path: '/old/collection' }],
        }),
        instance,
        updating: false,
        open: { MovieFiles: true, Collections: true },
        onsave: () => {},
      },
    })

    const ids = [...document.querySelectorAll('.paginate [id]')].map(el => el.id)
    expect(ids.length).toBeGreaterThan(0)
    expect(new Set(ids).size).toBe(ids.length)
  })
})
