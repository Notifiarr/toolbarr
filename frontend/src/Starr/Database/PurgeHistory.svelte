<script lang="ts">
  import {
    Button,
    Card,
    CardBody,
    CardFooter,
    CardHeader,
    CardTitle,
    Input,
    InputGroup,
    InputGroupText,
    Table,
    Tooltip,
  } from '@sveltestrap/sveltestrap'
  import T, { _ } from '/src/libs/Translate.svelte'
  import { toast, count } from '/src/libs/funcs'
  import { conf } from '/src/libs/config'
  import Loading from '/src/Starr/loading.svelte'
  import Paginate from '../Actions/fragments/paginate.svelte'
  import SelectAll from '../Actions/fragments/selectAllHeader.svelte'
  import SelectRow from '../Actions/fragments/selectAllRow.svelte'
  import Fa from 'svelte-fa'
  import { historyEventIcon } from '../historyEvents'
  import {
    CleanupHistory,
    DatabaseHistory,
    DeleteHistory,
  } from '/wailsjs/go/starrs/Starrs'
  import { untrack } from 'svelte'

  let { starrApp, instance = $bindable(), showTitle } = $props()

  let info: any = $state()
  let loadError = $state('')
  let updating = $state(false)
  let page = $state(1)
  let pages = $state(1)
  let pageSize = $state(25)
  let days = $state(30)
  let keepOnDisk = $state(true)
  let all = $state(false)
  let selected: { [key: string]: boolean } = $state({})
  let selectedCount = $derived(count(selected))
  let isProwlarr = $derived(starrApp == 'Prowlarr')

  function loadInfo() {
    info = undefined
    loadError = ''
    selected = {}
    all = false
    if (instance && instance.DBPath) {
      updating = true
      DatabaseHistory(instance, pageSize, page, 'date', 'descending').then(
        rep => {
          info = rep
          pages = Math.max(
            1,
            Math.ceil((info.totalRecords ?? 0) / (info.pageSize || pageSize)),
          )
          updating = false
        },
        err => {
          loadError = String(err)
          toast('error', err)
          updating = false
        },
      )
    }
  }

  $effect(() => {
    const current = instance
    const path = instance?.DBPath
    const currentPage = page
    const currentSize = pageSize
    if (current || path || currentPage || currentSize) untrack(() => loadInfo())
  })

  async function cleanup(mode: string) {
    updating = true
    await CleanupHistory(instance, { mode, days: Number(days), keepOnDisk }).then(
      (msg: string) => {
        toast('success', msg)
        loadInfo()
      },
      (err: string) => {
        toast('error', err)
        updating = false
      },
    )
  }

  async function deleteSelected() {
    const ids = (info?.records ?? [])
      .filter((item: any) => selected[item.id])
      .map((item: any) => item.id)
    if (!ids.length) return

    updating = true
    await DeleteHistory(instance, ids).then(
      (msg: string) => {
        toast('success', msg)
        loadInfo()
      },
      (err: string) => {
        toast('error', err)
        updating = false
      },
    )
  }

  function showDate(value: string) {
    const parsed = Date.parse(value)
    if (Number.isNaN(parsed)) return value
    return new Date(parsed).toLocaleString()
  }
</script>

<Card color={$conf.Dark ? 'dark' : 'light'} class="mt-2">
  <span class={showTitle ? '' : 'd-none'}>
    <CardHeader>
      <CardTitle class="mb-0">{$_('instances.PurgeHistory')}</CardTitle>
    </CardHeader>
  </span>

  <CardBody>
    <p><T id="instances.PurgeHistoryHelp" {starrApp} /></p>
    {#if instance}
      {#if instance.DBPath == ''}
        <Card body color="danger">
          <T id="instances.NoDatabasePathConfigured" {starrApp} name={instance.Name} />
        </Card>
      {:else if info}
        <div class="mb-2">
          {#if !isProwlarr}
            <Button
              size="sm"
              color="warning"
              disabled={updating}
              onclick={() => cleanup('keepLatest')}>
              {$_('instances.HistoryKeepLatest')}
            </Button>
            <Button
              size="sm"
              color="warning"
              disabled={updating}
              onclick={() => cleanup('ignored')}>
              {$_('instances.HistoryPurgeIgnored')}
            </Button>
          {/if}
          <InputGroup class="d-inline-flex w-auto ms-1">
            <InputGroupText>{$_('instances.HistoryOlderThan')}</InputGroupText>
            <Input type="number" min="1" bind:value={days} disabled={updating} />
            <Button
              color="warning"
              disabled={updating}
              onclick={() => cleanup('olderThan')}>
              {$_('instances.HistoryPurgeOlder')}
            </Button>
          </InputGroup>
          {#if !isProwlarr}
            <label class="ms-2">
              <Input type="checkbox" bind:checked={keepOnDisk} disabled={updating} />
              {$_('instances.HistoryKeepOnDisk')}
            </label>
          {/if}
        </div>

        <Table striped responsive size="sm">
          <thead>
            <tr>
              <SelectAll bind:all bind:selected bind:updating showID={false} />
              <th>{$_('words.Date')}</th>
              <th>{$_('words.Type')}</th>
              <th>{$_('configvalues.SourceTitle')}</th>
              <th class="d-none d-md-table-cell">{$_('words.Indexer')}</th>
            </tr>
          </thead>
          <tbody>
            {#each info.records as list (list.id)}
              {#if list}
                <SelectRow
                  {updating}
                  bind:selected
                  id={list.id}
                  item={list}
                  showID={false}>
                  <td id={'purge-date-' + list.id}>
                    {showDate(list.date)}
                    <Tooltip target={'purge-date-' + list.id}>ID {list.id}</Tooltip>
                  </td>
                  <td id={'purge-type-' + list.id}>
                    <Fa icon={historyEventIcon(list.eventType)} />
                    <Tooltip target={'purge-type-' + list.id}>{list.eventType}</Tooltip>
                  </td>
                  <td>{list.sourceTitle}</td>
                  <td class="d-none d-md-table-cell">{list.indexer}</td>
                </SelectRow>
              {/if}
            {/each}
          </tbody>
        </Table>

        {#if selectedCount > 0}
          <Button color="danger" disabled={updating} onclick={deleteSelected}>
            <T id="instances.DeleteSelected" count={selectedCount} />
          </Button>
        {/if}

        <Paginate
          {updating}
          {pages}
          bind:pageSize
          bind:page
          records={info.records.length}
          total={info.totalRecords}
          onupdate={() => loadInfo()} />
      {:else if loadError}
        <Card body color="danger">
          <T id="instances.LoadFailed" {starrApp} />
          <div class="mt-2">{loadError}</div>
          <Button class="mt-2" size="sm" color="light" onclick={loadInfo}>
            {$_('words.Retry')}
          </Button>
        </Card>
      {:else}
        <Loading />
      {/if}
    {:else}
      <Card body color="danger">
        <T id="instances.NoDatabasePathConfigured" {starrApp} name="***" />
      </Card>
    {/if}
  </CardBody>

  {#if instance && instance.DBPath}
    <CardFooter><code>{instance.DBPath}</code></CardFooter>
  {/if}
</Card>
