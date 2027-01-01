<script lang="ts">
  import type { Tab } from './fragments/tabs.svelte'
  import type { Instance } from '/src/libs/config'
  import { toast } from '/src/libs/funcs'
  import { Table, Icon } from '@sveltestrap/sveltestrap'
  import { _ } from '/src/libs/Translate.svelte'
  import SelectAll from './fragments/selectAllHeader.svelte'
  import SelectRow from './fragments/selectAllRow.svelte'
  import Footer from './fragments/footer.svelte'
  import { QualityProfiles, MetadataProfiles } from '/wailsjs/go/starrs/Starrs'
  import BlockList from './blockListsRow.svelte'
  import Columns from './fragments/columns.svelte'
  import { columnShown, type ColumnOption } from './columns'
  let {
    info = $bindable(),
    instance = $bindable(),
    tab = $bindable(),
    updating = $bindable(false),
    mutating = $bindable(false),
    footer = true,
    sortKey = $bindable(),
    sortDir = $bindable(),
    onupdate = undefined,
  } = $props()

  let qualityProfiles: any = $state()
  let metadataProfiles: any = $state()
  // Fetch extra data to populate the modals.
  $effect(() => {
    if (instance && instance.URL != '') {
      QualityProfiles(instance).then(
        resp => (qualityProfiles = resp),
        err => {
          toast('error', err)
        },
      )
      if (['Lidarr', 'Readarr'].includes(starrApp))
        MetadataProfiles(instance).then(
          resp => (metadataProfiles = resp),
          err => {
            toast('error', err)
          },
        )
    }
  })
  let starrApp = $derived(instance.App)
  let caret = $derived(sortDir ? 'caret-up' : 'caret-down')
  let all = $state(false)
  let selected: { [key: string]: boolean } = $state({})
  const initialRecords = JSON.stringify(info?.records ?? [])
  let str: string = $state(initialRecords)
  let form: any = $state(JSON.parse(initialRecords))

  let id = $derived.by(() => {
    if (starrApp == 'Lidarr') return 'artists.sortName'
    if (starrApp == 'Radarr') return 'movieMetadata.sortTitle'
    if (starrApp == 'Readarr') return 'authorMetadata.sortName'
    if (starrApp == 'Sonarr' || starrApp == 'Whisparr') return 'series.sortTitle'
    return ''
  })
  let cv = $derived.by(() => {
    if (starrApp == 'Lidarr') return $_('configvalues.ArtistName')
    if (starrApp == 'Radarr') return $_('configvalues.MovieTitle')
    if (starrApp == 'Readarr') return $_('configvalues.AuthorName')
    if (starrApp == 'Sonarr' || starrApp == 'Whisparr')
      return $_('configvalues.SeriesTitle')
    return ''
  })

  function sort(e: any) {
    if (e.target && e.target.id == sortKey) sortDir = !sortDir
    sortKey = e.target.id
    onupdate?.(true)
  }

  let columnOptions: ColumnOption[] = $derived([
    { id: 'title', label: cv, locked: true },
    { id: 'sourceTitle', label: $_('configvalues.SourceTitle') },
    { id: 'indexer', label: $_('words.Indexer') },
    { id: 'quality', label: $_('words.Quality') },
    { id: 'date', label: $_('words.Date') },
  ])
  let visible: Record<string, boolean> = $state({})
</script>

{#if footer}
  <Columns tab="BlockLists" options={columnOptions} bind:visible />
{/if}

<Table striped responsive size="sm">
  <thead>
    <tr>
      <SelectAll bind:all bind:selected bind:updating />

      <!-- App Specific -->
      <th>
        <span class="link" {id} onkeyup={sort} onclick={sort} role="link" tabindex="-1">
          {cv}
        </span>
        <Icon name={sortKey == id ? caret : ''} />
      </th>

      <!-- All Apps -->
      {#if columnShown(visible, 'sourceTitle')}
        <th class="d-none d-md-table-cell">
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
      {/if}
      {#if columnShown(visible, 'indexer')}
        <th class="d-none d-md-table-cell">
          <span
            class="link"
            id="indexer"
            onkeyup={sort}
            onclick={sort}
            role="link"
            tabindex="-4">
            {$_('words.Indexer')}
          </span>
          <Icon name={sortKey == 'indexer' ? caret : ''} />
        </th>
      {/if}
      {#if columnShown(visible, 'quality')}
        <th>{$_('words.Quality')}</th>
      {/if}
      {#if columnShown(visible, 'date')}
        <th>
          <span
            class="link"
            id="date"
            onkeyup={sort}
            onclick={sort}
            role="link"
            tabindex="-3">
            {$_('words.Date')}
          </span>
          <Icon name={sortKey == 'date' ? caret : ''} />
        </th>
      {/if}
    </tr>
  </thead>

  <tbody>
    {#each info.records as list, idx}
      {#if list}
        <SelectRow {updating} bind:selected id={info.records[idx].id} item={list}>
          <!-- This sub page contains the content specific to each app. -->
          <BlockList
            {idx}
            {list}
            {starrApp}
            {instance}
            {qualityProfiles}
            {metadataProfiles}
            {visible} />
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
  bind:mutating
  bind:form
  bind:str
  bind:info={info.records}
  ondelete={() => info.totalRecords--} />
