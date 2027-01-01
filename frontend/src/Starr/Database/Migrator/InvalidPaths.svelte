<script lang="ts">
  import {
    Accordion,
    AccordionItem,
    Alert,
    Badge,
    Button,
    ButtonDropdown,
    DropdownItem,
    DropdownMenu,
    DropdownToggle,
    Input,
    InputGroup,
    Progress,
    Table,
  } from '@sveltestrap/sveltestrap'
  import T, { _ } from '/src/libs/Translate.svelte'
  import { count } from '/src/libs/funcs'
  import { untrack } from 'svelte'
  import Paginate from '../../Actions/fragments/paginate.svelte'
  import SelectRow from '../../Actions/fragments/selectAllRow.svelte'
  import Loading from '/src/Starr/loading.svelte'

  let {
    info = $bindable(),
    instance = undefined,
    updating = $bindable(false),
    progress = $bindable(),
    totals = $bindable(),
    onsave,
    open = $bindable({}),
    msg = '',
    msgType = undefined,
    msgTable = '',
  } = $props()

  let seen: string[] = $state([])
  let selected: { [table: string]: { [id: string]: boolean } } = $state({})
  let page: { [table: string]: number } = $state({})
  let pageSize: { [table: string]: number } = $state({})
  let newPath: { [table: string]: string } = $state({})
  let tables = $derived(seen)

  function rememberTables() {
    const next = [...seen]
    let changed = false
    for (const table of Object.keys(info?.Invalid ?? {})) {
      if (!next.includes(table)) {
        next.push(table)
        changed = true
      }
    }
    if (changed) seen = next
  }

  function resetTables() {
    const nextSelected: { [table: string]: { [id: string]: boolean } } = {}
    const nextPage: { [table: string]: number } = {}
    const nextSize: { [table: string]: number } = {}
    const nextPath: { [table: string]: string } = {}
    const roots = info.RootFolders ?? []
    for (const table of seen) {
      nextSelected[table] = {}
      for (const item of info.Invalid?.[table] ?? []) {
        nextSelected[table][item.ID] = selected[table]?.[item.ID] ?? false
      }
      nextSize[table] = pageSize[table] ?? 25
      const maxPage = Math.max(
        1,
        Math.ceil((info.Invalid?.[table] ?? []).length / nextSize[table]),
      )
      nextPage[table] = Math.min(page[table] ?? 1, maxPage)
      nextPath[table] = roots.includes(newPath[table]) ? newPath[table] : roots[0] || ''
    }
    selected = nextSelected
    page = nextPage
    pageSize = nextSize
    newPath = nextPath
  }

  function syncTables() {
    rememberTables()
    resetTables()
  }

  syncTables()

  $effect.pre(() => {
    info?.Invalid
    info?.RootFolders
    untrack(() => syncTables())
  })

  function items(table: string) {
    return info.Invalid?.[table] ?? []
  }

  function sizeOf(table: string) {
    return pageSize[table] || 25
  }

  function pageOf(table: string) {
    return page[table] || 1
  }

  function pageItems(table: string) {
    const size = sizeOf(table)
    const current = pageOf(table)
    return items(table).slice((current - 1) * size, current * size)
  }

  function pages(table: string) {
    return Math.max(1, Math.ceil(items(table).length / sizeOf(table)))
  }

  function selectedCount(table: string) {
    return count(selected[table] ?? {})
  }

  function pageAllSelected(table: string) {
    const rows = pageItems(table)
    return rows.length > 0 && rows.every((item: any) => selected[table]?.[item.ID])
  }

  function setIDs(table: string, ids: Array<string | number>, value: boolean) {
    const next = { ...(selected[table] ?? {}) }
    for (const id of ids) next[id] = value
    selected[table] = next
  }

  function selectAll(table: string) {
    setIDs(
      table,
      items(table).map((item: any) => item.ID),
      true,
    )
  }

  function selectPage(table: string) {
    setIDs(
      table,
      pageItems(table).map((item: any) => item.ID),
      true,
    )
  }

  function togglePage(table: string) {
    setIDs(
      table,
      pageItems(table).map((item: any) => item.ID),
      !pageAllSelected(table),
    )
  }

  function selectNone(table: string) {
    setIDs(
      table,
      items(table).map((item: any) => item.ID),
      false,
    )
  }

  function updateSelected(table: string) {
    if (selectedCount(table) == 0) return
    onsave?.(table, newPath[table], selected[table])
  }

  function isMediaTable(table: string) {
    return info.Table?.[table]?.Column == 'Path' && info.Table?.[table]?.Name != '""'
  }

  function isFolderTable(table: string) {
    return info.Table?.[table]?.Column == 'Path' && info.Table?.[table]?.Name == '""'
  }

  function isRootFolderTable(table: string) {
    return info.Table?.[table]?.Column == 'RootFolderPath'
  }

  let namedTables = $derived.by(() => {
    const named: { [table: string]: boolean } = {}
    for (const table of tables) {
      named[table] = items(table).some((item: any) => item.Name)
    }
    return named
  })
