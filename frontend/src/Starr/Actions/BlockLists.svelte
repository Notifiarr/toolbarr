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
  let {
    info = $bindable(),
    instance = $bindable(),
    tab = $bindable(),
    updating = $bindable(false),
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
  const starrApp = instance.App
  const caret = sortDir ? 'caret-up' : 'caret-down'
  let all = $state(false)
  let selected: { [key: string]: boolean } = $state({})
  let str: string = $state(JSON.stringify(info.records))
  let form: any = $state(JSON.parse(str))

  let id: string = $state('')
  let cv: string = $state('')
  if (starrApp == 'Lidarr') {
    id = 'artists.sortName'
    cv = $_('configvalues.ArtistName')
  } else if (starrApp == 'Radarr') {
    id = 'movieMetadata.sortTitle'
    cv = $_('configvalues.MovieTitle')
  } else if (starrApp == 'Readarr') {
    id = 'authorMetadata.sortName'
    cv = $_('configvalues.AuthorName')
  } else if (starrApp == 'Sonarr') {
    id = 'series.sortTitle'
    cv = $_('configvalues.SeriesTitle')
  }

  function sort(e: any) {
    if (e.target && e.target.id == sortKey) sortDir = !sortDir
    sortKey = e.target.id
    onupdate?.(true)
  }
</script>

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
      <th>{$_('words.Quality')}</th>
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
    </tr>
  </thead>

  <tbody>
    {#each info.records as list, idx}
      {#if list}
        <SelectRow {updating} bind:selected id={info.records[idx].id} item={list}>
          <!-- This sub page contains the content specific to each app. -->
          <BlockList {idx} {list} {starrApp} {qualityProfiles} {metadataProfiles} />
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
