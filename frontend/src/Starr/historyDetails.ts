export type HistoryDetail = { label: string; value: string; href?: string }

export function historyDetails(list: any): HistoryDetail[] {
  const data = list?.data ?? {}
  const rows: HistoryDetail[] = []

  add(rows, 'words.Quality', list?.quality?.quality?.name)
  add(rows, 'words.Indexer', data.indexer, data.nzbInfoUrl)
  add(rows, 'words.Protocol', protocolName(data.protocol))
  add(rows, 'words.DownloadClient', data.downloadClientName || data.downloadClient)
  add(rows, 'words.Size', formatSize(data.size))
  add(rows, 'words.ReleaseGroup', data.releaseGroup)
  add(rows, 'words.Languages', languageNames(list))
  add(rows, 'instances.CustomFormats', formatNames(list?.customFormats))
  add(rows, 'words.Message', data.message || data.statusMessages)
  add(rows, 'words.Reason', data.reason)
  add(rows, 'words.ImportedPath', data.importedPath)
  add(rows, 'words.DroppedPath', data.droppedPath)
  add(rows, 'words.DownloadID', list?.downloadId || data.torrentInfoHash)

  return rows
}

function add(rows: HistoryDetail[], label: string, value: unknown, href?: string) {
  const text = clean(value)
  if (!text) return
  rows.push(href ? { label, value: text, href } : { label, value: text })
}

function clean(value: unknown): string {
  if (value == undefined || value == null) return ''
  const text = String(value).trim()
  if (!text || text == 'null') return ''
  return text
}

function protocolName(value: unknown): string {
  const text = clean(value)
  if (text == '1') return 'Usenet'
  if (text == '2') return 'Torrent'
  return text
}

function formatSize(value: unknown): string {
  const text = clean(value)
  const size = Number(text)
  if (!text || Number.isNaN(size) || size <= 0) return text

  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let amount = size
  let unit = 0
  while (amount >= 1024 && unit < units.length - 1) {
    amount /= 1024
    unit++
  }

  const digits = amount >= 10 || unit == 0 ? 0 : 1
  return amount.toFixed(digits) + ' ' + units[unit]
}

function languageNames(list: any): string {
  if (Array.isArray(list?.languages)) {
    return list.languages
      .map((item: any) => item?.name)
      .filter(Boolean)
      .join(', ')
  }

  return clean(list?.language?.name)
}

function formatNames(formats: any): string {
  if (!Array.isArray(formats)) return ''
  return formats
    .map((item: any) => item?.name)
    .filter(Boolean)
    .join(', ')
}