</script>

{#if tables.length > 0}
  <div class="invalid-paths mb-3">
    <h5 class="text-danger mb-2">{$_('instances.InvalidPaths')}</h5>
    <Accordion stayOpen>
      {#each tables as table (table)}
        <AccordionItem bind:active={open[table]}>
          {#snippet header()}
            <span class="invalid-header">
              <span>{table}</span>
              <Badge color="danger">{items(table).length}</Badge>
              {#if selectedCount(table) > 0}
                <Badge color="secondary">
                  <T id="instances.SelectedCount" count={selectedCount(table)} />
                </Badge>
              {/if}
            </span>
          {/snippet}

          <p>
            <T id="instances.invalidPathsHelp" starrApp={instance?.App ?? ''} />
          </p>

          <Table striped responsive size="sm">
            <thead>
              <tr>
                <th>
                  <button
                    type="button"
                    class="link"
                    disabled={updating}
                    onclick={() => togglePage(table)}>
                    {$_('instances.ThisPage')}
                  </button>
                </th>
                <th>{$_('words.Path')}</th>
                {#if namedTables[table]}
                  <th>{$_('words.Name')}</th>
                {/if}
              </tr>
            </thead>
            <tbody>
              {#each pageItems(table) as item (item.ID)}
                <SelectRow
                  {updating}
                  bind:selected={selected[table]}
                  id={item.ID}
                  showID={false}>
                  <td class="path"><code>{item.Path}</code></td>
                  {#if namedTables[table]}
                    <td>{item.Name ?? ''}</td>
                  {/if}
                </SelectRow>
              {/each}
            </tbody>
          </Table>

          <Paginate
            {updating}
            pages={pages(table)}
            bind:pageSize={
              () => sizeOf(table),
              size => {
                pageSize[table] = size
              }
            }
            bind:page={
              () => pageOf(table),
              value => {
                page[table] = value
              }
            }
            records={pageItems(table).length}
            total={items(table).length} />

          {#if progress != undefined}
            {#each Object.keys(progress) as progressTable (progressTable)}
              <Progress
                animated
                color="success"
                value={totals[progressTable] > 0
                  ? (progress[progressTable] / totals[progressTable]) * 100
                  : 100}>
                {progressTable}: {progress[progressTable]}/{totals[progressTable]}
              </Progress>
            {/each}
          {:else if updating}
            <Loading />
          {:else}
            <InputGroup class="mt-2">
              <Button color="info" disabled>{$_('instances.NewRoot')}</Button>
              <Input disabled={updating} bind:value={newPath[table]} type="select">
                {#each info.RootFolders as rf (rf)}
                  <option value={rf}>{rf}</option>
                {/each}
              </Input>
            </InputGroup>
            <div class="actions mt-2">
              <Button
                color="success"
                disabled={selectedCount(table) == 0}
                onclick={() => updateSelected(table)}>
                <T id="instances.UpdateSelectedCount" count={selectedCount(table)} />
              </Button>
              <ButtonDropdown>
                <DropdownToggle caret color="primary" disabled={updating}>
                  {$_('instances.Select')}
                </DropdownToggle>
                <DropdownMenu>
                  <DropdownItem disabled={updating} onclick={() => selectAll(table)}>
                    {$_('words.All')}
                  </DropdownItem>
                  <DropdownItem disabled={updating} onclick={() => selectPage(table)}>
                    {$_('instances.ThisPage')}
                  </DropdownItem>
                </DropdownMenu>
              </ButtonDropdown>
              <Button
                color="secondary"
                disabled={selectedCount(table) == 0}
                onclick={() => selectNone(table)}>
                {$_('instances.SelectNone')}
              </Button>
            </div>
            {#if msg && msgTable == table}
              <Alert class="mt-2 mb-0" fade isOpen color={msgType}>{msg}</Alert>
            {/if}
            {#if isMediaTable(table)}
              <p class="mt-2 mb-0">{$_('instances.mediaFileRemapHelp')}</p>
            {:else if isFolderTable(table)}
              <p class="mt-2 mb-0">{$_('instances.folderPathRemapHelp')}</p>
            {:else if isRootFolderTable(table)}
              <p class="mt-2 mb-0">{$_('instances.rootFolderRemapHelp')}</p>
            {/if}
          {/if}
        </AccordionItem>
      {/each}
    </Accordion>
  </div>
{:else if msg}
  <Alert fade isOpen color={msgType}>{msg}</Alert>
{/if}

<style>
  .invalid-header {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
  }

  .link {
    background: none;
    border: 0;
    padding: 0;
    cursor: pointer;
    text-decoration: underline;
    color: rgb(19, 87, 87);
  }

  .path {
    word-break: break-all;
  }

  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
    align-items: center;
  }
</style>
