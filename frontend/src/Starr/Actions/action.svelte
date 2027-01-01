<script lang="ts">
  import type { Tab } from './fragments/tabs.svelte'
  import {
    Button,
    Card,
    CardBody,
    CardFooter,
    CardHeader,
    CardTitle,
    Collapse,
  } from '@sveltestrap/sveltestrap'
  import T, { _ } from '/src/libs/Translate.svelte'
  import { toast } from '/src/libs/funcs'
  import Loading from '/src/Starr/loading.svelte'
  import Paginate from './fragments/paginate.svelte'
  import { conf, type Instance, type StarrApp } from '/src/libs/config'
  import Fa from 'svelte-fa'
  import { faCaretDown, faCaretUp } from '@fortawesome/free-solid-svg-icons'
  import { setContext, untrack } from 'svelte'
  import ColumnsMenu from './fragments/columnsMenu.svelte'
  import type { ColumnsHost } from './columnsHost'
  import type { ColumnOption } from './columns'
  let {
    starrApp,
    instance = $bindable(),
    tab = $bindable(),
    showTitle,
    updating = $bindable(),
    mutating = $bindable(false),
    hidden = $bindable(),
  } = $props()

  let rawOpen = $state(false)
  let info: any = $state(undefined)
  let loadError = $state('')
  let prevTabId = $state(tab?.id ?? '')
  let prevInstance = $state(instanceFingerprint(instance))
  // These are only used for pageable content.
  let page = $state(1)
  let pages = $state(1)
  let pageSize = $state(10)
  let sortKey = $state('date')
  let sortDir: boolean = $state(false)
  let loadSeq = 0
  const columnsHost: ColumnsHost = $state({
    tab: '',
    options: [] as ColumnOption[],
    visible: {},
    toggle: () => {},
  })
  setContext('columnsHost', columnsHost)
  let tabId = $derived(tab?.id ?? '')
  let instanceKey = $derived(instanceFingerprint(instance))
  let infoReady = $derived.by(() => infoMatchesTab(info, tab))

  // Reload whenever the selected tool or instance changes. Track tab.id rather
  // than the tab object so a menu click always starts a new request.
  $effect(() => {
    const currentTabId = tabId
    const currentInstanceKey = instanceKey
    const isHidden = hidden
    if (currentTabId && currentInstanceKey && !isHidden) {
      // Keep loaded tool state when returning from Config or DB Tools.
      // Tab and instance changes still reload because update() tracks those.
      untrack(() => update(!info))
    }
  })

  function infoMatchesTab(data: any, current: Tab | undefined): boolean {
    if (!data || !current) return false
    if (current.pageData) return Array.isArray(data.records)
    if (
      current.id == 'Naming' ||
      current.id == 'MediaManagement' ||
      current.id == 'SystemStatus'
    ) {
      return typeof data == 'object' && data !== null && !Array.isArray(data)
    }
    return Array.isArray(data)
  }

  function instanceFingerprint(inst: Instance | undefined): string {
    if (!inst) return ''
    return JSON.stringify([
      inst.Name,
      inst.URL,
      inst.Key,
      inst.User,
      inst.Pass,
      inst.SSL,
      inst.Form,
      inst.Timeout,
      inst.DBPath,
    ])
  }

  async function update(force: boolean | CustomEvent) {
    if (instance === undefined || !tab) return
    const fingerprint = instanceFingerprint(instance)
    const tabChanged = prevTabId !== tab.id
    if (prevInstance === fingerprint && !tabChanged && force !== true) return

    const seq = ++loadSeq
    const requestTab = tab
    const requestInstance = instance
    prevTabId = requestTab.id
    if (tabChanged) {
      page = 1
      sortKey = 'date'
      sortDir = false
    }
    updating = true
    info = undefined
    loadError = ''

    if (requestTab.pageData) {
      await requestTab
        .pageData(
          requestInstance,
          pageSize,
          page,
          sortKey,
          sortDir ? 'ascending' : 'descending',
        )
        .then(
          (rep: any) => {
            if (seq !== loadSeq) return
            info = rep
            prevInstance = fingerprint
            pages = Math.ceil(info.totalRecords / info.pageSize)
          },
          (err: any) => {
            if (seq !== loadSeq) return
            loadError = String(err)
            toast('error', err)
          },
        )
    } else if (requestTab.data) {
      await requestTab.data(requestInstance).then(
        (rep: any) => {
          if (seq !== loadSeq) return
          info = rep
          prevInstance = fingerprint
        },
        (err: any) => {
          if (seq !== loadSeq) return
          loadError = String(err)
          toast('error', err)
        },
      )
    }

    if (seq !== loadSeq) return
    updating = false
  }
</script>

<Card color={$conf.Dark ? 'secondary' : 'light'} class="mt-1">
  {#if showTitle || columnsHost.options.length}
    <CardHeader class="d-flex align-items-center justify-content-between gap-2">
      {#if showTitle}
        <CardTitle class="mb-0">{$_('instances.' + tab.id)}</CardTitle>
      {:else}
        <span></span>
      {/if}
      {#if columnsHost.options.length}
        <ColumnsMenu
          options={columnsHost.options}
          visible={columnsHost.visible}
          ontoggle={columnsHost.toggle} />
      {/if}
    </CardHeader>
  {/if}

  <CardBody>
    {#key tab.id}
      {#if infoReady}
        <div id="container" class={$conf.Dark ? 'dark-mode' : ''}>
          <!-- We have all the pieces we need. Load the selected tab's component. -->
          {#if !tab.pageData}
            {const TabComponent = $derived(tab.component)}
            <TabComponent {instance} {tab} bind:info bind:updating bind:mutating />
          {:else}<!-- tab is pagable-->
            {const TabComponent = $derived(tab.component)}
            <TabComponent
              {instance}
              {tab}
              bind:info
              bind:updating
              bind:mutating
              bind:sortKey
              bind:sortDir
              onupdate={() => update(true)} />
            <Paginate
              {updating}
              {pages}
              bind:pageSize
              bind:page
              records={info.records.length}
              total={info.totalRecords}
              onupdate={() => update(true)} />
          {/if}
        </div>
      {/if}
    {/key}
    <!-- show raw data button for dev mode -->
    <Collapse isOpen={$conf.DevMode}>
      <hr />
      <Button size="sm" onclick={() => (rawOpen = !rawOpen)} class="mb-1">
        Raw Data <Fa icon={rawOpen ? faCaretDown : faCaretUp} />
      </Button>
      <Card color="secondary">
        <Collapse isOpen={rawOpen}>
          <code><pre>{JSON.stringify(info, null, 3)}</pre></code>
        </Collapse>
      </Card>
    </Collapse>
    {#if !instance || instance.URL == ''}
      <Card body color="danger">
        <T
          id="instances.NoURLConfigured"
          {starrApp}
          name={instance ? instance.Name : '***'} />
      </Card>
    {:else if loadError}
      <Card body color="danger">
        <T id="instances.LoadFailed" {starrApp} />
        <div class="mt-2">{loadError}</div>
        <Button class="mt-2" size="sm" color="light" onclick={() => update(true)}>
          {$_('words.Retry')}
        </Button>
      </Card>
    {:else if !infoReady}
      <Loading />
    {/if}
  </CardBody>

  {#if instance && instance.URL}
    <CardFooter><code>{instance.URL}</code></CardFooter>
  {/if}
</Card>

<style>
  #container :global(.link) {
    cursor: pointer;
    text-decoration: underline;
    color: rgb(19, 87, 87);
  }

  #container.dark-mode :global(.link) {
    color: rgb(31, 144, 144);
  }
</style>
