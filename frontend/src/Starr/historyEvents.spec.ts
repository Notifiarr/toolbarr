import { describe, expect, it } from 'vitest'
import { historyEventIcon } from './historyEvents'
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
})
