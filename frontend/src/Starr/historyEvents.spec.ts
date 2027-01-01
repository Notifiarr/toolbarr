import { describe, expect, it } from 'vitest'
import { historyEventColor, historyEventIcon, historyEventKey } from './historyEvents'
import {
  faBan,
  faCircleQuestion,
  faDownload,
  faFileImport,
  faTrash,
} from '@fortawesome/free-solid-svg-icons'

describe('history event icons', () => {
  it('reuses icons for matching event kinds across apps', () => {
    expect(historyEventIcon('grabbed')).toBe(faDownload)
    expect(historyEventIcon('releaseGrabbed')).toBe(faDownload)
    expect(historyEventIcon('downloadFolderImported')).toBe(faFileImport)
    expect(historyEventIcon('trackFileImported')).toBe(faFileImport)
    expect(historyEventIcon('movieFileDeleted')).toBe(faTrash)
    expect(historyEventIcon('downloadIgnored')).toBe(faBan)
  })

  it('falls back to a question icon for unknown events', () => {
    expect(historyEventIcon('somethingNew')).toBe(faCircleQuestion)
    expect(historyEventIcon(undefined)).toBe(faCircleQuestion)
  })

  it('colors grabbed, failed, and imported events', () => {
    expect(historyEventColor('grabbed')).toBe('text-warning')
    expect(historyEventColor('downloadFailed')).toBe('text-danger')
    expect(historyEventColor('movieFileDeleted')).toBe('text-danger')
    expect(historyEventColor('downloadFolderImported')).toBe('text-success')
    expect(historyEventColor('trackFileImported')).toBe('text-success')
    expect(historyEventColor('downloadIgnored')).toBe('')
  })

  it('maps known event types to translation keys', () => {
    expect(historyEventKey('grabbed')).toBe('instances.historyEvent.grabbed')
    expect(historyEventKey('downloadFolderImported')).toBe(
      'instances.historyEvent.downloadFolderImported',
    )
    expect(historyEventKey('somethingNew')).toBe('')
  })
})
