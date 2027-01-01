<script lang="ts">
  import type { Tab } from './fragments/tabs.svelte'
  import { Alert, Button, Collapse, Input, Table } from '@sveltestrap/sveltestrap'
  import { toast } from '/src/libs/funcs'
  import { _ } from '/src/libs/Translate.svelte'
  import {
    ExportMediaManagement,
    ExportNaming,
    ImportMediaManagement,
    ImportNaming,
    UpdateMediaManagement,
    UpdateNaming,
  } from '/wailsjs/go/starrs/Starrs'

  let {
    info = $bindable(),
    instance = $bindable(),
    tab = $bindable(),
    updating = $bindable(),
  } = $props()

  const initial = JSON.stringify(info, null, 2)
  let text = $state(initial)
  let saved = $state(initial)
  let parseError = $state('')
  let goodMsg = $state('')
  let badMsg = $state('')
  let rows = $derived.by(() => {
    try {
      const parsed = JSON.parse(text)
      if (!parsed || typeof parsed != 'object' || Array.isArray(parsed)) return []
      return Object.keys(parsed).map(key => ({ key, value: formatValue(parsed[key]) }))
    } catch {
      return []
    }
  })
  let dirty = $derived(text !== saved)

  function formatValue(value: unknown): string {
    if (value === null || value === undefined) return ''
    if (typeof value == 'object') return JSON.stringify(value)
    return String(value)
  }

  function parsedConfig(): any {
    try {
      const parsed = JSON.parse(text)
      if (!parsed || typeof parsed != 'object' || Array.isArray(parsed)) {
        parseError = $_('instances.ConfigJSONObject')
        return undefined
      }
      parseError = ''
      return parsed
    } catch (err) {
      parseError = String(err)
      return undefined
    }
  }

  async function save() {
    const payload = parsedConfig()
    if (!payload) return

    updating = true
    goodMsg = badMsg = ''
    const update = tab.id == 'Naming' ? UpdateNaming : UpdateMediaManagement
    await update(instance, payload).then(
      (resp: any) => {
        info = resp.Data
        text = saved = JSON.stringify(resp.Data, null, 2)
        goodMsg = resp.Msg
        toast('success', resp.Msg)
      },
      (err: string) => {
        badMsg = err
        toast('error', err)
      },
    )
    updating = false
  }

  async function exportConfig() {
    updating = true
    goodMsg = badMsg = ''
    const exportFile = tab.id == 'Naming' ? ExportNaming : ExportMediaManagement
    await exportFile(instance).then(
      (msg: string) => {
        if (msg != '') {
          goodMsg = msg
          toast('success', msg)
        }
      },
      (err: string) => {
        badMsg = err
        toast('error', err)
      },
    )
    updating = false
  }

  async function importConfig() {
    updating = true
    goodMsg = badMsg = ''
    const importFile = tab.id == 'Naming' ? ImportNaming : ImportMediaManagement
    await importFile(instance).then(
      (resp: any) => {
        if (resp && resp.Data) {
          text = JSON.stringify(resp.Data, null, 2)
          goodMsg = resp.Msg
          toast('success', resp.Msg)
        }
      },
      (err: string) => {
        badMsg = err
        toast('error', err)
      },
    )
    updating = false
  }
</script>

<p>{$_('instances.ConfigJSONHelp')}</p>

<Table bordered responsive size="sm">
  <tbody>
    {#each rows as row (row.key)}
      <tr>
        <th class="nowrap">{row.key}</th>
        <td><code>{row.value}</code></td>
      </tr>
    {/each}
  </tbody>
</Table>

<Input type="textarea" rows={12} bind:value={text} disabled={updating} />
{#if parseError}
  <div class="text-danger mt-2">{parseError}</div>
{/if}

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
  .nowrap {
    white-space: nowrap;
  }
</style>
