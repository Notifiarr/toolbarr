<script lang="ts">
  import type { Tab } from './fragments/tabs.svelte'
  import { _ } from '/src/libs/Translate.svelte'
  import Footer from './fragments/footer.svelte'
  import ModalInput from './fragments/modalInput.svelte'
  import Dropdown from './fragments/dropdown.svelte'
  import ConfigModal from './fragments/configModal.svelte'
  import TDInput from './fragments/tableInput.svelte'
  import FieldInput from './fragments/fieldInput.svelte'
  import SelectAll from './fragments/selectAllHeader.svelte'
  import SelectRow from './fragments/selectAllRow.svelte'
  import Columns from './fragments/columns.svelte'
  import { columnShown, type ColumnOption } from './columns'
  import { fixFieldValues } from './methods'
  import { Table, Tooltip, Icon } from '@sveltestrap/sveltestrap'
  import type { Instance } from '/src/libs/config'
  let {
    tab = $bindable(),
    info = $bindable(),
    instance = $bindable(),
    updating = $bindable(),
    mutating = $bindable(false),
    footer = true,
    selected = $bindable({}),
    str = $bindable(''),
    form = $bindable(undefined),
  } = $props()

  let isOpen: { [key: number]: boolean } = $state({})
  let all = $state(false)
  str = fixFieldValues(info)
  const parsedForm = JSON.parse(str)
  let reactiveForm = $state(parsedForm)
  form = reactiveForm
  let starrApp = $derived(instance.App)
  const columnOptions: ColumnOption[] = [
    { id: 'type', label: 'Type' },
    { id: 'name', label: 'Name', locked: true },
    { id: 'enableRss', label: 'RSS' },
    { id: 'enableInteractiveSearch', label: 'Interactive Search' },
    { id: 'enableAutomaticSearch', label: 'Automatic Search' },
  ]
  let visible: Record<string, boolean> = $state({})
</script>

{#if footer}
  <Columns tab="Indexers" options={columnOptions} bind:visible />
{/if}

<Table bordered>
  <tr>
    <SelectAll bind:all bind:selected bind:updating icon="check2-all" />
    {#if columnShown(visible, 'type')}
      <th class="d-none d-sm-table-cell">
        <Tooltip target="indexer{starrApp}Type">{$_('words.Protocol')}</Tooltip>
        <span id="indexer{starrApp}Type">
          {$_('words.Type')}
          <Icon class="small text-info" name="box-arrow-up-right" />
        </span>
      </th>
    {/if}
    <th>{$_('words.Name')}</th>
    {#if columnShown(visible, 'enableRss')}
      <th><Dropdown bind:form {updating} {starrApp} field="enableRss" /></th>
    {/if}
    {#if columnShown(visible, 'enableInteractiveSearch')}
      <th>
        <Dropdown bind:form {updating} {starrApp} field="enableInteractiveSearch" />
      </th>
    {/if}
    {#if columnShown(visible, 'enableAutomaticSearch')}
      <th><Dropdown bind:form {updating} {starrApp} field="enableAutomaticSearch" /></th>
    {/if}
  </tr>

  {#each info as indexer, idx}
    {#if indexer}
      <!-- When deleting an indexer, this protects an error condition. -->
      {const loopid = $derived(tab ? indexer.id : idx)}
      <SelectRow
        {updating}
        bind:selected
        id={loopid}
        item={indexer}
        showType={columnShown(visible, 'type')}>
        <td
          class={JSON.stringify(form[idx]) != JSON.stringify(info[idx])
            ? 'border-warning'
            : ''}>
          <a
            href="/"
            style="padding-left:0"
            onclick={e => {
              e.preventDefault()
              isOpen[idx] = !updating
            }}>
            {indexer.name}
          </a>
          <ConfigModal
            {info}
            {form}
            {idx}
            {str}
            id={loopid}
            name={indexer.implementation}
            bind:isOpen={isOpen[idx]}
            disabled={starrApp == 'Prowlarr' ? $_('instances.ProwlarrNotSupported') : ''}>
            <ModalInput
              {info}
              bind:form
              {idx}
              field="name"
              name="words.Name"
              type="text" />
            <ModalInput
              {info}
              bind:form
              {idx}
              field="priority"
              name="words.Priority"
              type="number" />
            {#each info[idx].fields as item, itemIdx}
              <FieldInput {item} {itemIdx} {info} {idx} bind:form />
            {/each}
          </ConfigModal>
        </td>
        {#if columnShown(visible, 'enableRss')}
          <TDInput {idx} {info} {updating} bind:form field="enableRss" type="switch" />
        {/if}
        {#if columnShown(visible, 'enableInteractiveSearch')}
          <TDInput
            {idx}
            {info}
            {updating}
            bind:form
            field="enableInteractiveSearch"
            type="switch" />
        {/if}
        {#if columnShown(visible, 'enableAutomaticSearch')}
          <TDInput
            {idx}
            {info}
            {updating}
            bind:form
            field="enableAutomaticSearch"
            type="switch" />
        {/if}
      </SelectRow>
    {/if}<!-- /if (indexer) -->
  {/each}<!-- /each info as indexer, idx -->
</Table>

{#if instance.App == 'Prowlarr'}
  {$_('instances.ProwlarrNotSupported')}
{:else if tab}
  <Footer
    {instance}
    {tab}
    bind:selected
    bind:updating
    bind:mutating
    bind:info
    bind:form
    bind:str
    importable />
{/if}<!-- /if (instance.App) -->
