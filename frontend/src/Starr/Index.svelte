<script lang="ts">
  import { Nav, NavItem, NavLink } from '@sveltestrap/sveltestrap'
  import Actions from './Actions/Index.svelte'
  import Config from './Config/Index.svelte'
  import Database from './Database/Index.svelte'
  import { _ } from '/src/libs/Translate.svelte'
  import BackgroundLogo from '/src/libs/BackgroundLogo.svelte'
  import type { StarrApp } from '/src/libs/config'
  let { starrApp, hidden = $bindable(true) } = $props()

  // Drive the top tabs ourselves so the active nav link follows the selected tab.
  let tab = $state('Config')
  // Mount Actions and Database on first visit, then keep them alive so tab
  // switches do not discard the selected instance, tool, or unsaved edits.
  let actionsReady = $state(false)
  let databaseReady = $state(false)

  function selectTab(e: MouseEvent, next: string) {
    e.preventDefault()
    tab = next
    if (next == 'Actions') actionsReady = true
    if (next == 'Database') databaseReady = true
  }
</script>

<BackgroundLogo {hidden} url="starr">
  <div class="container-fluid">
    <Nav tabs>
      <NavItem>
        <NavLink href="#" active={tab == 'Config'} onclick={e => selectTab(e, 'Config')}>
          {$_('words.Config')}
        </NavLink>
      </NavItem>
      <NavItem>
        <NavLink
          href="#"
          active={tab == 'Actions'}
          onclick={e => selectTab(e, 'Actions')}>
          {$_('words.Actions')}
        </NavLink>
      </NavItem>
      {#if starrApp != 'Prowlarr'}
        <NavItem>
          <NavLink
            href="#"
            active={tab == 'Database'}
            onclick={e => selectTab(e, 'Database')}>
            {@html $_('instances.DBTools')}
          </NavLink>
        </NavItem>
      {/if}
    </Nav>
    <div class="tab-body" style={tab == 'Config' ? '' : 'display:none'}>
      <Config {starrApp} />
    </div>
    {#if actionsReady}
      <div class="tab-body" style={tab == 'Actions' ? '' : 'display:none'}>
        <Actions hidden={tab != 'Actions'} {starrApp} />
      </div>
    {/if}
    {#if databaseReady}
      <div class="tab-body" style={tab == 'Database' ? '' : 'display:none'}>
        <Database hidden={tab != 'Database'} {starrApp} />
      </div>
    {/if}
  </div>
</BackgroundLogo>

<style>
  .container-fluid :global(.superbadge) {
    vertical-align: top;
    font-size: 9px;
  }

  .container-fluid :global(.setting-name) {
    min-width: max-content;
    width: 25%;
    max-width: 160px;
  }

  .tab-body {
    margin-top: 3px;
    width: 100%;
  }
</style>
