<script lang="ts">
  import type { Tab } from './tabs.svelte'
  import {
    Alert,
    Button,
    Collapse,
    Fade,
    Tooltip,
    Icon,
    Card,
  } from '@sveltestrap/sveltestrap'
  import Loading from '/src/Starr/loading.svelte'
  import T, { _ } from '/src/libs/Translate.svelte'
  import { toast, count } from '/src/libs/funcs'
  import {
    update,
    remove,
    test,
    exportFile,
    importFile,
    add,
    fixFieldValues,
  } from '../methods'
  import {
    CustomFormats,
    DeleteBlockLists,
    DeleteCustomFormats,
  } from '/wailsjs/go/starrs/Starrs'
  import type { Instance } from '/src/libs/config'
  import ConfigModal from './configModal.svelte'
  import { onDestroy } from 'svelte'
  let {
    instance = $bindable(),
    info = $bindable(),
    form = $bindable(),
    str = $bindable(),
    updating = $bindable(),
    mutating = $bindable(false),
    selected = $bindable(),
    tab = $bindable(),
    noForce = false,
    importable = false,
    onupdate = undefined,
    ondelete = undefined,
  } = $props()
  let badMsg = $state('')
  let goodMsg = $state('')
  let selectedCount = $derived(count(selected))
  let unSaved = $derived(JSON.stringify(form) !== str)
  let button: any = $state()
  let importing: { [key: string]: boolean } = $state({})
  let importData: any = $state(undefined)
  let importForm: any = $state(undefined)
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

  async function showError(idx: number, err: string, requestKey: string) {
    if (!stillCurrent(requestKey)) return
    form[idx] = JSON.parse(JSON.stringify(info[idx]))
    badMsg += `<li>${$_('instances.ErrorMsg', { values: { msg: err } })}</li>`
  }

  function setBusy(busy: boolean) {
    updating = busy
    mutating = busy
  }

  async function updateItems(force: boolean) {
    const requestKey = instanceKey(instance)
    const requestInstance = instance
    toast('info', $_('instances.Updating' + tab.id))
    goodMsg = badMsg = ''
    setBusy(true)

    for (var idx = 0; idx < form.length; idx++) {
      if (JSON.stringify(form[idx]) == JSON.stringify(info[idx])) continue // not changed
      if (noForce) {
        await update[tab.id][requestInstance.App](requestInstance, form[idx], false).then(
          async (resp: any) => {
            if (!stillCurrent(requestKey)) return
            goodMsg += `<li>${$_('instances.SuccessMsg', { values: { msg: resp.Msg } })}</li>`
            form[idx] = JSON.parse(JSON.stringify(resp.Data))
            onupdate?.()
            str = fixFieldValues(form)
          },
          async (err: string) => await showError(idx, err, requestKey),
        )
      } else {
        await update[tab.id][requestInstance.App](requestInstance, form[idx], force).then(
          async (resp: any) => {
            if (!stillCurrent(requestKey)) return
            goodMsg += `<li>${$_('instances.SuccessMsg', { values: { msg: resp.Msg } })}</li>`
            form[idx] = JSON.parse(JSON.stringify(resp.Data))
            onupdate?.()
            str = fixFieldValues(form)
          },
          async (err: string) => await showError(idx, err, requestKey),
        )
      }
    }

    if (!stillCurrent(requestKey)) return
    setBusy(false)
    info = JSON.parse(str)
    Object.keys(selected).forEach(k => (selected[k] = false))
  }

  async function deleteItem() {
    const requestKey = instanceKey(instance)
    const requestInstance = instance
    toast(
      'info',
      $_('instances.Deleting' + tab.id, { values: { count: count(selected) } }),
      '',
      4,
    )
    goodMsg = badMsg = ''
    setBusy(true)

    if (tab.id == 'BlockLists' || tab.id == 'CustomFormats') {
      const bulkDelete = tab.id == 'BlockLists' ? DeleteBlockLists : DeleteCustomFormats
      const ids = info
        .filter((item: any) => selected[item.id])
        .map((item: any) => item.id)
      const submitted = new Set(ids)
      await bulkDelete(requestInstance, ids).then(
        (msg: string) => {
          if (!stillCurrent(requestKey)) return
          goodMsg += `<li>${$_('instances.SuccessMsg', { values: { msg: msg } })}</li>`
          for (var idx = info.length - 1; idx >= 0; idx--) {
            if (!submitted.has(info[idx].id)) continue
            selected[info[idx].id] = false
            form.splice(idx, 1)
            info.splice(idx, 1)
            ondelete?.()
          }
        },
        async (err: string) => {
          if (!stillCurrent(requestKey)) return
          badMsg += `<li>${$_('instances.ErrorMsg', { values: { msg: err } })}</li>`
          if (tab.id == 'CustomFormats') {
            await reloadCustomFormats(requestInstance, requestKey)
          }
        },
      )
    } else {
      for (var idx = info.length - 1; idx >= 0; idx--) {
        if (!selected[info[idx].id]) continue // Not selected.
        selected[info[idx].id] = false
        await remove[tab.id][requestInstance.App](requestInstance, info[idx].id).then(
          (msg: string) => {
            if (!stillCurrent(requestKey)) return
            goodMsg += `<li>${$_('instances.SuccessMsg', { values: { msg: msg } })}</li>`
            selected[info[idx].id] = false
            form.splice(idx, 1)
            info.splice(idx, 1)
            ondelete?.()
          },
          (err: string) => showError(idx, err, requestKey),
        )
      }
    }

    if (!stillCurrent(requestKey)) return
    Object.keys(selected).forEach(k => (selected[k] = false))
    str = fixFieldValues(form)
    setBusy(false)
  }

  async function reloadCustomFormats(requestInstance: Instance, requestKey: string) {
    try {
      const formats = await CustomFormats(requestInstance)
      if (!stillCurrent(requestKey)) return
      info = formats
      form = JSON.parse(JSON.stringify(formats))
    } catch (err) {
      if (!stillCurrent(requestKey)) return
      badMsg += `<li>${$_('instances.ErrorMsg', { values: { msg: String(err) } })}</li>`
    }
  }

  async function testItem() {
    const requestKey = instanceKey(instance)
    const requestInstance = instance
    toast(
      'info',
      $_('instances.Testing' + tab.id, { values: { count: count(selected) } }),
      '',
      3,
    )
    goodMsg = badMsg = ''
    setBusy(true)

    for (var idx = info.length - 1; idx >= 0; idx--) {
      if (!selected[info[idx].id]) continue // Not selected.
      await test[tab.id][requestInstance.App](requestInstance, info[idx]).then(
        (msg: string) => {
          if (!stillCurrent(requestKey)) return
          goodMsg += `<li>${$_('instances.SuccessMsg', { values: { msg: msg } })}</li>`
        },
        (err: string) => {
          if (!stillCurrent(requestKey)) return
          badMsg += `<li>${$_('instances.ErrorMsg', { values: { msg: err } })}</li>`
        },
      )
    }

    if (!stillCurrent(requestKey)) return
    setBusy(false)
  }

  async function exportItems() {
    const requestKey = instanceKey(instance)
    const requestInstance = instance
    toast(
      'info',
      $_('instances.Exporting' + tab.id, { values: { count: count(selected) } }),
      '',
      3,
    )
    goodMsg = badMsg = ''
    setBusy(true)

    await exportFile[tab.id](requestInstance, selected).then(
      (msg: string) => {
        if (!stillCurrent(requestKey)) return
        if (msg != '')
          goodMsg += `<li>${$_('instances.SuccessMsg', { values: { msg: msg } })}</li>`
      },
      (err: string) => {
        if (!stillCurrent(requestKey)) return
        badMsg += `<li>${$_('instances.ErrorMsg', { values: { msg: err } })}</li>`
      },
    )

    if (!stillCurrent(requestKey)) return
    setBusy(false)
  }

  async function importItems() {
    const requestKey = instanceKey(instance)
    const requestInstance = instance
    goodMsg = badMsg = ''
    setBusy(true)
    importData = undefined
    importForm = undefined

    await importFile[tab.id](requestInstance).then(
      (resp: any) => {
        if (!stillCurrent(requestKey)) return
        if (resp && resp.Msg) {
          goodMsg += `<li>${$_('instances.SuccessMsg', { values: { msg: resp.Msg } })}</li>`
          //  This opens a modal with list of stuff and checkboxes to select things to import.
          importData = resp.Data
          importForm = resp.Data
        }
      },
      (err: string) => {
        if (!stillCurrent(requestKey)) return
        badMsg += `<li>${$_('instances.ErrorMsg', { values: { msg: err } })}</li>`
      },
    )

    if (!stillCurrent(requestKey)) return
    setBusy(false)
  }

  // This gets called when the import items modal gets closed.
  async function addSelectedItems() {
    const requestKey = instanceKey(instance)
    const requestInstance = instance
    setBusy(true)

    for (var idx = importForm.length - 1; idx >= 0; idx--) {
      if (!importing[idx]) continue // not selected
      importing[idx] = false

      await add[tab.id][requestInstance.App](requestInstance, importForm[idx]).then(
        (resp: any) => {
          if (!stillCurrent(requestKey)) return
          goodMsg += `<li>${$_('instances.SuccessMsg', { values: { msg: resp.Msg } })}</li>`
          if (!hasID(info, resp.Data.id)) {
            info.push(resp.Data)
            form.push(resp.Data)
            str = fixFieldValues(form)
          }
        },
        (err: string) => {
          if (!stillCurrent(requestKey)) return
          badMsg += `<li>${$_('instances.ErrorMsg', { values: { msg: err } })}</li>`
        },
      )
    }

    if (!stillCurrent(requestKey)) return
    importData = undefined
    setBusy(false)
  }

  // Sometimes when adding new items, we get 'success' and an old item returned.
  // This function allows checking if the old item is already in the form list.
  function hasID(info: any, id: number): boolean {
    for (var idx = info.length - 1; idx >= 0; idx--) {
      if (info[idx].id == id) return true
    }
    return false
  }
