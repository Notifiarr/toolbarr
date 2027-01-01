<script lang="ts">
  import {
    Button,
    Form,
    FormGroup,
    Input,
    InputGroup,
    InputGroupText,
    Modal,
    ModalBody,
    ModalHeader,
  } from '@sveltestrap/sveltestrap'
  import {
    GetConfig,
    ResetConfigSecrets,
    SetupConfigPassword,
    UnlockConfig,
  } from '/wailsjs/go/app/App'
  import { conf } from '/src/libs/config'
  import { _ } from '/src/libs/Translate.svelte'
  import { toast } from '/src/libs/funcs'

  let {
    needsUnlock = false,
    needsSetup = false,
    onunlocked = undefined,
  }: { needsUnlock?: boolean; needsSetup?: boolean; onunlocked?: () => void } = $props()

  let password = $state('')
  let confirm = $state('')
  let wiping = $state(false)
  let busy = $state(false)
  let error = $state('')

  let setup = $derived(needsSetup || wiping)
  let title = $derived(
    wiping
      ? $_('instances.ResetConfigSecrets')
      : needsSetup
        ? $_('instances.SetConfigPassword')
        : $_('instances.UnlockConfig'),
  )

  async function submit(e: Event) {
    e.preventDefault()
    error = ''

    if (setup && password != confirm) {
      error = $_('instances.PasswordMismatch')
      return
    }

    busy = true
    try {
      if (wiping) await ResetConfigSecrets(password)
      else if (needsSetup) await SetupConfigPassword(password)
      else await UnlockConfig(password)
      $conf = await GetConfig()
      password = ''
      confirm = ''
      wiping = false
      onunlocked?.()
    } catch (err) {
      error = String(err)
      toast('error', error)
    } finally {
      busy = false
    }
  }

  async function reloadConfig() {
    $conf = await GetConfig()
  }
</script>

<Modal isOpen backdrop="static" keyboard={false}>
  <ModalHeader>{title}</ModalHeader>
  <ModalBody>
    <p>
      {wiping
        ? $_('instances.ResetConfigSecretsHelp')
        : needsSetup
          ? $_('instances.SetConfigPasswordHelp')
          : $_('instances.UnlockConfigHelp')}
    </p>
    <Form onsubmit={submit}>
      <FormGroup>
        <InputGroup>
          <InputGroupText>{$_('words.Password')}</InputGroupText>
          <Input
            type="password"
            autocomplete="current-password"
            aria-label={$_('words.Password')}
            bind:value={password}
            disabled={busy} />
        </InputGroup>
      </FormGroup>
      {#if setup}
        <FormGroup>
          <InputGroup>
            <InputGroupText>{$_('instances.ConfirmPassword')}</InputGroupText>
            <Input
              type="password"
              autocomplete="new-password"
              aria-label={$_('instances.ConfirmPassword')}
              bind:value={confirm}
              disabled={busy} />
          </InputGroup>
        </FormGroup>
      {/if}
      {#if error}
        <p class="text-danger">{error}</p>
      {/if}
      <Button color="primary" type="submit" disabled={busy || password == ''}>
        {setup ? $_('words.Save') : $_('instances.Unlock')}
      </Button>
      {#if needsUnlock && !wiping}
        <Button
          color="warning"
          class="ms-2"
          type="button"
          disabled={busy}
          onclick={() => {
            wiping = true
            password = ''
            confirm = ''
            error = ''
          }}>
          {$_('instances.ForgotPassword')}
        </Button>
      {/if}
      {#if wiping}
        <Button
          color="secondary"
          class="ms-2"
          type="button"
          disabled={busy}
          onclick={() => {
            wiping = false
            password = ''
            confirm = ''
            error = ''
            reloadConfig()
          }}>
          {$_('words.Cancel')}
        </Button>
      {/if}
    </Form>
  </ModalBody>
</Modal>
