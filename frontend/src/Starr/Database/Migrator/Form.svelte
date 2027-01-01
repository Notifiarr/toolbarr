<script lang="ts">
  import {
    Alert,
    Badge,
    Button,
    Card,
    FormGroup,
    Input,
    InputGroup,
    Modal,
    Progress,
    Spinner,
    Table,
  } from '@sveltestrap/sveltestrap'
  import {
    UpdateRootFolder,
    DeleteRootFolder,
    UpdateRecycleBin,
    UpdateInvalidItems,
  } from '/wailsjs/go/starrs/Starrs'
  import { PickFolder } from '/wailsjs/go/app/App'
  import T, { _ } from '/src/libs/Translate.svelte'
  import { faFolderOpen } from '@fortawesome/free-solid-svg-icons'
  import Fa from 'svelte-fa'
  import type { Instance } from '/src/libs/config'
  import { app } from '/src/libs/config'
  import { EventsOff, EventsOn } from '/wailsjs/runtime/runtime'
  import { onOnce } from '/src/libs/funcs'
  import InvalidPaths from './InvalidPaths.svelte'
  import type { Color } from '@sveltestrap/sveltestrap/src/shared'
  let { instance = $bindable(), info = $bindable() } = $props()

  // Used when updating root folder paths.
  let newPath = $state('')
  let oldPath = $state('')
  // Progress for root folder updates.
  let progress: any = $state(undefined)
  let totals: any = $state()
  // Used for root folder and recycle bin changes.
  let updating = $state(false)
  let action: any = $state()
  // Message shows up after an action completes.
  let msg = $state('')
  let msgType: Color | undefined = $state()
  let invalidOpen: { [table: string]: boolean } = $state({})
  let invalidMsg = $state('')
  let invalidMsgType: Color | undefined = $state()
  let invalidMsgTable = $state('')

  function clearInvalidMsg() {
    invalidMsg = ''
    invalidMsgTable = ''
  }

  function success(resp: any) {
    disableEvents() // turn off events
    onOnce(() => {
      // wait ~1s for these
      action = undefined
      updating = false
    }, 1.2)
    if (resp.Msg) {
      msg = resp.Msg // update displayed message
      msgType = 'success' // update message color
    }
    if (resp.Info) {
      info = resp.Info
    } // update db info
    clearInvalidMsg()
  }

  function error(err: string) {
    disableEvents() // disable events
    action = undefined
    msgType = 'danger' // update message color
    msg = err // update displayed message
    updating = false
    progress = undefined
    clearInvalidMsg()
  }

  function invalidSuccess(resp: any) {
    disableEvents()
    onOnce(() => {
      updating = false
    }, 1.2)
    if (resp.Msg) {
      invalidMsg = resp.Msg
      invalidMsgType = 'success'
    }
    if (resp.Info) {
      info = resp.Info
    }
  }

  function invalidError(err: string) {
    disableEvents()
    invalidMsgType = 'danger'
    invalidMsg = err
    updating = false
    progress = undefined
  }

  // disableEvents turns events off. Used for progress bars.
  function disableEvents() {
    EventsOff('DBitemTotals', 'DBfileCount') // stop listeners
    onOnce(() => {
      progress = undefined
    }, 2) // destroy progress bars
  }

  // startEvents turns events on. Used for progress bars.
  function startEvents() {
    updating = true
    totals = {}

    EventsOn('DBitemTotals', v => {
      progress = {}
      totals = v // update totals, this only comes in once.
      Object.keys(v).map(key => {
        progress[key] = 0
      })
    })
    // update progress, this comes in a lot.
    EventsOn('DBfileCount', v => (progress = { ...progress, ...v }))
  }

  function updateInvalid(table: string, path: string, ids: { [key: string]: boolean }) {
    invalidMsg = ''
    invalidMsgTable = table
    startEvents()
    UpdateInvalidItems(instance, table, path, ids).then(invalidSuccess, invalidError)
  }

  function updateRoot() {
    // changes a root folder path
    startEvents()
    UpdateRootFolder(instance, oldPath, newPath).then(success, error)
  }

  function pickFolder(e: MouseEvent) {
    e.preventDefault()
    PickFolder($app.Home ? $app.Home : '/').then(path => {
      // PickFolder does not append a slash, and we need one here, so add it.
      if (path != '') newPath = path + ($app.IsWindows ? '\\' : '/')
    })
  }

  function updateRecycleBin(e: MouseEvent) {
    e.preventDefault()
    updating = true
    UpdateRecycleBin(instance, newPath).then(success, error)
  }

  function unsetReycleBin(e: MouseEvent) {
    e.preventDefault()
    updating = true
    UpdateRecycleBin(instance, '').then(success, error)
  }

  function openRecycleChanger(e: MouseEvent) {
    e.preventDefault()
    oldPath = newPath = info.Recycle
    action = updateRecycleBin
  }

  function deleteFolder(rf: string) {
    updating = true
    DeleteRootFolder(instance, rf).then(success, error)
  }

  function onkeydown(e: KeyboardEvent) {
    if (e.key == 'Escape') e.preventDefault()
  }
  function onkeyup(e: KeyboardEvent) {
    if (e.key != 'Escape') return
    e.preventDefault()
    action = undefined
  }
