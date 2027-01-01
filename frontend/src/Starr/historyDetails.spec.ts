import { describe, expect, it } from 'vitest'
import { historyDetails } from './historyDetails'

describe('history details', () => {
  it('keeps useful grab fields and formats size', () => {
    expect(
      historyDetails({
        quality: { quality: { name: 'WEBDL-1080p' } },
        downloadId: 'abc',
        languages: [{ name: 'English' }],
        customFormats: [{ name: 'Surround' }],
        data: {
          indexer: 'NZBgeek',
          nzbInfoUrl: 'https://example.test/nzb',
          protocol: '1',
          downloadClient: 'SABnzbd',
          size: '1536',
          releaseGroup: 'GROUP',
        },
      }),
    ).toEqual([
      { label: 'words.Quality', value: 'WEBDL-1080p' },
      { label: 'words.Indexer', value: 'NZBgeek', href: 'https://example.test/nzb' },
      { label: 'words.Protocol', value: 'Usenet' },
      { label: 'words.DownloadClient', value: 'SABnzbd' },
      { label: 'words.Size', value: '1.5 KB' },
      { label: 'words.ReleaseGroup', value: 'GROUP' },
      { label: 'words.Languages', value: 'English' },
      { label: 'instances.CustomFormats', value: 'Surround' },
      { label: 'words.DownloadID', value: 'abc' },
    ])
  })

  it('reads Prowlarr query fields regardless of key case', () => {
    expect(
      historyDetails({
        data: {
          Query: 'ubuntu',
          GrabTitle: 'Ubuntu.ISO',
          InfoUrl: 'https://example.test',
        },
      }),
    ).toEqual([{ label: 'words.Query', value: 'ubuntu' }])
  })

  it('skips empty import fields', () => {
    expect(
      historyDetails({
        data: { importedPath: '/media/movie.mkv', droppedPath: '', message: null },
      }),
    ).toEqual([{ label: 'words.ImportedPath', value: '/media/movie.mkv' }])
  })
})
