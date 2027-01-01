<script module lang="ts">
  import { Exclusions } from '/wailsjs/go/starrs/Starrs'
  import type { Tab } from './fragments/tabs.svelte'

  export const tab: Tab = { data: Exclusions, id: 'Exclusions' }
  const max = new Date().getFullYear() + 25
</script>

<script lang="ts">
  import type { Instance } from '/src/libs/config'
  import { _ } from '/src/libs/Translate.svelte'
  import Footer from './fragments/footer.svelte'
  import TDInput from './fragments/tableInput.svelte'
  import SelectAll from './fragments/selectAllHeader.svelte'
  import SelectRow from './fragments/selectAllRow.svelte'
  import Columns from './fragments/columns.svelte'
  import { columnShown, type ColumnOption } from './columns'
  import { Table } from '@sveltestrap/sveltestrap'
  import self from './Exclusions.svelte'
  import { onMount } from 'svelte'
  let {
    info = $bindable(),
    instance = $bindable(),
    updating = $bindable(),
    mutating = $bindable(false),
    footer = true,
    selected = $bindable({}),
    str = $bindable(''),
    form = $bindable(undefined),
  } = $props()

  let all: boolean = $state(false)
  str = JSON.stringify(info)
  const parsedForm = JSON.parse(str)
  let reactiveForm = $state(parsedForm)
  form = reactiveForm
  let starrApp = $derived(instance.App)
  let columnOptions: ColumnOption[] = $derived(
    starrApp == 'Radarr'
      ? [
          { id: 'id', label: 'TMDb ID' },
          { id: 'title', label: 'Movie Title', locked: true },
          { id: 'year', label: 'Year' },
        ]
      : starrApp == 'Sonarr' || starrApp == 'Whisparr'
        ? [
            { id: 'id', label: 'TvDb ID' },
            { id: 'title', label: 'Title', locked: true },
          ]
        : [
            { id: 'id', label: 'Foreign ID' },
            { id: 'title', label: 'Name', locked: true },
          ],
  )
  let visible: Record<string, boolean> = $state({})

  // The module can only reference itself after mounting itself.
  onMount(() => {
    tab.component = self
  })
</script>

{#if footer}
  <Columns tab="Exclusions" options={columnOptions} bind:visible />
{/if}

<Table bordered>
  <tr>
    <SelectAll bind:all bind:selected bind:updating icon="check2-all" />
    {#if starrApp == 'Sonarr' || starrApp == 'Whisparr'}
      {#if columnShown(visible, 'id')}<th>TvDb ID</th>{/if}
      <th>{$_('words.Title')}</th>
    {:else if starrApp == 'Radarr'}
      {#if columnShown(visible, 'id')}<th>TMDb ID</th>{/if}
      <th>{$_('configvalues.MovieTitle')}</th>
      {#if columnShown(visible, 'year')}<th>{$_('words.Year')}</th>{/if}
    {:else if starrApp == 'Lidarr'}
      {#if columnShown(visible, 'id')}<th>{$_('configvalues.ForeignID')}</th>{/if}
      <th>{$_('configvalues.ArtistName')}</th>
    {:else if starrApp == 'Readarr'}
      {#if columnShown(visible, 'id')}<th>{$_('configvalues.ForeignID')}</th>{/if}
      <th>{$_('configvalues.AuthorName')}</th>
    {/if}
  </tr>

  {#each info as exclusion, idx}
    {#if exclusion}
      <!-- When deleting an exclusion, this protects an error condition. -->
      {const loopid = $derived(footer ? exclusion.id : idx)}
      <SelectRow {updating} bind:selected id={loopid} item={exclusion}>
        {#if starrApp == 'Sonarr' || starrApp == 'Whisparr'}
          {#if columnShown(visible, 'id')}
            <TDInput {idx} {info} {updating} bind:form field="tvdbId" type="number" />
          {/if}
          <TDInput {idx} {info} {updating} bind:form field="title" type="text" />
        {:else if starrApp == 'Radarr'}
          {#if columnShown(visible, 'id')}
            <TDInput {idx} {info} {updating} bind:form field="tmdbId" type="number" />
          {/if}
          <TDInput {idx} {info} {updating} bind:form field="movieTitle" type="text" />
          {#if columnShown(visible, 'year')}
            <TDInput
              {idx}
              {info}
              {updating}
              bind:form
              field="movieYear"
              min={1895}
              {max}
              type="range" />
          {/if}
        {:else if starrApp == 'Lidarr'}
          {#if columnShown(visible, 'id')}
            <TDInput {idx} {info} {updating} bind:form field="foreignId" type="text" />
          {/if}
          <TDInput {idx} {info} {updating} bind:form field="artistName" type="text" />
        {:else if starrApp == 'Readarr'}
          {#if columnShown(visible, 'id')}
            <TDInput {idx} {info} {updating} bind:form field="foreignId" type="text" />
          {/if}
          <TDInput {idx} {info} {updating} bind:form field="authorName" type="text" />
        {/if}
      </SelectRow>
    {/if}
  {/each}
</Table>

{#if footer}
  <Footer
    noForce
    {tab}
    {instance}
    bind:selected
    bind:updating
    bind:mutating
    bind:info
    bind:form
    bind:str
    importable />
{/if}
