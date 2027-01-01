<script lang="ts">
  import { getContext, untrack } from 'svelte'
  import { columnShown, loadColumns, saveColumns, type ColumnOption } from '../columns'
  import ColumnsMenu from './columnsMenu.svelte'
  import type { ColumnsHost } from '../columnsHost'

  let {
    tab,
    options,
    visible = $bindable(),
  }: { tab: string; options: ColumnOption[]; visible: Record<string, boolean> } = $props()

  const host = getContext<ColumnsHost | undefined>('columnsHost')

  $effect(() => {
    const next = loadColumns(tab, options)
    untrack(() => {
      visible = next
    })
  })

  function toggle(id: string) {
    const option = options.find(item => item.id == id)
    if (option?.locked) return
    visible = { ...visible, [id]: !columnShown(visible, id) }
    saveColumns(tab, visible)
  }

  $effect(() => {
    if (!host) return
    const currentTab = tab
    const currentOptions = options
    const currentVisible = visible
    untrack(() => {
      host.tab = currentTab
      host.options = currentOptions
      host.visible = currentVisible
      host.toggle = toggle
    })
    return () => {
      untrack(() => {
        if (host.tab == currentTab) {
          host.tab = ''
          host.options = []
          host.visible = {}
          host.toggle = () => {}
        }
      })
    }
  })
</script>

{#if !host}
  <ColumnsMenu {options} {visible} ontoggle={toggle} />
{/if}
