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
  import { untrack } from 'svelte'
  let {
    starrApp,
    instance = $bindable(),
    tab = $bindable(),
    showTitle,
    updating = $bindable(),
    hidden = $bindable(),
  } = $props()

  let rawOpen = $state(false)
  let info: any = $state(undefined)
  let loadError = $state('')
  let prevTab = $state(tab)
  let prevInstance = $state(instanceFingerprint(instance))
  // These are only used for pageable content.
  let page = $state(1)
  let pages = $state(1)
  let pageSize = $state(10)
  let sortKey = $state('date')
  let sortDir: boolean = $state(false)
  let loadSeq = 0
  let infoReady = $derived.by(() => {
    if (!info) return false
    if (tab?.pageData) return Array.isArray(info.records)
    return Array.isArray(info) || (typeof info == 'object' && info !== null)
  })

  // update info when tab or instance changes.
  $effect(() => {
    const currentTab = tab
    const currentInstance = instance
    const isHidden = hidden
    if (currentTab && currentInstance && !isHidden) untrack(() => update(!info))
  })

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
    if (instance === undefined) return
    const fingerprint = instanceFingerprint(instance)
    if (prevInstance === fingerprint && prevTab === tab && force !== true) return

    const seq = ++loadSeq
    const requestTab = tab
    const requestInstance = instance
    const retrying = force === true && (!!loadError || !info)
    prevTab = requestTab
    if (!force || retrying) updating = true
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
  {#if showTitle}
    <CardHeader>
      <CardTitle class="mb-0">{$_('instances.' + tab.id)}</CardTitle>
    </CardHeader>
  {/if}

  <CardBody>
    {#if infoReady}
      <div id="container" class={$conf.Dark ? 'dark-mode' : ''}>
        <!-- We have all the pieces we need. Load the selected tab's component. -->
        {#if !tab.pageData}
          {const TabComponent = $derived(tab.component)}
          <TabComponent {instance} {tab} bind:info bind:updating />
        {:else}<!-- tab is pagable-->
          {const TabComponent = $derived(tab.component)}
          <TabComponent
            {instance}
            {tab}
            bind:info
            bind:updating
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
