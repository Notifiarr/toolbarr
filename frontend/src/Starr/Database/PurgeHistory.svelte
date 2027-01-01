<script lang="ts">
  import {
    Button,
    ButtonGroup,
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
  import { faCircleInfo } from '@fortawesome/free-solid-svg-icons'
  import { slide } from 'svelte/transition'
  import { historyEventColor, historyEventIcon, historyEventKey } from '../historyEvents'
  import { Ask } from '/wailsjs/go/app/App'
  import {
    CleanupHistory,
    CountHistoryCleanup,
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
  let keepOnDisk = $state('yes')
  let help = $state('')
  let all = $state(false)
  let selected: { [key: string]: boolean } = $state({})
  let selectedCount = $derived(count(selected))
  let isProwlarr = $derived(starrApp == 'Prowlarr')
  let loadSeq = 0

  function instanceKey(value: any) {
    if (!value) return ''
    return JSON.stringify([value.Name, value.URL, value.DBPath])
  }

  function loadInfo() {
    const seq = ++loadSeq
    const request = instance
    info = undefined
    loadError = ''
    selected = {}
    all = false
    if (request && request.DBPath) {
      updating = true
      DatabaseHistory(request, pageSize, page, 'date', 'descending').then(
        rep => {
          if (seq !== loadSeq) return
          const nextPages = Math.max(
            1,
            Math.ceil((rep.totalRecords ?? 0) / (rep.pageSize || pageSize)),
          )
          pages = nextPages
          if (page > nextPages) {
            page = nextPages
            return
          }
          info = rep
          updating = false
        },
        err => {
          if (seq !== loadSeq) return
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
    const request = instance
    const key = instanceKey(request)
    const cleanupReq = { mode, days: Number(days), keepOnDisk: keepOnDisk == 'yes' }
    let count = 0
    try {
      count = await CountHistoryCleanup(request, cleanupReq)
    } catch (err) {
      toast('error', String(err))
      return
    }

    if (instanceKey(instance) != key) return

    const ok = await Ask(
      $_('instances.PurgeHistory'),
      $_('instances.HistoryConfirmCleanup', { values: { count } }),
    )
    if (!ok || instanceKey(instance) != key) return

    updating = true
    await CleanupHistory(request, cleanupReq).then(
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
    const request = instance
    const key = instanceKey(request)
    const ids = (info?.records ?? [])
      .filter((item: any) => selected[item.id])
      .map((item: any) => item.id)
    if (!ids.length) return

    const ok = await Ask(
      $_('instances.PurgeHistory'),
      $_('instances.HistoryConfirmDelete', { values: { count: ids.length } }),
    )
    if (!ok || instanceKey(instance) != key) return

    updating = true
    await DeleteHistory(request, ids).then(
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

  function toggleHelp(name: string) {
    help = help == name ? '' : name
  }
</script>

<Card color={$conf.Dark ? 'secondary' : 'light'} class="mt-2">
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
            <ButtonGroup class="me-1">
              <Button
                size="sm"
                color="warning"
                disabled={updating}
                onclick={() => cleanup('keepLatest')}>
                {$_('instances.HistoryKeepLatest')}
              </Button>
              <Button
                size="sm"
                color="secondary"
                outline
                aria-expanded={help == 'keepLatest'}
                onclick={() => toggleHelp('keepLatest')}>
                <Fa icon={faCircleInfo} />
              </Button>
            </ButtonGroup>
            <ButtonGroup class="me-1">
              <Button
                size="sm"
                color="warning"
                disabled={updating}
                onclick={() => cleanup('ignored')}>
                {$_('instances.HistoryPurgeIgnored')}
              </Button>
              <Button
                size="sm"
                color="secondary"
                outline
                aria-expanded={help == 'ignored'}
                onclick={() => toggleHelp('ignored')}>
                <Fa icon={faCircleInfo} />
              </Button>
            </ButtonGroup>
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
            <InputGroup class="d-inline-flex w-auto ms-1">
              <InputGroupText>{$_('instances.HistoryKeepOnDisk')}</InputGroupText>
              <Input type="select" bind:value={keepOnDisk} disabled={updating}>
                <option value="yes">{$_('words.Yes')}</option>
                <option value="no">{$_('words.No')}</option>
              </Input>
            </InputGroup>
          {/if}
        </div>
        {#if help == 'keepLatest'}
          <div transition:slide>
            <Card body class="mb-2" color="warning" outline>
              {$_('instances.HistoryKeepLatestHelp')}
            </Card>
          </div>
        {:else if help == 'ignored'}
          <div transition:slide>
            <Card body class="mb-2" color="warning" outline>
              {$_('instances.HistoryPurgeIgnoredHelp')}
            </Card>
          </div>
        {/if}

        <Table striped responsive size="sm">
          <thead>
            <tr>
              <SelectAll bind:all bind:selected bind:updating showID={false} />
              <th class="nowrap"></th>
              <th class="nowrap">{$_('words.Date')}</th>
              <th>{$_('configvalues.SourceTitle')}</th>
              <th class="d-none d-md-table-cell nowrap">{$_('words.Indexer')}</th>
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
                  <td class="nowrap">
                    <button
                      type="button"
                      class="event"
                      id={'purge-type-' + list.id}
                      aria-label={historyEventKey(list.eventType)
                        ? $_(historyEventKey(list.eventType))
                        : list.eventType}>
                      <Fa
                        class={historyEventColor(list.eventType)}
                        icon={historyEventIcon(list.eventType)} />
                    </button>
                    <Tooltip target={'purge-type-' + list.id}>
                      {historyEventKey(list.eventType)
                        ? $_(historyEventKey(list.eventType))
                        : list.eventType}
                    </Tooltip>
                  </td>
                  <td class="nowrap" id={'purge-date-' + list.id}>
                    {showDate(list.date)}
                    <Tooltip target={'purge-date-' + list.id}>ID {list.id}</Tooltip>
                  </td>
                  <td>{list.sourceTitle}</td>
                  <td class="d-none d-md-table-cell nowrap">{list.indexer}</td>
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
          total={info.totalRecords} />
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

<style>
  .nowrap {
    white-space: nowrap;
    width: max-content;
  }

  .event {
    display: inline-flex;
    background: none;
    border: 0;
    padding: 0;
  }
</style>
