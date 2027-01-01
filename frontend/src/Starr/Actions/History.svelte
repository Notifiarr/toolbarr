<script lang="ts">
  import { Badge, Icon, Popover, Table, Tooltip } from '@sveltestrap/sveltestrap'
  import { _, date } from '/src/libs/Translate.svelte'
  import { conf } from '/src/libs/config'
  import Fa from 'svelte-fa'
  import { historyDataValue, historyDetails } from '../historyDetails'
  import { historyEventColor, historyEventIcon, historyEventKey } from '../historyEvents'
  import { Indexers } from '/wailsjs/go/starrs/Starrs'

  let {
    info = $bindable(),
    instance = $bindable(),
    sortKey = $bindable(),
    sortDir = $bindable(),
    onupdate = undefined,
  } = $props()

  let caret = $derived(sortDir ? 'caret-up' : 'caret-down')
  let isProwlarr = $derived(instance?.App == 'Prowlarr')
  let indexerNames: Record<string, string> = $state({})

  $effect(() => {
    const current = instance
    if (current?.App == 'Prowlarr' && current.URL) {
      Indexers(current).then(
        (list: any[]) => {
          const names: Record<string, string> = {}
          for (const indexer of list ?? []) names[indexer.id] = indexer.name
          indexerNames = names
        },
        () => {
          indexerNames = {}
        },
      )
    }
  })

  function sort(key: string) {
    if (sortKey == key) sortDir = !sortDir
    sortKey = key
    onupdate?.(true)
  }

  function eventLabel(eventType: string | undefined) {
    return historyEventKey(eventType) ? $_(historyEventKey(eventType)) : eventType
  }

  function rowTitle(list: any) {
    return (
      list.sourceTitle ||
      historyDataValue(list.data, 'query') ||
      historyDataValue(list.data, 'grabTitle') ||
      ''
    )
  }

  function rowIndexer(list: any) {
    return historyDataValue(list.data, 'indexer') || indexerNames[list.indexerId] || ''
  }
</script>

<p>{$_('instances.HistoryHelp')}</p>

<Table striped responsive size="sm">
  <thead>
    <tr>
      <th class="nowrap"></th>
      <th class="nowrap">
        <button type="button" class="link sort" id="date" onclick={() => sort('date')}>
          {$_('words.Date')}
        </button>
        <Icon name={sortKey == 'date' ? caret : ''} />
      </th>
      <th>
        {#if isProwlarr}
          {$_('words.Query')}
        {:else}
          <button
            type="button"
            class="link sort"
            id="sourceTitle"
            onclick={() => sort('sourceTitle')}>
            {$_('configvalues.SourceTitle')}
          </button>
          <Icon name={sortKey == 'sourceTitle' ? caret : ''} />
        {/if}
      </th>
      {#if !isProwlarr}
        <th class="d-none d-md-table-cell nowrap">{$_('words.Quality')}</th>
      {/if}
      <th class="d-none d-md-table-cell nowrap">{$_('words.Indexer')}</th>
    </tr>
  </thead>
  <tbody>
    {#each info.records as list (list.id)}
      {#if list}
        <tr>
          <td class="nowrap">
            <button
              type="button"
              class="event"
              id={'history-type-' + list.id}
              aria-label={eventLabel(list.eventType)}>
              <Fa
                class={historyEventColor(list.eventType)}
                icon={historyEventIcon(list.eventType)} />
            </button>
            <Tooltip target={'history-type-' + list.id}>
              {eventLabel(list.eventType)}
            </Tooltip>
          </td>
          <td class="nowrap">{date(list.date)}</td>
          <td class="pop">
            <button
              type="button"
              class="details"
              id={'history-title-' + list.id}
              onmouseenter={e => e.currentTarget.focus()}>
              {rowTitle(list)}
            </button>
            <div class="popover-content {$conf.Dark ? 'dark-mode' : ''}">
              <Popover
                container="inline"
                trigger="focus"
                placement="top"
                target={'history-title-' + list.id}>
                {#snippet title()}
                  <div>
                    <Fa
                      class={historyEventColor(list.eventType)}
                      icon={historyEventIcon(list.eventType)} />
                    {eventLabel(list.eventType)}
                    <Badge color="secondary">ID {list.id}</Badge>
                  </div>
                {/snippet}
                <Table striped size="sm" class="m-0">
                  <tbody>
                    <tr>
                      <th class="nowrap">{$_('words.Date')}</th>
                      <td>{date(list.date)}</td>
                    </tr>
                    <tr>
                      <th class="nowrap">
                        {isProwlarr ? $_('words.Query') : $_('configvalues.SourceTitle')}
                      </th>
                      <td class="break">{rowTitle(list)}</td>
                    </tr>
                    {#each historyDetails(list) as row (row.label)}
                      <tr>
                        <th class="nowrap">{$_(row.label)}</th>
                        <td class="break">
                          {#if row.href}
                            <open-browser href={row.href}>{row.value}</open-browser>
                          {:else}
                            {row.value}
                          {/if}
                        </td>
                      </tr>
                    {/each}
                  </tbody>
                </Table>
              </Popover>
            </div>
          </td>
          {#if !isProwlarr}
            <td class="d-none d-md-table-cell nowrap">
              {list.quality?.quality?.name ?? ''}
            </td>
          {/if}
          <td class="d-none d-md-table-cell nowrap">{rowIndexer(list)}</td>
        </tr>
      {/if}
    {/each}
  </tbody>
</Table>

<style>
  .nowrap {
    white-space: nowrap;
    width: max-content;
  }

  .sort {
    background: none;
    border: 0;
    padding: 0;
  }

  .event {
    display: inline-flex;
    background: none;
    border: 0;
    padding: 0;
  }

  .pop {
    cursor: context-menu;
  }

  .details {
    background: none;
    border: 0;
    padding: 0;
    text-align: left;
    text-decoration-style: dashed;
    text-decoration-line: underline;
    text-decoration-color: rgb(113, 156, 247);
  }

  .break {
    word-break: break-all;
  }

  .popover-content.dark-mode :global(.popover) {
    background-color: #527d6e;
  }

  .popover-content.dark-mode :global(.popover-header) {
    background-color: #2c6757;
  }

  .popover-content :global(.popover-body) {
    padding: 5px;
  }

  .popover-content :global(.popover) {
    background-color: #cdf6dd;
    max-width: calc(100vw - 15px);
    width: max-content;
    min-width: 465px;
    margin: 5px !important;
  }

  .popover-content :global(.popover-header) {
    background-color: rgb(142, 214, 178);
  }
</style>
