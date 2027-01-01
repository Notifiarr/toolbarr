<script lang="ts">
  import { ButtonDropdown, DropdownMenu, DropdownToggle } from '@sveltestrap/sveltestrap'
  import { _ } from '/src/libs/Translate.svelte'
  import { conf } from '/src/libs/config'
  import Fa from 'svelte-fa'
  import { faBars, faCheck } from '@fortawesome/free-solid-svg-icons'
  import { columnShown, type ColumnOption } from '../columns'

  let {
    options,
    visible,
    ontoggle,
  }: {
    options: ColumnOption[]
    visible: Record<string, boolean>
    ontoggle: (id: string) => void
  } = $props()

  let open = $state(false)
</script>

<ButtonDropdown bind:isOpen={open} autoClose="outside" class="columns-picker">
  <DropdownToggle
    caret={false}
    color={$conf.Dark ? 'light' : 'secondary'}
    outline
    size="sm"
    aria-label={$_('instances.Columns')}
    title={$_('instances.Columns')}>
    <Fa icon={faBars} />
  </DropdownToggle>
  <DropdownMenu end class={$conf.Dark ? 'dropdown-menu-dark p-0' : 'p-0'}>
    <div class="dropdown-header">{$_('instances.Columns')}</div>
    <div class="list-group list-group-flush columns-list">
      {#each options as option (option.id)}
        <button
          type="button"
          class={[
            'list-group-item',
            'list-group-item-action',
            'columns-item',
            { active: columnShown(visible, option.id) },
          ]}
          disabled={option.locked}
          aria-pressed={columnShown(visible, option.id)}
          onclick={() => ontoggle(option.id)}>
          <span>{option.label}</span>
          {#if columnShown(visible, option.id)}
            <Fa icon={faCheck} />
          {/if}
        </button>
      {/each}
    </div>
  </DropdownMenu>
</ButtonDropdown>

<style>
  .columns-list {
    min-width: 14rem;
  }

  .columns-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    border-left: 0;
    border-right: 0;
    border-radius: 0;
  }

  .columns-item:last-child {
    border-bottom: 0;
  }
</style>
