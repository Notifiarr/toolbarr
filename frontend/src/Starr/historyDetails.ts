export type HistoryDetail = { label: string; value: string; href?: string }

export function historyDataValue(data: any, key: string): string {
  if (!data || typeof data != 'object') return ''
  if (data[key] != undefined) return clean(data[key])

  const wanted = key.toLowerCase()
  for (const name of Object.keys(data)) {
    if (name.toLowerCase() == wanted) return clean(data[name])
  }

  return ''
}

export function historyDetails(list: any): HistoryDetail[] {
  const data = list?.data ?? {}
  const rows: HistoryDetail[] = []

  add(rows, 'words.Quality', list?.quality?.quality?.name)
  add(
    rows,
    'words.Indexer',
    historyDataValue(data, 'indexer'),
    historyDataValue(data, 'nzbInfoUrl') || historyDataValue(data, 'infoUrl'),
  )
  add(rows, 'words.Query', historyDataValue(data, 'query'))
  add(rows, 'words.Protocol', protocolName(historyDataValue(data, 'protocol')))
  add(
    rows,
    'words.DownloadClient',
    historyDataValue(data, 'downloadClientName') ||
      historyDataValue(data, 'downloadClient'),
  )
  add(rows, 'words.Size', formatSize(historyDataValue(data, 'size')))
  add(rows, 'words.ReleaseGroup', historyDataValue(data, 'releaseGroup'))
  add(rows, 'words.Languages', languageNames(list))
  add(rows, 'instances.CustomFormats', formatNames(list?.customFormats))
  add(
    rows,
    'words.Message',
    historyDataValue(data, 'message') || historyDataValue(data, 'statusMessages'),
  )
  add(rows, 'words.Reason', historyDataValue(data, 'reason'))
  add(rows, 'words.ImportedPath', historyDataValue(data, 'importedPath'))
  add(rows, 'words.DroppedPath', historyDataValue(data, 'droppedPath'))
  add(
    rows,
    'words.DownloadID',
    list?.downloadId || historyDataValue(data, 'torrentInfoHash'),
  )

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
