<script lang="ts">
  import type { Instance } from '/src/libs/config'
  import type { Tab } from './fragments/tabs.svelte'
  import { _ } from '/src/libs/Translate.svelte'
  import Footer from './fragments/footer.svelte'
  import Dropdown from './fragments/dropdown.svelte'
  import TDInput from './fragments/tableInput.svelte'
  import ModalInput from './fragments/modalInput.svelte'
  import ConfigModal from './fragments/configModal.svelte'
  import FieldInput from './fragments/fieldInput.svelte'
  import SelectAll from './fragments/selectAllHeader.svelte'
  import SelectRow from './fragments/selectAllRow.svelte'
  import Columns from './fragments/columns.svelte'
  import { columnShown, type ColumnOption } from './columns'
  import { fixFieldValues } from './methods'
  import { Table, Tooltip, Icon } from '@sveltestrap/sveltestrap'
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

  let isOpen: any = $state({})
  let all: boolean = $state(false)
  str = fixFieldValues(info)
  const parsedForm = JSON.parse(str)
  let reactiveForm = $state(parsedForm)
  form = reactiveForm
  let starrApp = $derived(instance.App)
  let columnOptions: ColumnOption[] = $derived(
    starrApp == 'Readarr'
      ? [
          { id: 'type', label: 'Type' },
          { id: 'name', label: 'Name', locked: true },
          { id: 'enable', label: 'Enabled' },
          { id: 'priority', label: 'Priority' },
        ]
      : [
          { id: 'type', label: 'Type' },
          { id: 'name', label: 'Name', locked: true },
          { id: 'removeCompletedDownloads', label: 'Remove Completed' },
          { id: 'removeFailedDownloads', label: 'Remove Failed' },
          { id: 'priority', label: 'Priority' },
        ],
  )
  let visible: Record<string, boolean> = $state({})
</script>

{#if footer}
  <Columns tab="DownloadClients" options={columnOptions} bind:visible />
{/if}

<Table bordered>
  <tr>
    <SelectAll bind:all bind:selected bind:updating icon="check2-all" />
    {#if columnShown(visible, 'type')}
      <th class="d-none d-sm-table-cell">
        <Tooltip target="dc{starrApp}Type">{$_('words.Protocol')}</Tooltip>
        <span id="dc{instance.App}Type">
          {$_('words.Type')}
          <Icon class="small text-info" name="box-arrow-up-right" />
        </span>
      </th>
    {/if}
    <th>{$_('words.Name')}</th>
    {#if starrApp == 'Readarr'}
      {#if columnShown(visible, 'enable')}
        <th>
          <Dropdown
            bind:form
            {updating}
            {starrApp}
            field="enable"
            name="configvalues.Enabled" />
        </th>
      {/if}
    {:else}
      {#if columnShown(visible, 'removeCompletedDownloads')}
        <th>
          <Dropdown bind:form {updating} {starrApp} field="removeCompletedDownloads" />
        </th>
      {/if}
      {#if columnShown(visible, 'removeFailedDownloads')}
        <th>
          <Dropdown bind:form {updating} {starrApp} field="removeFailedDownloads" />
        </th>
      {/if}
    {/if}
    {#if columnShown(visible, 'priority')}
      <th><span>{$_('words.Priority')}</span></th>
    {/if}
  </tr>

  {#each info as client, idx}
    {#if client}
      <!-- When deleting a client, this protects an error condition. -->
      {const loopid = $derived(tab ? client.id : idx)}
      <ConfigModal
        {info}
        {form}
        {idx}
        {str}
        id={loopid}
        name={client.implementation}
        bind:isOpen={isOpen[idx]}
        disabled={starrApp == 'Prowlarr' ? $_('instances.ProwlarrNotSupported') : ''}>
        <ModalInput {info} bind:form {idx} field="name" name="words.Name" type="text" />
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

      <SelectRow
        {updating}
        bind:selected
        id={loopid}
        item={client}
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
            {client.name}
          </a>
        </td>
        {#if instance.App == 'Readarr'}
          {#if columnShown(visible, 'enable')}
            <TDInput {idx} {info} {updating} bind:form field="enable" type="switch" />
          {/if}
        {:else}
          {#if columnShown(visible, 'removeCompletedDownloads')}
            <TDInput
              {idx}
              {info}
              {updating}
              bind:form
              field="removeCompletedDownloads"
              type="switch" />
          {/if}
          {#if columnShown(visible, 'removeFailedDownloads')}
            <TDInput
              {idx}
              {info}
              {updating}
              bind:form
              field="removeFailedDownloads"
              type="switch" />
          {/if}
        {/if}
        {#if columnShown(visible, 'priority')}
          <TDInput {idx} {info} {updating} bind:form field="priority" type="range" />
        {/if}
      </SelectRow>
    {/if}<!-- /if (client) -->
  {/each}<!-- /each info as client, idx -->
</Table>

{#if instance.App == 'Prowlarr'}
  {$_('instances.ProwlarrNotSupported')}
{:else if tab}
  <Footer
    {instance}
    bind:selected
    {tab}
    bind:updating
    bind:mutating
    bind:info
    bind:form
    bind:str
    importable />
{/if}
