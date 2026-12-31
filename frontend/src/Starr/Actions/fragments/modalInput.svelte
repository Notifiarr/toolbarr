<script lang="ts">
  import { _ } from '/src/libs/Translate.svelte'
  import Fa from 'svelte-fa'
  import { faGroupArrowsRotate } from '@fortawesome/free-solid-svg-icons'
  import {
    Button,
    Input,
    InputGroup,
    InputGroupText,
    Tooltip,
  } from '@sveltestrap/sveltestrap'
  import type { InputType } from '@sveltestrap/sveltestrap'
  let {
    info = $bindable(),
    form = $bindable(),
    idx,
    field,
    applyAll = '',
    desc = '',
    name = '',
    starrApp = undefined,
    type,
    disabled = false,
    children = undefined,
  } = $props()

  const vals = { values: { starrApp: starrApp } }
  let tooltip = $derived(desc ? $_(desc, vals) : $_(`instances.${field}Desc`, vals))
  let title = $derived(name ? $_(name) : $_(`instances.${field}Title`))

  function applyToAll(field: string, idx: number) {
    for (const listID in form) {
      form[listID][field] = form[idx][field]
    }
  }

  let input: any = $state()
  let button: any = $state()
</script>

{#if form[idx][field] !== undefined}
  {#if `instances.${field}Desc` != tooltip}
    <Tooltip target={input}>{tooltip}</Tooltip>
  {/if}

  <div id="input" bind:this={input}>
    <InputGroup>
      <InputGroupText class="setting-name">{title}</InputGroupText>
      <Input
        invalid={form[idx][field] != info[idx][field]}
        bind:value={form[idx][field]}
        type={type == 'checkbox' ? 'select' : type}
        {disabled}>
        {#if type == 'checkbox'}
          <option value={true}>{$_('configvalues.Enabled')}</option>
          <option value={false}>{$_('configvalues.Disabled')}</option>
        {/if}
        {@render children?.()}
      </Input>

      {#if applyAll}
        <Tooltip target={button}>{applyAll}</Tooltip>
        <span bind:this={button}>
          <Button
            onclick={() => {
              applyToAll(field, idx)
            }}>
            <Fa primaryColor="darkCyan" icon={faGroupArrowsRotate} />
          </Button>
        </span>
      {/if}
    </InputGroup>
  </div>
{/if}

<style>
  #input :global(.setting-name) {
    min-width: max-content !important;
    width: 160px !important;
  }
</style>
