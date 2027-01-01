<script lang="ts">
  import { Badge, Icon, Popover, Table, Tooltip } from '@sveltestrap/sveltestrap'
  import { _, date } from '/src/libs/Translate.svelte'
  import { conf } from '/src/libs/config'
  import Fa from 'svelte-fa'
  import { historyDetails } from '../historyDetails'
  import { historyEventColor, historyEventIcon, historyEventKey } from '../historyEvents'

  let {
    info = $bindable(),
    sortKey = $bindable(),
    sortDir = $bindable(),
    onupdate = undefined,
  } = $props()

  let caret = $derived(sortDir ? 'caret-up' : 'caret-down')

  function sort(e: any) {
    if (e.target && e.target.id == sortKey) sortDir = !sortDir
    sortKey = e.target.id
    onupdate?.(true)
  }

  function eventLabel(eventType: string | undefined) {
    return historyEventKey(eventType) ? $_(historyEventKey(eventType)) : eventType
  }
</script>

<p>{$_('instances.HistoryHelp')}</p>

<Table striped responsive size="sm">
  <thead>
    <tr>
      <th class="nowrap"></th>
      <th class="nowrap">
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
      <th>
        <span
          class="link"
          id="sourceTitle"
          onkeyup={sort}
          onclick={sort}
          role="link"
          tabindex="-2">
          {$_('configvalues.SourceTitle')}
        </span>
        <Icon name={sortKey == 'sourceTitle' ? caret : ''} />
      </th>
      <th class="d-none d-md-table-cell nowrap">{$_('words.Quality')}</th>
      <th class="d-none d-md-table-cell nowrap">{$_('words.Indexer')}</th>
    </tr>
  </thead>
  <tbody>
    {#each info.records as list (list.id)}
      {#if list}
        <tr>
          <td class="nowrap" id={'history-type-' + list.id}>
            <Fa
              class={historyEventColor(list.eventType)}
              icon={historyEventIcon(list.eventType)} />
            <Tooltip target={'history-type-' + list.id}>
              {eventLabel(list.eventType)}
            </Tooltip>
          </td>
          <td class="nowrap">{date(list.date)}</td>
          <td class="pop" id={'history-title-' + list.id}>
            {list.sourceTitle}
            <div class="popover-content {$conf.Dark ? 'dark-mode' : ''}">
              <Popover
                container="inline"
                trigger="hover"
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
                      <th class="nowrap">{$_('configvalues.SourceTitle')}</th>
                      <td class="break">{list.sourceTitle}</td>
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
          <td class="d-none d-md-table-cell nowrap">
            {list.quality?.quality?.name ?? ''}
          </td>
          <td class="d-none d-md-table-cell nowrap">{list.data?.indexer ?? ''}</td>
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

  .pop {
    cursor: context-menu;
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
