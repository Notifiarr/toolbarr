<script lang="ts">
  import type { Tab } from './fragments/tabs.svelte'
  import {
    Alert,
    Button,
    Card,
    Collapse,
    FormGroup,
    Input,
    InputGroup,
    InputGroupText,
  } from '@sveltestrap/sveltestrap'
  import { toast } from '/src/libs/funcs'
  import { _ } from '/src/libs/Translate.svelte'
  import Fa from 'svelte-fa'
  import { faCircleInfo } from '@fortawesome/free-solid-svg-icons'
  import { slide } from 'svelte/transition'
  import {
    cloneConfig,
    coerceConfig,
    fieldHelpText,
    fieldLabel,
    optionsFor,
    optionsWithCurrent,
    orderedKeys,
  } from './configFields'
  import {
    ExportMediaManagement,
    ExportNaming,
    ImportMediaManagement,
    ImportNaming,
    UpdateMediaManagement,
    UpdateNaming,
  } from '/wailsjs/go/starrs/Starrs'
  import { onDestroy } from 'svelte'
  import type { Instance } from '/src/libs/config'

  let {
    info = $bindable(),
    instance = $bindable(),
    tab = $bindable(),
    updating = $bindable(),
    mutating = $bindable(false),
  } = $props()

  const initial = coerceConfig(cloneConfig(info), cloneConfig(info))
  let form = $state(initial)
  let saved = $state(JSON.stringify(initial))
  let goodMsg = $state('')
  let badMsg = $state('')
  let help = $state('')
  let dirty = $derived(JSON.stringify(coerceConfig(form, cloneConfig(info))) !== saved)
  let alive = true
  onDestroy(() => {
    alive = false
  })

  function instanceKey(inst: Instance | undefined): string {
    if (!inst) return ''
    return JSON.stringify([inst.App, inst.Name, inst.URL, inst.Key])
  }

  function stillCurrent(requestKey: string) {
    return alive && instanceKey(instance) == requestKey
  }
  let fields = $derived(
    orderedKeys(
      instance?.App,
      tab?.id,
      Object.keys(form).filter(key => {
        if (key == 'id' || key == 'pathsDefaultStatic') return false
        if (
          key == 'customColonReplacementFormat' &&
          form.colonReplacementFormat != 5 &&
          form.colonReplacementFormat != '5'
        ) {
          return false
        }
        return true
      }),
    ),
  )

  function fieldOptions(key: string) {
    return optionsWithCurrent(optionsFor(instance?.App, key), form[key])
  }

  function toggleHelp(key: string) {
    help = help == key ? '' : key
  }

  $effect(() => {
    const next = cloneConfig(info)
    const coerced = coerceConfig(next, next)
    form = coerced
    saved = JSON.stringify(coerced)
  })

  function payload() {
    return coerceConfig(form, cloneConfig(info))
  }

  function setBusy(busy: boolean) {
    updating = busy
    mutating = busy
  }

  async function save() {
    const requestKey = instanceKey(instance)
    const requestInstance = instance
    setBusy(true)
    goodMsg = badMsg = ''
    const update = tab.id == 'Naming' ? UpdateNaming : UpdateMediaManagement
    await update(requestInstance, payload()).then(
      (resp: any) => {
        if (!stillCurrent(requestKey)) return
        info = resp.Data
        goodMsg = resp.Msg
        toast('success', resp.Msg)
      },
      (err: string) => {
        if (!stillCurrent(requestKey)) return
        badMsg = err
        toast('error', err)
      },
    )
    if (!stillCurrent(requestKey)) return
    setBusy(false)
  }

  async function exportConfig() {
    const requestKey = instanceKey(instance)
    const requestInstance = instance
    setBusy(true)
    goodMsg = badMsg = ''
    const exportFile = tab.id == 'Naming' ? ExportNaming : ExportMediaManagement
    await exportFile(requestInstance).then(
      (msg: string) => {
        if (!stillCurrent(requestKey)) return
        if (msg != '') {
          goodMsg = msg
          toast('success', msg)
        }
      },
      (err: string) => {
        if (!stillCurrent(requestKey)) return
        badMsg = err
        toast('error', err)
      },
    )
    if (!stillCurrent(requestKey)) return
    setBusy(false)
  }

  async function importConfig() {
    const requestKey = instanceKey(instance)
    const requestInstance = instance
    setBusy(true)
    goodMsg = badMsg = ''
    const importFile = tab.id == 'Naming' ? ImportNaming : ImportMediaManagement
    await importFile(requestInstance).then(
      (resp: any) => {
        if (!stillCurrent(requestKey)) return
        if (resp && resp.Data) {
          form = coerceConfig(
            { ...cloneConfig(info), ...cloneConfig(resp.Data) },
            cloneConfig(info),
          )
          goodMsg = resp.Msg
          toast('success', resp.Msg)
        }
      },
      (err: string) => {
        if (!stillCurrent(requestKey)) return
        badMsg = err
        toast('error', err)
      },
    )
    if (!stillCurrent(requestKey)) return
    setBusy(false)
  }
