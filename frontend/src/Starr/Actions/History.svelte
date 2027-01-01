<script lang="ts">
  import { Table, Icon, Tooltip } from '@sveltestrap/sveltestrap'
  import { _, date } from '/src/libs/Translate.svelte'
  import Fa from 'svelte-fa'
  import { historyEventIcon } from '../historyEvents'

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
</script>

<p>{$_('instances.HistoryHelp')}</p>

<Table striped responsive size="sm">
  <thead>
    <tr>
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
      <th class="d-none d-md-table-cell">{$_('words.Quality')}</th>
      <th class="d-none d-md-table-cell">{$_('words.Indexer')}</th>
    </tr>
  </thead>
  <tbody>
    {#each info.records as list (list.id)}
      {#if list}
        <tr>
          <td id={'history-date-' + list.id}>
            {date(list.date)}
            <Tooltip target={'history-date-' + list.id}>ID {list.id}</Tooltip>
          </td>
          <td id={'history-type-' + list.id}>
            <Fa icon={historyEventIcon(list.eventType)} />
            <Tooltip target={'history-type-' + list.id}>{list.eventType}</Tooltip>
          </td>
          <td>{list.sourceTitle}</td>
          <td class="d-none d-md-table-cell">{list.quality?.quality?.name ?? ''}</td>
          <td class="d-none d-md-table-cell">{list.data?.indexer ?? ''}</td>
        </tr>
      {/if}
    {/each}
  </tbody>
</Table>
