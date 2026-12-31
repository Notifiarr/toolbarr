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
  let { starrApp, hidden = $bindable(false) }: { starrApp: StarrApp; hidden?: boolean } =
    $props()

  let tabs = $derived.by(() => {
    const items: { title: string; target: typeof Migrator }[] = []
    if (starrApp != 'Prowlarr')
      items.push({ title: 'instances.FilesystemPathsMigrator', target: Migrator })
    return items
  })
  let selectedTool = $state('')
  let activeTab = $derived(tabs.find(tab => tab.title === selectedTool) ?? tabs[0])
  let showTitle = $state(true)
  let selectedName = $state('')
  let instances = $derived($conf.Instances[starrApp] ?? [])
  let instance = $derived(
    instances.find(item => item.Name === selectedName) ??
      instances[$conf.Instance[starrApp]],
  )

  $effect(() => {
    if (!tabs.some(tab => tab.title === selectedTool)) selectedTool = tabs[0]?.title ?? ''
  })
  $effect(() => {
    if (!instances.some(item => item.Name === selectedName)) {
      selectedName = instances[$conf.Instance[starrApp]]?.Name ?? ''
    }
  })
</script>

<Accordion>
  <!-- This is the page title. It's collapsible. -->
  <AccordionItem active ontoggle={() => (showTitle = !showTitle)}>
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
        bind:value={selectedName}>
        {#if instances.length}
          {#each instances as i (i.Name)}
            <option value={i.Name}>{i.Name}: {i.URL}</option>
          {/each}
        {:else}
          <option disabled>- {$_('instances.noInstancesConfigured')} -</option>
        {/if}
      </Input>
    </InputGroup>
  </AccordionItem>
</Accordion>

{#if activeTab}
  <!-- Display the selected tool, pass in selected instance. -->
  {const Tool = $derived(activeTab.target)}
  <Tool {instance} {starrApp} {showTitle} />
{/if}

<style>
  .accordian-header {
    margin-bottom: 0 !important;
  }
</style>
