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
    FormGroup,
    Input,
    InputGroup,
    InputGroupText,
    Row,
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

  function viewportWidth() {
    // WKWebView on macOS can report a stale innerWidth during resize.
    return document.documentElement.clientWidth || window.innerWidth
  }

  let width = $state(viewportWidth())
  let small = $derived(width < 1200)

  function updateWidth() {
    width = viewportWidth()
    if (width < 1200) menuOpen = true
  }

  $effect(() => {
    updateWidth()
    const onResize = () => {
      updateWidth()
      requestAnimationFrame(updateWidth)
      setTimeout(updateWidth, 50)
    }
    window.addEventListener('resize', onResize)
    const observer = new ResizeObserver(onResize)
    observer.observe(document.documentElement)
    return () => {
      window.removeEventListener('resize', onResize)
      observer.disconnect()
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

    <!-- Display the nav links in the accordion header when the screen is small. -->
    {#if small}
      <Tabs bind:tab fill pills {starrApp} {mutating} />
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
        {#if menuOpen}
          <div class="left">
            <Card color={$conf.Dark ? 'dark' : 'secondary'}>
              <Tabs bind:tab showTitle vertical pills {starrApp} {mutating} />
            </Card>
          </div>
        {/if}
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