</script>

<svelte:window {onkeyup} {onkeydown} />

<InvalidPaths
  {info}
  {instance}
  bind:updating
  bind:progress
  bind:totals
  bind:open={invalidOpen}
  msg={invalidMsg}
  msgType={invalidMsgType}
  msgTable={invalidMsgTable}
  onsave={updateInvalid} />

{#if invalidMsg && !info?.Invalid?.[invalidMsgTable]}
  <Alert fade isOpen color={invalidMsgType}>{invalidMsg}</Alert>
{/if}

<!-- Main page card that shows all the counters and action buttons. -->
<Card body outline color="primary">
  <p>
    {$_('instances.RecycleBin')}:
    <code>{info.Recycle ? info.Recycle : '(' + $_('instances.NoPathSet') + ')'}</code>
    <Badge color="primary">
      <a href="/" onclick={openRecycleChanger}>{$_('words.Change')}</a>
    </Badge>
    {#if info.Recycle != ''}
      <Badge color="primary">
        <a href="/" onclick={unsetReycleBin}>{$_('words.Unset')}</a>
      </Badge>
    {/if}
  </p>
  <Alert fade isOpen={msg != ''} color={msgType}>{msg}</Alert>
  <h5>{$_('instances.RootFolders')}</h5>
  <Table bordered responsive>
    <tr>
      <th>{$_('words.Actions')}</th><th>{$_('words.Path')}</th>
      {#each Object.keys(info.Folders) as table}
        <th>{table}</th>
      {/each}
    </tr>
    {#each info.RootFolders as rf}
      <tr>
        <td>
          <Badge color="primary">
            <a
              href="/"
              onclick={e => {
                e.preventDefault()
                oldPath = newPath = rf
                action = updateRoot
              }}>
              {$_('words.Change')}
            </a>
          </Badge>
          <Badge color="primary">
            <a
              href="/"
              onclick={e => {
                e.preventDefault()
                deleteFolder(rf)
              }}>
              {$_('words.Delete')}
            </a>
          </Badge>
        </td>
        <td><code>{rf}</code></td>
        {#each Object.keys(info.Folders) as table}
          <td>{info.Folders[table][rf] ? info.Folders[table][rf] : 0}</td>
        {/each}
      </tr>
    {/each}
  </Table>
</Card>

<!-- This Modal is used to change root folder or recycle bin paths.-->
<Modal scrollable centered body isOpen={action != undefined}>
  {action == updateRoot
    ? $_('instances.EnterNewRootFolder')
    : $_('instances.EnterNewRecycleBin')}
  <FormGroup floating>
    <InputGroup>
      <Button
        disabled={updating}
        class="setting-name"
        color="secondary"
        onclick={pickFolder}>
        <Fa icon={faFolderOpen} />
        {$_('words.Browse')}
      </Button>
      <Input type="text" disabled={updating} bind:value={newPath} />
    </InputGroup>
  </FormGroup>
  {#if progress != undefined}
    {#each Object.keys(progress) as table}
      <Progress
        animated
        color="success"
        value={totals[table] > 0 ? (progress[table] / totals[table]) * 100 : 100}>
        {table}: {progress[table]}/{totals[table]}
      </Progress>
    {/each}
  {:else if updating}
    <Spinner size="sm" color="info" /> {$_('words.Updating')} ...
  {:else}
    <Button
      disabled={newPath == oldPath ||
        (newPath.slice(-1) != '/' && newPath.slice(-1) != '\\')}
      color="success"
      onclick={action}>
      {$_('words.Save')}
    </Button>
    <Button
      color="danger"
      onclick={() => {
        action = undefined
      }}>
      {$_('words.Cancel')}
    </Button>
  {/if}
</Modal>
