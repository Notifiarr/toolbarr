<script lang="ts">
  import { _ } from '/src/libs/Translate.svelte'
  import { Button, Input, InputGroup, Tooltip } from '@sveltestrap/sveltestrap'
  import type { InputType } from '@sveltestrap/sveltestrap'
  let {
    info = $bindable(),
    form = $bindable(),
    idx,
    field,
    updating = $bindable(),
    type,
    min = 1,
    max = 100,
    disabled = false,
    children = undefined,
  } = $props()

  function edit(editable: boolean) {
    plaintext = !editable
    style = editable ? '' : 'zoom-in'
  }

  let plaintext = $state(true)
  let style = $state('cursor:zoom-in')
  let cell: any = $state()
  let changed = $derived(form[idx][field] != info[idx][field])
</script>

{#if form[idx][field] !== undefined}
  <td bind:this={cell} class={changed ? 'bg-warning' : ''}>
    <div class="{type} p-0">
      {#if type == 'switch'}
        <Input
          disabled={updating || disabled}
          type="switch"
          bind:checked={form[idx][field]} />
      {:else if type == 'text' || type == 'number'}
        <div
          class="link"
          role="link"
          tabindex="-1"
          onfocusout={() => edit(false)}
          onfocusin={() => edit(true)}
          onkeyup={() => edit(true)}
          onclick={() => edit(true)}>
          <Input
            {style}
            {plaintext}
            disabled={updating || disabled}
            invalid={changed}
            {type}
            bind:value={form[idx][field]} />
        </div>
      {:else if type == 'select'}
        <InputGroup size="sm">
          <Input
            disabled={updating || disabled}
            invalid={changed}
            {type}
            bind:value={form[idx][field]}>
            {@render children?.()}
          </Input>
        </InputGroup>
      {:else if type == 'range'}
        <Tooltip target={cell}>{form[idx][field]}</Tooltip>
        <Input
          disabled={updating || disabled}
          bsSize="sm"
          {type}
          {min}
          {max}
          bind:value={form[idx][field]} />
      {:else}
        <Button disabled>'{type}' not supported; add it in tableInput.svelte</Button>
      {/if}
    </div>
  </td>
{/if}

<style>
  .range {
    height: 20px;
    margin-top: -12px !important;
  }

  .switch {
    height: 20px;
    margin-top: -5px !important;
  }

  .select,
  .text {
    /* Smash that input box into the table row. */
    margin: -3px 3px -3px 0px;
  }
</style>
