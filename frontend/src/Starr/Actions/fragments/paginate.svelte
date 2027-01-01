<!-- Custom reusable pagination with Sveltestrap. -->

<script lang="ts">
  import {
    Pagination,
    PaginationItem,
    PaginationLink,
    DropdownItem,
    DropdownMenu,
    DropdownToggle,
    ButtonDropdown,
    Tooltip,
  } from '@sveltestrap/sveltestrap'
  import T, { _ } from '/src/libs/Translate.svelte'
  import { untrack } from 'svelte'
  let {
    page = $bindable(1),
    pageSize = $bindable(25),
    pages = 1,
    records = $bindable(),
    total,
    updating = $bindable(false),
    onupdate = undefined,
  } = $props()
  const uid = $props.id()
  const pageSizes = [15, 25, 35, 50, 100, 200, 500]
  let pagePicker: boolean = $state(false)
  let sizePicker: boolean = $state(false)
  let endPage = $derived(max(page < 4 ? 6 : page + 2 > pages ? pages : page + 2, pages))

  function max(num: number, max: number) {
    if (num < max) return num
    return max
  }

  function setPage(e: any, newPage: number) {
    if (e) e.preventDefault()
    if (page == newPage) return
    page = newPage
    onupdate?.(true)
  }

  function startPage(): number {
    return endPage - 5 > 0 ? endPage - 5 : 1
  }

  function setSize(e: MouseEvent) {
    e.preventDefault()
    const target = e.target as HTMLSelectElement
    const newSize = parseInt(target.value)
    if (newSize == pageSize) return
    page = 1 // need to start the page over too.
    pageSize = newSize
    onupdate?.(true)
  }

  // If all the items on the page get deleted, go back 1 page and refresh.
  $effect(() => {
    if (records == 0 && total > 0) {
      if (page > 1) page--
      untrack(() => onupdate?.(true))
    }
  })
</script>

<div class="paginate">
  <Pagination listClassName="mb-0" size="sm">
    <PaginationItem disabled={updating || page < 2}>
      <Tooltip target="{uid}-first">{$_('paginate.FirstPage')}</Tooltip>
      <PaginationLink id="{uid}-first" first onclick={e => setPage(e, 1)} />
    </PaginationItem>
    <PaginationItem disabled={updating || page < 2}>
      <Tooltip target="{uid}-previous">{$_('paginate.PreviousPage')}</Tooltip>
      <PaginationLink id="{uid}-previous" previous onclick={e => setPage(e, page - 1)} />
    </PaginationItem>

    {#each Array.from(Array(endPage + 1).keys()).slice(startPage()) as i}
      <PaginationItem disabled={updating} active={page == i}>
        {#if page == i}
          <PaginationLink
            class="button"
            onclick={e => {
              e.preventDefault()
              pagePicker = !pagePicker
            }}>
            <Tooltip target="{uid}-page">
              <T id="paginate.Pageof" {page} {pages} />
            </Tooltip>
            <ButtonDropdown bind:isOpen={pagePicker}>
              <DropdownToggle id="{uid}-page" tag="span" caret>{page}</DropdownToggle>
              <DropdownMenu>
                <DropdownItem header>
                  <T id="paginate.Pageof" {page} {pages} />
                </DropdownItem>
                {#each Array.from(Array(pages + 1).keys()).slice(1) as i}
                  <DropdownItem value={i} onclick={e => setPage(e, i)} active={page == i}>
                    {i}
                  </DropdownItem>
                {/each}
              </DropdownMenu>
            </ButtonDropdown>
          </PaginationLink>
        {:else}
          <PaginationLink onclick={e => setPage(e, i)}>{i}</PaginationLink>
        {/if}
      </PaginationItem>
    {/each}

    <PaginationItem disabled={updating || page >= pages}>
      <Tooltip target="{uid}-next">{$_('paginate.NextPage')}</Tooltip>
      <PaginationLink id="{uid}-next" next onclick={e => setPage(e, page + 1)} />
    </PaginationItem>
    <PaginationItem disabled={updating || page >= pages}>
      <Tooltip target="{uid}-last"><T id="paginate.LastPage" {pages} /></Tooltip>
      <PaginationLink id="{uid}-last" last onclick={e => setPage(e, pages)} />
    </PaginationItem>

    <PaginationItem disabled={updating}>
      <Tooltip target="{uid}-items">{$_('paginate.ItemsPerPage')}</Tooltip>
      <PaginationLink
        class="button"
        onclick={e => {
          e.preventDefault()
          sizePicker = !sizePicker
        }}>
        <ButtonDropdown bind:isOpen={sizePicker}>
          <DropdownToggle id="{uid}-items" caret tag="span">{pageSize}</DropdownToggle>
          <DropdownMenu>
            <DropdownItem header>{$_('paginate.ItemsPerPage')}</DropdownItem>
            {#if !pageSizes.includes(pageSize)}
              <DropdownItem value={pageSize} onclick={setSize} active>
                {pageSize}
              </DropdownItem>
            {/if}
            {#each pageSizes as i}
              <DropdownItem value={i} onclick={setSize} active={pageSize == i}>
                {i}
              </DropdownItem>
            {/each}
          </DropdownMenu>
        </ButtonDropdown>
      </PaginationLink>
    </PaginationItem>
  </Pagination>

  <i style="font-size:0.7em"><T id="paginate.RecordsOf" {records} {total} /></i>
</div>

<style>
  .paginate :global(.button) {
    padding-top: 2px;
  }

  .paginate :global(.mb-0) {
    margin-bottom: -6px !important;
  }

  .paginate {
    margin: 4px auto 0px auto;
    width: max-content;
    text-align: center;
    line-height: 1.5em;
  }
</style>
