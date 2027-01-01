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
  import { faClose, faFolderOpen } from '@fortawesome/free-solid-svg-icons'
  import Fa from 'svelte-fa'
  import type { Instance } from '/src/libs/config'
  import { app } from '/src/libs/config'
  import { EventsOff, EventsOn } from '/wailsjs/runtime/runtime'
  import { onOnce } from '/src/libs/funcs'
  import Loading from '/src/Starr/loading.svelte'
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
  // Controls the Modals for invalid paths display.
  let invalidModals: { [key: string]: boolean } = $state({})
  let invalidIDs: { [key: string]: { [key: string]: boolean } } = $state({})
  // This allows collecting check boxes for items to fix.
  function ewPa() {
    Object.keys(info.Invalid).map(table => {
      invalidIDs[table] = {}
      info.Invalid[table].map((invalidItem: any) => {
        invalidIDs[table][invalidItem.ID] = false
      })
    })
  }
  ewPa()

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
      ewPa()
    } // update db info
  }

  function error(err: string) {
    disableEvents() // disable events
    action = undefined
    msgType = 'danger' // update message color
    msg = err // update displayed message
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

  function updateInvalid(table: string) {
    startEvents()
    UpdateInvalidItems(instance, table, newPath, invalidIDs[table]).then(
      resp => {
        success(resp) // handle response
        onOnce(() => {
          invalidModals[table] = false
        }, 1) // close modal after 1s
      },
      err => {
        error(err) // handle error.
        invalidModals[table] = false
      },
    )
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

  function selectAll(table: string, all: boolean) {
    Object.keys(invalidIDs[table]).map(id => (invalidIDs[table][id] = all))
  }

  function sampleInvalid(table: string) {
    return info.Invalid[table].slice(0, 25)
  }

  function openInvalidModal(e: MouseEvent, table: string) {
    e.preventDefault()
    invalidModals[table] = true
    newPath = info.RootFolders[0] ? info.RootFolders[0] : ''
    if (info.Table[table].Name != '""') selectAll(table, true)
  }

  function onkeydown(e: KeyboardEvent) {
    if (e.key == 'Escape') e.preventDefault()
  }
  function onkeyup(e: KeyboardEvent) {
    if (e.key != 'Escape') return
    e.preventDefault()
    // Close all modals when escape is pressed.
    action = undefined
    Object.keys(invalidModals).forEach(k => (invalidModals[k] = false))
  }
</script>

<svelte:window {onkeyup} {onkeydown} />

<!-- This card shows up if there are any invalid paths found. -->
{#if Object.keys(info.Invalid).length > 0}
  <Card outline body color="danger">
    <h5 class="text-danger">{$_('instances.InvalidPaths')}</h5>
    {#each Object.keys(info.Invalid) as table}
      <li>
        <a
          href="/"
          onclick={e => {
            openInvalidModal(e, table)
          }}>
          {table}
        </a>: {info.Invalid[table].length}
      </li>
      <!-- Each table with invalid paths includes a modal to view/fix them. -->
      <Modal scrollable size="lg" body isOpen={invalidModals[table]}>
        <h5>
          <T id="instances.Invalidpathsintable" {table} />
          <a
            href="/"
            onclick={e => {
              e.preventDefault()
              invalidModals[table] = false
            }}>
            <Fa pull="right" icon={faClose} color="red" />
          </a>
        </h5>
        {#if info.Table[table].Column == 'Path' && info.Table[table].Name != '""'}
          <p>{$_('instances.mediaFileRemapHelp')}</p>
        {/if}
        <Table bordered responsive>
          <tr>
            <th></th><th>ID</th><th>{$_('words.Path')}</th><th>{$_('words.Name')}</th>
          </tr>
          {#each sampleInvalid(table) as invalidItem}
            <tr>
              <td>
                <Input
                  disabled={updating}
                  class="input-selector"
                  bind:checked={invalidIDs[table][invalidItem.ID]}
                  type="switch" />
              </td>
              <td>{invalidItem.ID}</td>
              <td>{invalidItem.Path}</td>
              <td>{invalidItem.Name}</td>
            </tr>
          {/each}
        </Table>
        {#if info.Invalid[table].length > sampleInvalid(table).length}
          <p>
            {sampleInvalid(table).length} / {info.Invalid[table].length}
          </p>
        {/if}
        <InputGroup>
          <Button color="info" disabled>{$_('instances.NewRoot')}</Button>
          <Input disabled={updating} bind:value={newPath} type="select">
            {#each info.RootFolders as rf}
              <option value={rf}>{rf}</option>
            {/each}
          </Input>
        </InputGroup>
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
          <Loading />
        {:else}
          <InputGroup>
            <Button color="danger" onclick={() => (invalidModals[table] = false)}>
              {$_('words.Cancel')}
            </Button>
            <Button
              color="success"
              onclick={() => {
                updateInvalid(table)
              }}>
              {$_('instances.SaveSelected')}
            </Button>
            <Button
              color="primary"
              onclick={() => {
                selectAll(table, true)
              }}>
              {$_('instances.SelectAll')}
            </Button>
            <Button
              color="secondary"
              onclick={() => {
                selectAll(table, false)
              }}>
              {$_('instances.SelectNone')}
            </Button>
          </InputGroup>
        {/if}
      </Modal>
    {/each}
  </Card>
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

<style>
  :global(.input-selector) {
    margin: -15px -15px 0 32px;
  }
</style>
