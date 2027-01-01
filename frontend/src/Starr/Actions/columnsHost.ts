import type { ColumnOption } from './columns'

export type ColumnsHost = {
  tab: string
  options: ColumnOption[]
  visible: Record<string, boolean>
  toggle: (id: string) => void
}
