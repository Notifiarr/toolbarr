<script lang="ts">
  import {
    Button,
    Form,
    FormGroup,
    Input,
    InputGroup,
    InputGroupText,
    Offcanvas,
  } from '@sveltestrap/sveltestrap'
  import ConfigInput from '/src/libs/Input.svelte'
  import { conf, lock, refreshLock } from '/src/libs/config'
  import {
    ChangeConfigPassword,
    GetConfig,
    Languages,
    RemoveConfigPassword,
    SetupConfigPassword,
  } from '/wailsjs/go/app/App'
  import { faQuestion } from '@fortawesome/free-solid-svg-icons'
  import Fa from 'svelte-fa'
  import T, { _ } from '/src/libs/Translate.svelte'
  import { toast } from '/src/libs/funcs'

  let langHelp = $state(false)
  let langs: { [key: string]: string } = $state({})
  const update = () => Languages().then(v => (langs = v))
  update()

  let current = $state('')
  let password = $state('')
  let confirm = $state('')
  let busy = $state(false)
  let error = $state('')
  let hasPassword = $derived($lock.HasPassword)

  function clearForm() {
    current = ''
    password = ''
    confirm = ''
    error = ''
  }

  async function savePassword(e: Event) {
    e.preventDefault()
    error = ''

    if (password != confirm) {
      error = $_('instances.PasswordMismatch')
      return
    }

    busy = true
    const changing = hasPassword
    try {
      if (changing) await ChangeConfigPassword(current, password)
      else await SetupConfigPassword(password)
      $conf = await GetConfig()
      await refreshLock()
      toast(
        'success',
        changing ? $_('instances.PasswordChanged') : $_('instances.PasswordSaved'),
      )
      clearForm()
    } catch (err) {
      error = String(err)
      toast('error', error)
    } finally {
      busy = false
    }
  }

  async function removePassword(e: Event) {
    e.preventDefault()
    error = ''
    busy = true
    try {
      await RemoveConfigPassword(current)
      $conf = await GetConfig()
      await refreshLock()
      toast('success', $_('instances.PasswordRemoved'))
      clearForm()
    } catch (err) {
      error = String(err)
      toast('error', error)
    } finally {
      busy = false
    }
  }
</script>

<p>{$_('general_application_settings')}</p>

<InputGroup>
  <ConfigInput onchange={update} type="select" id="Lang">
    {#if langs != undefined && $conf.Lang != undefined}
      <option value={$conf.Lang}>{langs[$conf.Lang]}</option>
      {#each Object.keys(langs) as $id}
        {#if $id != $conf.Lang}
          <option value={$id}>{langs[$id]}</option>
        {/if}
      {/each}
    {/if}
  </ConfigInput>
  <Button
    onclick={e => {
      e.preventDefault()
      langHelp = !langHelp
    }}>
    <Fa primaryColor="cyan" icon={faQuestion} />
  </Button>
</InputGroup>

<br />
<p>{$_('instances.ConfigPasswordHelp')}</p>
<Form onsubmit={savePassword}>
  {#if hasPassword}
    <FormGroup>
      <InputGroup>
        <InputGroupText class="setting-name">
          {$_('instances.CurrentPassword')}
        </InputGroupText>
        <Input
          type="password"
          autocomplete="current-password"
          aria-label={$_('instances.CurrentPassword')}
          bind:value={current}
          disabled={busy} />
      </InputGroup>
    </FormGroup>
  {/if}
  <FormGroup>
    <InputGroup>
      <InputGroupText class="setting-name">
        {hasPassword ? $_('instances.NewPassword') : $_('instances.ConfigPassword')}
      </InputGroupText>
      <Input
        type="password"
        autocomplete="new-password"
        aria-label={hasPassword
          ? $_('instances.NewPassword')
          : $_('instances.ConfigPassword')}
        bind:value={password}
        disabled={busy} />
    </InputGroup>
  </FormGroup>
  <FormGroup>
    <InputGroup>
      <InputGroupText class="setting-name">
        {$_('instances.ConfirmPassword')}
      </InputGroupText>
      <Input
        type="password"
        autocomplete="new-password"
        aria-label={$_('instances.ConfirmPassword')}
        bind:value={confirm}
        disabled={busy} />
    </InputGroup>
  </FormGroup>
  {#if error}
    <p class="text-danger">{error}</p>
  {/if}
  <Button
    color="primary"
    type="submit"
    disabled={busy || password == '' || (hasPassword && current == '')}>
    {hasPassword ? $_('instances.ChangePassword') : $_('words.Save')}
  </Button>
  {#if hasPassword}
    <Button
      color="warning"
      class="ms-2"
      type="button"
      disabled={busy || current == ''}
      onclick={removePassword}>
      {$_('instances.RemovePassword')}
    </Button>
  {/if}
</Form>

<Offcanvas
  style="width:50%;min-width:390px;max-width:550px"
  class={$conf.Dark ? 'bg-secondary' : 'bg-light'}
  isOpen={langHelp}
  toggle={() => {
    langHelp = !langHelp
  }}
  header={$_('TranslationInformation')}
  placement="end">
  <p>
    <T id="LanguageHelpText" url="https://translate.notifiarr.com/projects/toolbarr/" />
  </p>
</Offcanvas>
