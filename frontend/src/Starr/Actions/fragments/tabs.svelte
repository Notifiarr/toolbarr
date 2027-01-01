<script module lang="ts">
  import type { StarrApp } from '/src/libs/config'
  import type { Component } from 'svelte'
  import appProfiles from '../AppProfiles.svelte'
  import indexers from '../Indexers.svelte'
  import downloadClients from '../DownloadClients.svelte'
  import importLists from '../ImportLists.svelte'
  import customFilters from '../CustomFilters.svelte'
  import blockList from '../BlockLists.svelte'
  import qualityProfiles from '../QualityProfiles.svelte'
  import naming from '../Naming.svelte'
  import mediaManagement from '../MediaManagement.svelte'
  import systemStatus from '../SystemStatus.svelte'
  import customFormats from '../CustomFormats.svelte'
  import history from '../History.svelte'
  import {
    AppProfiles,
    Indexers,
    Downloaders,
    ImportLists,
    CustomFilters,
    BlockList,
    QualityProfiles,
    GetNaming,
    GetMediaManagement,
    SystemStatus,
    CustomFormats,
    History,
  } from '/wailsjs/go/starrs/Starrs'

  export type Tab = {
    data?: (instance: any) => Promise<any>
    pageData?: (
      instance: any,
      pageSize: number,
      page: number,
      sortKey: string,
      sortDir: string,
    ) => Promise<any>
    id: string
    component?: Component
  }

  // All apps have these tabs.
  const commonTabs: Tab[] = [
    { data: Indexers, id: 'Indexers', component: indexers },
    { data: Downloaders, id: 'DownloadClients', component: downloadClients },
    { pageData: History, id: 'History', component: history },
  ]

  // Everything but Prowlarr.
  const starrTabs = commonTabs.concat([
    { pageData: BlockList, id: 'BlockLists', component: blockList },
    { data: QualityProfiles, id: 'QualityProfiles', component: qualityProfiles },
    { data: ImportLists, id: 'ImportLists', component: importLists },
    { data: GetNaming, id: 'Naming', component: naming },
    { data: GetMediaManagement, id: 'MediaManagement', component: mediaManagement },
    { data: SystemStatus, id: 'SystemStatus', component: systemStatus },
  ])

  const formatTabs = starrTabs.concat([
    { data: CustomFormats, id: 'CustomFormats', component: customFormats },
  ])

  const tabs = {
    Lidarr: formatTabs,
    Prowlarr: commonTabs.concat([
      { data: AppProfiles, id: 'AppProfiles', component: appProfiles },
      { data: CustomFilters, id: 'CustomFilters', component: customFilters },
      { data: SystemStatus, id: 'SystemStatus', component: systemStatus },
    ]),
    Radarr: formatTabs,
    Readarr: starrTabs,
    Sonarr: formatTabs,
    Whisparr: formatTabs,
  }

  // So consumers can find the start page.
  export const startTab = commonTabs[0]
</script>

<script lang="ts">
  import T, { _ } from '../../../libs/Translate.svelte'
  import { Fade, Nav, NavItem, NavLink } from '@sveltestrap/sveltestrap'
  let {
    starrApp,
    showTitle = false,
    mutating = $bindable(false),
    tab = $bindable(),
    fill = false,
    pills = false,
    vertical = false,
  }: {
    starrApp: StarrApp
    showTitle?: boolean
    mutating: boolean
    tab: Tab
    fill?: boolean
    pills?: boolean
    vertical?: boolean
  } = $props()

  function changeTab(e: MouseEvent, newTab: Tab) {
    e.preventDefault()
    if (!mutating && tab?.id != newTab.id) tab = newTab
  }
</script>

<div id="container">
  <Nav {fill} {pills} {vertical}>
    <Fade isOpen={showTitle}>
      <NavItem>
        <NavLink class="title" disabled>
          <h6 class="text-center text-primary">
            <strong> &nbsp; <T id="instances.AppMenu" {starrApp} /> &nbsp; </strong>
          </h6>
        </NavLink>
      </NavItem>
    </Fade>

    {#each tabs[starrApp] as thisTab}
      <NavItem>
        <NavLink
          class="nav-link"
          active={tab?.id == thisTab.id}
          onclick={e => {
            changeTab(e, thisTab)
          }}
          href="/">
          {@html $_('instances.' + thisTab.id)}
        </NavLink>
      </NavItem>
    {/each}
  </Nav>
</div>

<style>
  #container :global(.nav-link) {
    white-space: nowrap;
    padding: 5px 18px 5px 18px;
    font-weight: bold;
  }

  #container :global(.title) {
    text-decoration: underline;
    text-decoration-style: wavy;
  }
</style>
