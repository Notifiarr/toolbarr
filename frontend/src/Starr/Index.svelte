<script lang="ts">
  import { TabContent, TabPane } from '@sveltestrap/sveltestrap'
  import Actions from './Actions/Index.svelte'
  import Config from './Config/Index.svelte'
  import Database from './Database/Index.svelte'
  import { _ } from '/src/libs/Translate.svelte'
  import BackgroundLogo from '/src/libs/BackgroundLogo.svelte'
  import type { StarrApp } from '/src/libs/config'
  let { starrApp, hidden = $bindable(true) } = $props()

  // Keep track of the active tab. sveltestrap still dispatches a legacy `tab`
  // event, which Svelte 5 does not deliver here, so watch the active nav link.
  let tab: string | number = $state('Config')
  let root: HTMLDivElement | undefined = $state()
  const tabIds = $derived(
    starrApp == 'Prowlarr' ? ['Config', 'Actions'] : ['Config', 'Actions', 'Database'],
  )
  $effect(() => {
    if (!root) return
    const sync = () => {
      const links = [...root!.querySelectorAll('.nav-tabs .nav-link')]
      const idx = links.findIndex(link => link.classList.contains('active'))
      if (idx >= 0) tab = tabIds[idx]
    }
    sync()
    const observer = new MutationObserver(sync)
    observer.observe(root, {
      subtree: true,
      attributes: true,
      attributeFilter: ['class'],
    })
    return () => observer.disconnect()
  })
</script>

<BackgroundLogo {hidden} url="starr">
  <div class="container" bind:this={root}>
    <TabContent>
      <TabPane tabId="Config" tab={$_('words.Config')} active>
        <Config {starrApp} />
      </TabPane>
      <TabPane tabId="Actions" tab={$_('words.Actions')}></TabPane>
      {#if starrApp != 'Prowlarr'}
        <TabPane tabId="Database">
          {#snippet tab()}{@html $_('instances.DBTools')}{/snippet}
        </TabPane>
      {/if}
    </TabContent>
    {#if tab == 'Actions'}
      <Actions hidden={false} {starrApp} />
    {/if}
    {#if tab == 'Database'}
      <Database hidden={false} {starrApp} />
    {/if}
  </div>
</BackgroundLogo>

<style>
  .container :global(.superbadge) {
    vertical-align: top;
    font-size: 9px;
  }

  .container :global(.setting-name) {
    min-width: max-content;
    width: 25%;
    max-width: 160px;
  }

  .container :global(.tab-pane) {
    margin-top: 3px;
    width: 100%;
  }
</style>
