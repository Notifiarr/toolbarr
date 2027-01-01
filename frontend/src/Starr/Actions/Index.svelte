<script lang="ts">
  import type { Instance, StarrApp } from '/src/libs/config'
  import Applogo from '/src/libs/Applogo.svelte'
  import { conf } from '/src/libs/config'
  import T, { _ } from '/src/libs/Translate.svelte'
  import Action from './action.svelte'
  import Tabs, { startTab } from './fragments/tabs.svelte'
  import Fa from 'svelte-fa'
  import { faCaretLeft, faCaretRight } from '@fortawesome/free-solid-svg-icons'
  import {
    Accordion,
    AccordionItem,
    Badge,
    Card,
    FormGroup,
    Input,
    InputGroup,
    InputGroupText,
  } from '@sveltestrap/sveltestrap'
  let { starrApp, hidden = $bindable() } = $props()

  let updating = $state(false)
  let mutating = $state(false)
  let menuOpen = $state(true)
  let showTitle = $state(true)
  let tab = $state(startTab)

  let selectedIndex = $state(-1)
  let instances = $derived($conf.Instances[starrApp] ?? [])
  let instance = $derived(
    instances[Number(selectedIndex)] ?? instances[$conf.Instance[starrApp]],
  )
  $effect(() => {
    const idx = Number(selectedIndex)
    if (idx < 0 || idx >= instances.length) {
      selectedIndex = $conf.Instance[starrApp] ?? 0
    }
  })
</script>

<Accordion>
  <AccordionItem active on:toggle={() => (showTitle = !showTitle)}>
    <!-- This is the page title. It's collapsible. -->
    {#snippet header()}<span style="width:95%;">
        <Applogo style="float:right" size="25px" app={starrApp} />
        <h4 class="d-inline-block accordian-header">{@html $_('instances.' + tab.id)}</h4>
        {#if instance}<Badge color="primary">{$_(instance.Name)}</Badge>{/if}
      </span>{/snippet}
    <p><T id="instances.ToolsSelector" {starrApp} /></p>

    <!-- Instance selector menu. -->
    <FormGroup>
      <InputGroup>
        <InputGroupText class="setting-name" id="actions-instance">
          {$_('words.Instance')}
        </InputGroupText>
        <Input
          invalid={!instance || !instance.URL}
          type="select"
          disabled={mutating}
          aria-labelledby="actions-instance"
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
    </FormGroup>
  </AccordionItem>
</Accordion>

<div class="actions-layout">
  <!-- this creates a toggler-caret that closes/opens the left side nav link menu -->
  <a
    class="toggle-link"
    href="/"
    onclick={e => {
      e.preventDefault()
      menuOpen = !menuOpen
    }}>
    <Fa class="toggle" icon={menuOpen ? faCaretRight : faCaretLeft} />
  </a>
  {#if menuOpen}
    <div class="left">
      <Card color={$conf.Dark ? 'secondary' : 'light'}>
        <Tabs bind:tab showTitle vertical pills {starrApp} {mutating} />
      </Card>
    </div>
  {/if}
  <div class="right">
    <!-- Display the selected tool, pass in selected instance. -->
    <Action
      bind:updating
      bind:mutating
      {starrApp}
      {showTitle}
      bind:tab
      {hidden}
      {instance} />
  </div>
</div>

<style>
  .actions-layout {
    position: relative;
    display: flex;
  }

  .toggle-link {
    position: absolute;
    left: -12px;
    top: -9px;
    z-index: 1;
    line-height: 1;
  }

  .actions-layout :global(.toggle) {
    display: block;
    font-size: 21px;
    height: 21px;
    width: 21px;
  }

  .left {
    margin-right: 2px;
    width: max-content;
    flex: 0 0 auto;
  }

  .right {
    flex-grow: 1;
    min-width: 0;
  }

  .accordian-header {
    margin-bottom: 0 !important;
  }
</style>
