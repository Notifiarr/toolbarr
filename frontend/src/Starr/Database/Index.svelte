<script lang="ts">
  import Applogo from '/src/libs/Applogo.svelte'
  import {
    Accordion,
    AccordionItem,
    Badge,
    Input,
    InputGroup,
    InputGroupText,
  } from '@sveltestrap/sveltestrap'
  import type { StarrApp } from '/src/libs/config'
  import { conf } from '/src/libs/config'
  import T, { _ } from '/src/libs/Translate.svelte'
  import Migrator from './Migrator/Index.svelte'
  import PurgeHistory from './PurgeHistory.svelte'
  let { starrApp, hidden = $bindable(false) }: { starrApp: StarrApp; hidden?: boolean } =
    $props()

  let tabs = $derived.by(() => {
    const items: { title: string; target: typeof PurgeHistory | typeof Migrator }[] = [
      { title: 'instances.PurgeHistory', target: PurgeHistory },
    ]
    if (starrApp != 'Prowlarr')
      items.push({ title: 'instances.FilesystemPathsMigrator', target: Migrator })
    return items
  })
  let selectedTool = $state('')
  let activeTab = $derived(tabs.find(tab => tab.title === selectedTool) ?? tabs[0])
  let showTitle = $state(true)
  let selectedIndex = $state(-1)
  let instances = $derived($conf.Instances[starrApp] ?? [])
  let instance = $derived(
    instances[Number(selectedIndex)] ?? instances[$conf.Instance[starrApp]],
  )

  $effect(() => {
    if (!tabs.some(tab => tab.title === selectedTool)) selectedTool = tabs[0]?.title ?? ''
  })
  $effect(() => {
    const idx = Number(selectedIndex)
    if (idx < 0 || idx >= instances.length) {
      selectedIndex = $conf.Instance[starrApp] ?? 0
    }
  })
</script>

<Accordion>
  <!-- This is the page title. It's collapsible. -->
  <AccordionItem active on:toggle={() => (showTitle = !showTitle)}>
    {#snippet header()}<span style="width:95%;">
        <Applogo style="float:right" size="25px" app={starrApp} />
        <h4 class="d-inline-block accordian-header">{@html $_('instances.DBTools')}</h4>
        {#if activeTab}<Badge color="primary">{$_(activeTab.title)}</Badge>{/if}
      </span>{/snippet}
    <p><T id="instances.DBToolsSelector" {starrApp} /></p>

    <!-- DB Tool selector menu. -->
    <InputGroup>
      <InputGroupText class="setting-name">{$_('instances.DBTool')}</InputGroupText>
      <Input type="select" bind:value={selectedTool}>
        {#each tabs as tab (tab.title)}
          <option value={tab.title}>{$_(tab.title)}</option>
        {/each}
      </Input>
    </InputGroup>

    <!-- Instance selector menu. -->
    <InputGroup>
      <InputGroupText class="setting-name">{$_('words.Instance')}</InputGroupText>
      <Input
        type="select"
        id="instance"
        invalid={!instance || !instance.DBPath}
        bind:value={selectedIndex}>
        {#if instances.length}
          {#each instances as i, idx (idx)}
            <option value={idx}>{i.Name}: {i.URL}</option>
          {/each}
        {:else}
          <option disabled>- {$_('instances.noInstancesConfigured')} -</option>
        {/if}
      </Input>
    </InputGroup>
  </AccordionItem>
</Accordion>

{#if activeTab && !hidden}
  <!-- Display the selected tool, pass in selected instance. -->
  {const Tool = $derived(activeTab.target)}
  <Tool {instance} {starrApp} {showTitle} />
{/if}

<style>
  .accordian-header {
    margin-bottom: 0 !important;
  }
</style>
