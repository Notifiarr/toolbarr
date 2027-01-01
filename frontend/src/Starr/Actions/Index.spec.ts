import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { conf } from '/src/libs/config'
import Index from './Index.svelte'

type Deferred<T> = {
  promise: Promise<T>
  resolve: (value: T) => void
  reject: (reason?: unknown) => void
}

function deferred<T>(): Deferred<T> {
  let resolve!: (value: T) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

const instance = {
  App: 'Radarr' as const,
  Name: 'Radarr',
  URL: 'http://127.0.0.1:7878',
  User: '',
  Pass: '',
  Key: 'test-key',
  DBPath: '',
  SSL: false,
  Form: false,
  Timeout: 5,
}

const indexer = {
  id: 1,
  name: 'Indexer One',
  implementation: 'Newznab',
  protocol: 'usenet',
  enableRss: true,
  enableInteractiveSearch: true,
  enableAutomaticSearch: false,
  priority: 25,
  fields: [],
}

const downloadClient = {
  id: 2,
  name: 'Client One',
  implementation: 'QBittorrent',
  protocol: 'torrent',
  removeCompletedDownloads: true,
  removeFailedDownloads: false,
  priority: 1,
  fields: [],
}

const customFormats = [
  {
    id: 1,
    name: 'My Format',
    includeCustomFormatWhenRenaming: false,
    specifications: [],
  },
]

const systemStatus = { appName: 'Radarr', instanceName: 'Radarr', version: '5.0.0' }

const media = {
  id: 1,
  enableMediaInfo: true,
  recycleBinCleanupDays: 7,
  recycleBin: '',
  downloadPropersAndRepacks: 'preferAndUpgrade',
}

const naming = {
  id: 1,
  renameMovies: true,
  replaceIllegalCharacters: false,
  colonReplacementFormat: 'delete',
  standardMovieFormat: '{Movie Title}',
  movieFolderFormat: '{Movie Title}',
}

const blockLists = {
  records: [
    { id: 9, movieTitle: 'Blocked Movie', movie: { title: 'Blocked Movie', year: 2020 } },
  ],
  totalRecords: 1,
  pageSize: 10,
}

function tabLink(name: string) {
  return screen.getByRole('link', { name })
}

describe('Actions tool switching', () => {
  const api = {
    Indexers: vi.fn(),
    Downloaders: vi.fn(),
    BlockList: vi.fn(),
    QualityProfiles: vi.fn(),
    MetadataProfiles: vi.fn(),
    ImportLists: vi.fn(),
    UpdateRadarrIndexer: vi.fn(),
    DeleteIndexer: vi.fn(),
    GetNaming: vi.fn(),
    UpdateNaming: vi.fn(),
    ImportNaming: vi.fn(),
    GetMediaManagement: vi.fn(),
    UpdateMediaManagement: vi.fn(),
    SystemStatus: vi.fn(),
    CustomFormats: vi.fn(),
    CustomFormatSchema: vi.fn(),
    ParseRelease: vi.fn(),
  }

  beforeEach(() => {
    conf.set({
      Dark: false,
      DevMode: false,
      Lang: 'en',
      Instances: { Radarr: [instance] },
      Hide: {},
      Instance: { Radarr: 0 },
    })

    api.Indexers.mockReset().mockResolvedValue([indexer])
    api.Downloaders.mockReset().mockResolvedValue([downloadClient])
    api.BlockList.mockReset().mockResolvedValue(blockLists)
    api.QualityProfiles.mockReset().mockResolvedValue([])
    api.MetadataProfiles.mockReset().mockResolvedValue([])
    api.ImportLists.mockReset().mockResolvedValue([])
    api.UpdateRadarrIndexer.mockReset().mockImplementation(async (_instance, item) => ({
      Msg: 'saved',
      Data: item,
    }))
    api.DeleteIndexer.mockReset().mockResolvedValue('deleted')
    api.GetNaming.mockReset().mockResolvedValue(naming)
    api.UpdateNaming.mockReset().mockImplementation(async (_instance, item) => ({
      Msg: 'saved',
      Data: item,
    }))
    api.ImportNaming.mockReset().mockResolvedValue({
      Msg: 'Loaded Naming',
      Data: { renameMovies: false },
    })
    api.GetMediaManagement.mockReset().mockResolvedValue(media)
    api.UpdateMediaManagement.mockReset().mockImplementation(async (_instance, item) => ({
      Msg: 'saved',
      Data: item,
    }))
    api.SystemStatus.mockReset().mockResolvedValue(systemStatus)
    api.CustomFormats.mockReset().mockResolvedValue(customFormats)
    api.CustomFormatSchema.mockReset().mockResolvedValue([])
    api.ParseRelease.mockReset().mockResolvedValue({ customFormats: [] })

    ;(window as any).go.starrs = { Starrs: api }
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  async function renderActions() {
    render(Index, { props: { starrApp: 'Radarr', hidden: false } })
    await waitFor(() => {
      expect(tabLink('Indexers')).toBeInTheDocument()
    })
  }

  it('loads the starting tool', async () => {
    await renderActions()
    expect(await screen.findByText('Indexer One')).toBeInTheDocument()
    expect(tabLink('Indexers')).toHaveClass('active')
  })

  it('switches tools while a load is still in flight', async () => {
    const indexers = deferred<(typeof indexer)[]>()
    api.Indexers.mockReturnValue(indexers.promise)

    await renderActions()
    expect(screen.getByText('Loading ...')).toBeInTheDocument()

    await fireEvent.click(tabLink('Download Clients'))

    expect(await screen.findByText('Client One')).toBeInTheDocument()
    expect(tabLink('Download Clients')).toHaveClass('active')
    expect(screen.queryByText('Indexer One')).not.toBeInTheDocument()

    indexers.resolve([indexer])
    await waitFor(() => {
      expect(screen.getByText('Client One')).toBeInTheDocument()
    })
    expect(screen.queryByText('Indexer One')).not.toBeInTheDocument()
  })

  it('ignores a late load after switching tools', async () => {
    const indexers = deferred<(typeof indexer)[]>()
    const downloaders = deferred<(typeof downloadClient)[]>()
    api.Indexers.mockReturnValue(indexers.promise)
    api.Downloaders.mockReturnValue(downloaders.promise)

    await renderActions()
    await fireEvent.click(tabLink('Download Clients'))
    expect(screen.getByText('Loading ...')).toBeInTheDocument()

    indexers.resolve([indexer])
    downloaders.resolve([downloadClient])

    expect(await screen.findByText('Client One')).toBeInTheDocument()
    expect(screen.queryByText('Indexer One')).not.toBeInTheDocument()
    expect(tabLink('Download Clients')).toHaveClass('active')
  })

  it('blocks tool switches while a save is running', async () => {
    const save = deferred<{ Msg: string; Data: typeof indexer }>()
    api.UpdateRadarrIndexer.mockReturnValue(save.promise)

    await renderActions()
    expect(await screen.findByText('Indexer One')).toBeInTheDocument()

    const rss = within(screen.getByRole('table')).getAllByRole('checkbox')[1]
    await fireEvent.click(rss)
    expect(await screen.findByText('Unsaved Changes!')).toBeInTheDocument()

    await fireEvent.click(screen.getByRole('button', { name: 'Test and Save' }))
    await waitFor(() => {
      expect(api.UpdateRadarrIndexer).toHaveBeenCalled()
    })

    await fireEvent.click(tabLink('Download Clients'))
    expect(screen.getByText('Indexer One')).toBeInTheDocument()
    expect(screen.queryByText('Client One')).not.toBeInTheDocument()
    expect(tabLink('Indexers')).toHaveClass('active')

    expect(screen.getByRole('combobox', { name: 'Instance' })).toBeDisabled()

    save.resolve({ Msg: 'saved', Data: { ...indexer, enableRss: false } })
    await waitFor(() => {
      expect(screen.queryByText('Unsaved Changes!')).not.toBeInTheDocument()
    })
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Import File' })).toBeInTheDocument()
    })
    expect(screen.getByRole('combobox', { name: 'Instance' })).toBeEnabled()

    await fireEvent.click(tabLink('Download Clients'))
    expect(await screen.findByText('Client One')).toBeInTheDocument()
  })

  it('blocks tool switches while a delete is running', async () => {
    const remove = deferred<string>()
    api.DeleteIndexer.mockReturnValue(remove.promise)

    await renderActions()
    expect(await screen.findByText('Indexer One')).toBeInTheDocument()

    await fireEvent.click(within(screen.getByRole('table')).getAllByRole('checkbox')[0])
    expect(
      await screen.findByRole('button', { name: 'Delete 1 Selected' }),
    ).toBeInTheDocument()
    await fireEvent.click(screen.getByRole('button', { name: 'Delete 1 Selected' }))
    await waitFor(() => {
      expect(api.DeleteIndexer).toHaveBeenCalled()
    })

    await fireEvent.click(tabLink('Download Clients'))
    expect(screen.getByText('Indexer One')).toBeInTheDocument()
    expect(tabLink('Indexers')).toHaveClass('active')

    remove.resolve('deleted')
    await waitFor(() => {
      expect(
        screen.queryByRole('button', { name: 'Delete 1 Selected' }),
      ).not.toBeInTheDocument()
    })

    await fireEvent.click(tabLink('Download Clients'))
    expect(await screen.findByText('Client One')).toBeInTheDocument()
  })

  it('switches tools while a paginated load is still in flight', async () => {
    const pages = deferred<typeof blockLists>()
    api.BlockList.mockReturnValue(pages.promise)

    await renderActions()
    expect(await screen.findByText('Indexer One')).toBeInTheDocument()

    await fireEvent.click(tabLink('Block Lists'))
    expect(screen.getByText('Loading ...')).toBeInTheDocument()

    await fireEvent.click(tabLink('Download Clients'))
    expect(await screen.findByText('Client One')).toBeInTheDocument()

    pages.resolve(blockLists)
    await waitFor(() => {
      expect(screen.getByText('Client One')).toBeInTheDocument()
    })
    expect(screen.queryByText('Blocked Movie')).not.toBeInTheDocument()
  })

  it('switches away while Naming is still loading', async () => {
    const namingLoad = deferred<typeof naming>()
    api.GetNaming.mockReturnValue(namingLoad.promise)

    await renderActions()
    expect(await screen.findByText('Indexer One')).toBeInTheDocument()

    await fireEvent.click(tabLink('Naming'))
    expect(screen.getByText('Loading ...')).toBeInTheDocument()

    await fireEvent.click(tabLink('Download Clients'))
    expect(await screen.findByText('Client One')).toBeInTheDocument()

    namingLoad.resolve(naming)
    await waitFor(() => {
      expect(screen.getByText('Client One')).toBeInTheDocument()
    })
    expect(screen.queryByText('Rename Movies')).not.toBeInTheDocument()
  })

  it('blocks tool switches while Naming is saving', async () => {
    const save = deferred<{ Msg: string; Data: typeof naming }>()
    api.UpdateNaming.mockReturnValue(save.promise)

    await renderActions()
    expect(await screen.findByText('Indexer One')).toBeInTheDocument()

    await fireEvent.click(tabLink('Naming'))
    expect(await screen.findByText('Rename Movies')).toBeInTheDocument()

    const rename = screen.getByRole('combobox', { name: 'Rename Movies' })
    await fireEvent.change(rename, { target: { value: 'false' } })
    await fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => {
      expect(api.UpdateNaming).toHaveBeenCalled()
    })

    expect(screen.getByRole('combobox', { name: 'Instance' })).toBeDisabled()
    await fireEvent.click(tabLink('Indexers'))
    expect(screen.getByText('Rename Movies')).toBeInTheDocument()
    expect(screen.queryByText('Indexer One')).not.toBeInTheDocument()
    expect(tabLink('Naming')).toHaveClass('active')

    save.resolve({ Msg: 'saved', Data: { ...naming, renameMovies: false } })
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
    })
    expect(screen.getByRole('combobox', { name: 'Instance' })).toBeEnabled()

    await fireEvent.click(tabLink('Indexers'))
    expect(await screen.findByText('Indexer One')).toBeInTheDocument()
  })

  it('blocks tool switches while Media Management is saving', async () => {
    const save = deferred<{ Msg: string; Data: typeof media }>()
    api.UpdateMediaManagement.mockReturnValue(save.promise)

    await renderActions()
    expect(await screen.findByText('Indexer One')).toBeInTheDocument()

    await fireEvent.click(tabLink('Media Management'))
    expect(await screen.findByText('Analyze Video Files')).toBeInTheDocument()

    const analyze = screen.getByRole('combobox', { name: 'Analyze Video Files' })
    await fireEvent.change(analyze, { target: { value: 'false' } })
    await fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => {
      expect(api.UpdateMediaManagement).toHaveBeenCalled()
    })

    expect(screen.getByRole('combobox', { name: 'Instance' })).toBeDisabled()
    await fireEvent.click(tabLink('Indexers'))
    expect(screen.getByText('Analyze Video Files')).toBeInTheDocument()
    expect(screen.queryByText('Indexer One')).not.toBeInTheDocument()
    expect(tabLink('Media Management')).toHaveClass('active')

    save.resolve({ Msg: 'saved', Data: { ...media, enableMediaInfo: false } })
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
    })

    await fireEvent.click(tabLink('Indexers'))
    expect(await screen.findByText('Indexer One')).toBeInTheDocument()
  })

  it('switches away while System Status is still loading', async () => {
    const statusLoad = deferred<typeof systemStatus>()
    api.SystemStatus.mockReturnValue(statusLoad.promise)

    await renderActions()
    expect(await screen.findByText('Indexer One')).toBeInTheDocument()

    await fireEvent.click(tabLink('System Status'))
    expect(screen.getByText('Loading ...')).toBeInTheDocument()

    await fireEvent.click(tabLink('Download Clients'))
    expect(await screen.findByText('Client One')).toBeInTheDocument()

    statusLoad.resolve(systemStatus)
    await waitFor(() => {
      expect(screen.getByText('Client One')).toBeInTheDocument()
    })
    expect(screen.queryByText('5.0.0')).not.toBeInTheDocument()
  })

  it('switches away while Custom Formats is still loading', async () => {
    const formatsLoad = deferred<typeof customFormats>()
    api.CustomFormats.mockReturnValue(formatsLoad.promise)

    await renderActions()
    expect(await screen.findByText('Indexer One')).toBeInTheDocument()

    await fireEvent.click(tabLink('Custom Formats'))
    expect(screen.getByText('Loading ...')).toBeInTheDocument()

    await fireEvent.click(tabLink('Download Clients'))
    expect(await screen.findByText('Client One')).toBeInTheDocument()

    formatsLoad.resolve(customFormats)
    await waitFor(() => {
      expect(screen.getByText('Client One')).toBeInTheDocument()
    })
    expect(screen.queryByText('My Format')).not.toBeInTheDocument()
  })

  it('blocks tool switches while Custom Formats is parsing a release', async () => {
    const parse = deferred<{ customFormats: [] }>()
    api.ParseRelease.mockReturnValue(parse.promise)

    await renderActions()
    expect(await screen.findByText('Indexer One')).toBeInTheDocument()

    await fireEvent.click(tabLink('Custom Formats'))
    expect(await screen.findByText('My Format')).toBeInTheDocument()

    await fireEvent.input(
      screen.getByPlaceholderText('Movie.Title.2020.2160p.BluRay.x265-GROUP'),
      { target: { value: 'Movie.Title.2020.1080p.BluRay-GROUP' } },
    )
    await fireEvent.click(screen.getByRole('button', { name: 'Test' }))
    await waitFor(() => {
      expect(api.ParseRelease).toHaveBeenCalled()
    })

    expect(screen.getByRole('combobox', { name: 'Instance' })).toBeDisabled()
    await fireEvent.click(tabLink('Indexers'))
    expect(screen.getByText('My Format')).toBeInTheDocument()
    expect(screen.queryByText('Indexer One')).not.toBeInTheDocument()
    expect(tabLink('Custom Formats')).toHaveClass('active')

    parse.resolve({ customFormats: [] })
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Test' })).toBeEnabled()
    })

    await fireEvent.click(tabLink('Indexers'))
    expect(await screen.findByText('Indexer One')).toBeInTheDocument()
  })

  it('keeps the instance selector available while a load is in flight', async () => {
    const indexers = deferred<(typeof indexer)[]>()
    api.Indexers.mockReturnValue(indexers.promise)

    await renderActions()
    expect(screen.getByRole('combobox', { name: 'Instance' })).toBeEnabled()

    indexers.resolve([indexer])
    expect(await screen.findByText('Indexer One')).toBeInTheDocument()
  })

  it('keeps omitted Naming fields when importing a partial backup', async () => {
    await renderActions()
    expect(await screen.findByText('Indexer One')).toBeInTheDocument()

    await fireEvent.click(tabLink('Naming'))
    expect(await screen.findAllByDisplayValue('{Movie Title}')).toHaveLength(2)

    await fireEvent.click(screen.getByRole('button', { name: 'Import File' }))
    await waitFor(() => {
      expect(api.ImportNaming).toHaveBeenCalled()
    })

    expect(screen.getAllByDisplayValue('{Movie Title}')).toHaveLength(2)
    expect(screen.getByRole('combobox', { name: 'Rename Movies' })).toHaveValue('false')
    expect(screen.getByRole('button', { name: 'Save' })).toBeEnabled()
  })
})
