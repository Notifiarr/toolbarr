<script lang="ts">
  import type { Tab } from './fragments/tabs.svelte'
  import { _ } from '/src/libs/Translate.svelte'
  import Footer from './fragments/footer.svelte'
  import SelectAll from './fragments/selectAllHeader.svelte'
  import SelectRow from './fragments/selectAllRow.svelte'
  import { Badge, Table } from '@sveltestrap/sveltestrap'
  import type { Instance } from '/src/libs/config'
  let {
    tab = $bindable(),
    info = $bindable(),
    instance = $bindable(),
    updating = $bindable(),
    selected = $bindable({}),
    str = $bindable(''),
    form = $bindable(undefined),
  } = $props()

  let all = $state(false)
  str = JSON.stringify(info)
  const parsedForm = JSON.parse(str)
  let reactiveForm = $state(parsedForm)
  form = reactiveForm
</script>

<Table bordered>
  <tr>
    <SelectAll bind:all bind:selected bind:updating icon="check2-all" />
    <th>{$_('words.Name')}</th>
    <th>{$_('instances.IncludeCFWhenRenaming')}</th>
    <th>{$_('instances.Specifications')}</th>
  </tr>
  {#each info as format, idx (format.id)}
    {#if format}
      <SelectRow {updating} bind:selected id={info[idx].id}>
        <td>{format.name}</td>
        <td>
          <Badge color={format.includeCustomFormatWhenRenaming ? 'success' : 'secondary'}>
            {format.includeCustomFormatWhenRenaming ? $_('words.Yes') : $_('words.No')}
          </Badge>
        </td>
        <td>{format.specifications ? format.specifications.length : 0}</td>
      </SelectRow>
    {/if}
  {/each}
</Table>

{#if tab}
  <Footer
    noForce
    {instance}
    {tab}
    bind:selected
    bind:updating
    bind:info
    bind:form
    bind:str />
{/if}
