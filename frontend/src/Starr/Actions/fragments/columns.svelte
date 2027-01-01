<script lang="ts">
  import {
    ButtonDropdown,
    DropdownItem,
    DropdownMenu,
    DropdownToggle,
    Input,
  } from '@sveltestrap/sveltestrap'
  import { _ } from '/src/libs/Translate.svelte'
  import { untrack } from 'svelte'
  import { loadColumns, saveColumns, type ColumnOption } from '../columns'

  let {
    tab,
    options,
    visible = $bindable(),
  }: { tab: string; options: ColumnOption[]; visible: Record<string, boolean> } = $props()

  let open = $state(false)

  $effect(() => {
    const next = loadColumns(tab, options)
    untrack(() => {
      visible = next
    })
  })

  function toggle(id: string, locked = false) {
    if (locked) return
    visible = { ...visible, [id]: !visible[id] }
    saveColumns(tab, visible)
  }
</script>

<ButtonDropdown bind:isOpen={open} class="mb-2">
  <DropdownToggle caret color="secondary" size="sm">
    {$_('instances.Columns')}
  </DropdownToggle>
  <DropdownMenu>
    {#each options as option (option.id)}
      <DropdownItem toggle={false}>
        <label class="mb-0">
          <Input
            type="checkbox"
            checked={visible[option.id]}
            disabled={option.locked}
            onchange={() => toggle(option.id, option.locked)} />
          {option.label}
        </label>
      </DropdownItem>
    {/each}
  </DropdownMenu>
</ButtonDropdown>
