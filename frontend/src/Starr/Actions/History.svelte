<script lang="ts">
  import {
    Button,
    Input,
    InputGroup,
    InputGroupText,
    Table,
    Icon,
  } from '@sveltestrap/sveltestrap'
  import { _, date } from '/src/libs/Translate.svelte'
  import { toast } from '/src/libs/funcs'
  import SelectAll from './fragments/selectAllHeader.svelte'
  import SelectRow from './fragments/selectAllRow.svelte'
  import Footer from './fragments/footer.svelte'
  import { CleanupHistory } from '/wailsjs/go/starrs/Starrs'

  let {
    info = $bindable(),
    instance = $bindable(),
    tab = $bindable(),
    updating = $bindable(false),
    sortKey = $bindable(),
    sortDir = $bindable(),
    onupdate = undefined,
  } = $props()

  let caret = $derived(sortDir ? 'caret-up' : 'caret-down')
  let all = $state(false)
  let selected: { [key: string]: boolean } = $state({})
  const initialRecords = JSON.stringify(info?.records ?? [])
  let str: string = $state(initialRecords)
  let form: any = $state(JSON.parse(initialRecords))
  let days = $state(30)
  let keepOnDisk = $state(true)
  let hasDB = $derived(!!instance?.DBPath)

  function sort(e: any) {
    if (e.target && e.target.id == sortKey) sortDir = !sortDir
    sortKey = e.target.id
    onupdate?.(true)
  }

  async function cleanup(mode: string) {
    if (!hasDB) {
      toast('error', $_('instances.HistoryNeedsDB'))
      return
    }

    updating = true
    await CleanupHistory(instance, { mode, days: Number(days), keepOnDisk }).then(
      (msg: string) => {
        toast('success', msg)
        onupdate?.(true)
      },
      (err: string) => toast('error', err),
    )
    updating = false
  }
</script>

<p>{$_('instances.HistoryHelp')}</p>
{#if !hasDB}
  <p class="text-warning">{$_('instances.HistoryNeedsDB')}</p>
{/if}

<div class="mb-2">
  <Button
    size="sm"
    color="warning"
    disabled={updating || !hasDB}
    onclick={() => cleanup('keepLatest')}>
    {$_('instances.HistoryKeepLatest')}
  </Button>
  <Button
    size="sm"
    color="warning"
    disabled={updating || !hasDB}
    onclick={() => cleanup('ignored')}>
    {$_('instances.HistoryPurgeIgnored')}
  </Button>
  <InputGroup class="d-inline-flex w-auto ms-1">
    <InputGroupText>{$_('instances.HistoryOlderThan')}</InputGroupText>
    <Input type="number" min="1" bind:value={days} disabled={updating} />
    <Button
      color="warning"
      disabled={updating || !hasDB}
      onclick={() => cleanup('olderThan')}>
      {$_('words.Delete')}
    </Button>
  </InputGroup>
  <label class="ms-2">
    <Input type="checkbox" bind:checked={keepOnDisk} disabled={updating} />
    {$_('instances.HistoryKeepOnDisk')}
  </label>
</div>

<Table striped responsive size="sm">
  <thead>
    <tr>
      <SelectAll bind:all bind:selected bind:updating />
      <th>
        <span
          class="link"
          id="date"
          onkeyup={sort}
          onclick={sort}
          role="link"
          tabindex="-1">
          {$_('words.Date')}
        </span>
        <Icon name={sortKey == 'date' ? caret : ''} />
      </th>
      <th>{$_('words.Type')}</th>
      <th>{$_('configvalues.SourceTitle')}</th>
      <th class="d-none d-md-table-cell">{$_('words.Quality')}</th>
      <th class="d-none d-md-table-cell">{$_('words.Indexer')}</th>
    </tr>
  </thead>
  <tbody>
    {#each info.records as list, idx (list.id)}
      {#if list}
        <SelectRow {updating} bind:selected id={info.records[idx].id} item={list}>
          <td>{date(list.date)}</td>
          <td>{list.eventType}</td>
          <td>{list.sourceTitle}</td>
          <td class="d-none d-md-table-cell">{list.quality?.quality?.name ?? ''}</td>
          <td class="d-none d-md-table-cell">{list.data?.indexer ?? ''}</td>
        </SelectRow>
      {/if}
    {/each}
  </tbody>
</Table>

<Footer
  noForce
  {instance}
  {tab}
  bind:selected
  bind:updating
  bind:form
  bind:str
  bind:info={info.records}
  ondelete={() => info.totalRecords--} />
