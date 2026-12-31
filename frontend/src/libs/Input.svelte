<script lang="ts">
  import { Badge, Input, InputGroupText, Tooltip } from '@sveltestrap/sveltestrap'
  import type { TooltipPlacement } from '@sveltestrap/sveltestrap/dist/Tooltip/Tooltip'
  import type { InputType } from '@sveltestrap/sveltestrap/src/shared'
  import { toast, onOnce } from '/src/libs/funcs'
  import { SaveConfigItem } from '/wailsjs/go/app/App'
  import { conf, type AppConfig } from '/src/libs/config'
  import { _ } from '/src/libs/Translate.svelte'
  import { untrack } from 'svelte'

  let {
    type,
    id,
    readonly = false,
    disabled = false,
    locked = false,
    noreload = false,
    notoast = false,
    tooltip = $_('configtooltip.' + id),
    placement = $bindable(undefined),
    value = $bindable(undefined),
    onupdate = undefined,
    onchange = undefined,
    onerror = undefined,
    children = undefined,
  }: {
    type?: InputType
    id: string
    readonly?: boolean
    disabled?: boolean
    locked?: boolean
    noreload?: boolean
    notoast?: boolean
    tooltip?: string
    placement?: TooltipPlacement
    value?: any
    onupdate?: (detail: { val: any }) => void
    onchange?: (detail: { val: any }) => void
    onerror?: (detail: { val: any }) => void
    children?: any
  } = $props()

  placement = placement ? placement : 'top'

  let valid: boolean | undefined = $state()
  let timer: number | undefined = $state()
  let input: any = $state()
  let last: any = $state()

  $effect(() => {
    const current = value
    const confValue = $conf[id as keyof AppConfig]
    if (current == undefined) {
      untrack(() => {
        value = last = confValue
      })
    } else if (current != last) {
      untrack(() => {
        clearInterval(timer)
        last = current
        onupdate?.({ val: current })
        SaveConfigItem(id, current, !noreload).then(saved, failed)
      })
    }
  })

  function saved(resp: any) {
    valid = true
    if ($conf[id as keyof AppConfig] !== undefined) {
      $conf[id as keyof AppConfig] = value as never
    }

    timer = onOnce(() => {
      valid = undefined
    }, 5)
    onchange?.({ val: value })
    if (!notoast) toast('success', resp.Msg, $_('words.CONFIG'))
    if (notoast && $conf.DevMode)
      toast('warning', resp.Msg, $_('words.CONFIG') + ' (' + $_('words.debug') + ')')
  }

  function failed(err: string) {
    valid = false
    toast('error', err, $_('configvalues.CONFIGERROR'), 9)
    onerror?.({ val: value })
  }

  export function update(val: any) {
    value = val
  }
</script>

{#if tooltip != 'configtooltip.' + id && tooltip != ''}
  <Tooltip target={id.replace(/([.:])/g, '\\$1')} {placement}>{tooltip}</Tooltip>
{/if}
{#if value != undefined}
  {#if $_('configinput.' + id) != 'configinput.' + id}
    <InputGroupText class="setting-name">{$_('configinput.' + id)}</InputGroupText>
  {/if}
  <Input
    class="setting-input"
    bind:this={input}
    {type}
    {id}
    {disabled}
    invalid={valid == false}
    {valid}
    readonly={readonly || locked}
    bind:checked={value}
    bind:value>
    {@render children?.()}
  </Input>
{:else}
  <Badge color="danger">ID '{id}' has no value in config.</Badge>
{/if}
