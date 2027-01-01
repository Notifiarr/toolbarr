export type ColumnOption = { id: string; label: string; locked?: boolean }

const storagePrefix = 'toolbarr.columns.'

export function defaultColumns(options: ColumnOption[]): Record<string, boolean> {
  const visible: Record<string, boolean> = {}
  for (const option of options) visible[option.id] = true
  return visible
}

export function loadColumns(
  tab: string,
  options: ColumnOption[],
): Record<string, boolean> {
  const visible = defaultColumns(options)
  if (typeof localStorage == 'undefined') return visible

  try {
    const raw = localStorage.getItem(storagePrefix + tab)
    if (!raw) return visible
    const saved = JSON.parse(raw) as Record<string, boolean>
    for (const option of options) {
      if (option.locked) {
        visible[option.id] = true
        continue
      }
      if (typeof saved[option.id] == 'boolean') visible[option.id] = saved[option.id]
    }
  } catch {
    return defaultColumns(options)
  }

  return visible
}

export function saveColumns(tab: string, visible: Record<string, boolean>) {
  if (typeof localStorage == 'undefined') return

  let saved: Record<string, boolean> = {}
  try {
    const raw = localStorage.getItem(storagePrefix + tab)
    if (raw) saved = JSON.parse(raw) as Record<string, boolean>
    localStorage.setItem(storagePrefix + tab, JSON.stringify({ ...saved, ...visible }))
  } catch {
    // Keep the in-memory choice when storage is unavailable or full.
  }
}

export function columnShown(
  visible: Record<string, boolean> | undefined,
  id: string,
): boolean {
  return visible?.[id] != false
}
