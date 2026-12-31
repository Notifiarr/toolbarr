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
    Col,
    Collapse,
    FormGroup,
    Input,
    InputGroup,
    InputGroupText,
    Row,
  } from '@sveltestrap/sveltestrap'
  let { starrApp, hidden = $bindable() } = $props()

  let updating = $state(false)
  let menuOpen = $state(true)
  let showTitle = $state(true)
  let tab = $state(startTab)

  let selectedName = $state('')
  let instances = $derived($conf.Instances[starrApp] ?? [])
  let instance = $derived(
    instances.find(item => item.Name === selectedName) ??
      instances[$conf.Instance[starrApp]],
  )
  $effect(() => {
    if (!instances.some(item => item.Name === selectedName)) {
      selectedName = instances[$conf.Instance[starrApp]]?.Name ?? ''
    }
  })

  let width = $state(0)
  let small = $derived(width < 1200)
  $effect(() => {
    if (small) menuOpen = true
  })
</script>

<svelte:window bind:innerWidth={width} />

<Accordion>
  <AccordionItem active ontoggle={() => (showTitle = !showTitle)}>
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
        <InputGroupText class="setting-name">{$_('words.Instance')}</InputGroupText>
        <Input
          invalid={!instance || !instance.URL}
          type="select"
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
    </FormGroup>

    <!-- Display the nav links in the accordion header when the screen is small. -->
    {#if small}
      <Tabs bind:tab fill pills {starrApp} {updating} />
    {/if}
  </AccordionItem>
</Accordion>

<Row>
  <div class="container">
    <Col xs="12">
      {#if !small}
        <!-- this creates a toggler-caret that closes/opens the left side nav link menu -->
        <a
          href="/"
          onclick={e => {
            e.preventDefault()
            menuOpen = !menuOpen
          }}>
          <Fa class="toggle" pull="left" icon={menuOpen ? faCaretRight : faCaretLeft} />
        </a>
        <!-- Display the nav links in the side bar when the screen is not small. -->
        <div class="left">
          <Collapse horizontal isOpen={menuOpen}>
            <Card color={$conf.Dark ? 'dark' : 'secondary'}>
              <Tabs bind:tab showTitle vertical pills {starrApp} {updating} />
            </Card>
          </Collapse>
        </div>
      {/if}
      <div class="right">
        <!-- Display the selected tool, pass in selected instance. -->
        <Action bind:updating {starrApp} {showTitle} {tab} {hidden} {instance} />
      </div>
    </Col>
  </div>
</Row>

<style>
  .container :global(.toggle) {
    margin-top: -4px;
    margin-left: -6px;
    margin-right: -2px;
  }

  .container {
    display: flex;
  }

  .left {
    margin-top: 1px;
    margin-right: 2px;
    float: left;
    width: max-content;
  }

  .right {
    flex-grow: 1;
  }

  .accordian-header {
    margin-bottom: 0 !important;
  }
</style>