</script>

<!-- This modal is used to import data. Only some actions support importing. -->
<ConfigModal
  info={undefined}
  form={undefined}
  str=""
  idx=""
  name={$_('instances.ImportSelection')}
  closeButton={$_('words.Import')}
  id={$_('instances.' + tab.id)}
  disabled={$_('instances.CloseImportModal')}
  isOpen={importData != undefined}
  callback={addSelectedItems}>
  {const TabComponent = $derived(tab.component)}
  <TabComponent
    footer={false}
    {instance}
    bind:info={importData}
    bind:form={importForm}
    bind:updating
    bind:mutating
    bind:selected={importing}
    applyAll="" />
</ConfigModal>

<div id="footer">
  <Collapse isOpen={goodMsg != ''}>
    <Alert dismissible color="success" fade={false}>{@html goodMsg}</Alert>
  </Collapse>
  <Collapse isOpen={badMsg != ''}>
    <Alert dismissible color="danger" fade={false}>{@html badMsg}</Alert>
  </Collapse>
  <Loading isOpen={updating} />

  {#if !updating}
    {#if instance.App == 'Whisparr'}
      <Card color="warning" class="p-1">
        Toolbarr has not been tested with {instance.App}. Make a backup and save with
        caution!
      </Card>
    {/if}

    <Fade style="display:inline-block" isOpen={unSaved}>
      <span class="text-warning">
        <Icon class="text-danger" name="exclamation-circle" />
        {$_('configvalues.UnsavedChanges')}
      </span><br />
      <!-- Save and Force Save Buttons -->
      <Button class="actions" color="success" onclick={() => updateItems(false)}>
        {$_(noForce ? 'words.Save' : 'instances.TestandSave')}
      </Button>
      <Tooltip target={button}>
        <T id="instances.ForceSaveDesc" starrApp={instance.App} />
      </Tooltip>
      <span bind:this={button}>
        <Button
          disabled={noForce}
          class="actions"
          color="info"
          onclick={() => updateItems(true)}>
          {$_('instances.ForceSave')}
        </Button>
      </span>
    </Fade>

    {#if importable}
      <Button class="actions" color="warning" onclick={importItems}>
        <T id="instances.ImportFile" />
      </Button>
    {/if}

    <Fade style="display:inline-block" isOpen={selectedCount > 0}>
      {#if importable}
        <Button class="actions" color="secondary" onclick={exportItems}>
          <T id="instances.ExportSelected" count={selectedCount} />
        </Button>
      {/if}

      <!-- Test and Delete Buttons-->
      {#if !noForce}
        <Button class="actions" color="primary" onclick={testItem}>
          <T id="instances.TestSelected" count={selectedCount} />
        </Button>
      {/if}

      <Button class="actions" color="danger" onclick={deleteItem}>
        <T id="instances.DeleteSelected" count={selectedCount} />
      </Button>
    </Fade>
  {/if}
</div>

<style>
  #footer :global(button.actions) {
    padding: 0px 6px 0px 6px;
    margin: 4px 1px;
  }
</style>