</script>

<p>{$_('instances.ConfigFormHelp')}</p>

<div id="config-form">
  {#each fields as key (key)}
    <FormGroup>
      <InputGroup>
        {#if fieldHelpText(key)}
          <Button
            color="secondary"
            outline
            type="button"
            aria-expanded={help == key}
            aria-label={$_('words.HelpFor', { values: { name: fieldLabel(key) } })}
            onclick={() => toggleHelp(key)}>
            <Fa icon={faCircleInfo} />
          </Button>
        {/if}
        <InputGroupText class="setting-name" id={'cfg-' + key}>
          {fieldLabel(key)}
        </InputGroupText>
        {#if typeof cloneConfig(info)[key] == 'boolean'}
          <Input
            type="select"
            bind:value={form[key]}
            disabled={updating}
            aria-labelledby={'cfg-' + key}>
            <option value={true}>{$_('configvalues.Enabled')}</option>
            <option value={false}>{$_('configvalues.Disabled')}</option>
          </Input>
        {:else if fieldOptions(key)}
          <Input
            type="select"
            bind:value={form[key]}
            disabled={updating}
            aria-labelledby={'cfg-' + key}>
            {#each fieldOptions(key) ?? [] as option (String(option.value))}
              <option value={option.value}>{option.label}</option>
            {/each}
          </Input>
        {:else if typeof form[key] == 'number'}
          <Input
            type="number"
            bind:value={form[key]}
            disabled={updating}
            aria-labelledby={'cfg-' + key} />
        {:else}
          <Input
            type="text"
            bind:value={form[key]}
            disabled={updating}
            aria-labelledby={'cfg-' + key} />
        {/if}
      </InputGroup>
      {#if help == key}
        <div transition:slide>
          <Card body class="mt-1 mb-0" color="warning" outline>
            {fieldHelpText(key)}
          </Card>
        </div>
      {/if}
    </FormGroup>
  {/each}
</div>

<Collapse isOpen={goodMsg != ''}>
  <Alert class="mt-2" color="success" fade={false}>{goodMsg}</Alert>
</Collapse>
<Collapse isOpen={badMsg != ''}>
  <Alert class="mt-2" color="danger" fade={false}>{badMsg}</Alert>
</Collapse>

<div class="mt-2">
  <Button color="success" disabled={updating || !dirty} onclick={save}>
    {$_('words.Save')}
  </Button>
  <Button color="secondary" disabled={updating} onclick={exportConfig}>
    {$_('words.Export')}
  </Button>
  <Button color="warning" disabled={updating} onclick={importConfig}>
    {$_('instances.ImportFile')}
  </Button>
</div>

<style>
  #config-form :global(.setting-name) {
    min-width: 22rem !important;
    width: 22rem !important;
    max-width: 22rem !important;
    white-space: normal;
  }

  #config-form :global(.mb-3) {
    margin-bottom: 3px !important;
  }
</style>
