<script lang="ts">
  import { _ } from '/src/libs/Translate.svelte'
  import {
    Badge,
    Button,
    Modal,
    ModalBody,
    ModalFooter,
    ModalHeader,
  } from '@sveltestrap/sveltestrap'
  let {
    form = $bindable(),
    isOpen = $bindable(false),
    id,
    name,
    idx,
    info = $bindable(),
    str = $bindable(),
    disabled = '',
    closeButton = $_('words.Close'),
    callback = undefined,
    children = undefined,
  } = $props()

  function reset(e: MouseEvent) {
    e.preventDefault()
    form[idx] = JSON.parse(JSON.stringify(info[idx]))
  }

  function toggle() {
    if (callback) callback()
    isOpen = false
  }

  function onkeydown(e: KeyboardEvent) {
    if (e.key == 'Escape') if (isOpen) e.preventDefault()
  }

  function onkeyup(e: KeyboardEvent) {
    if (e.key == 'Escape') isOpen = false
  }
</script>

<svelte:window {onkeyup} {onkeydown} />

<Modal body size="lg" scrollable {isOpen}>
  <ModalHeader {toggle}>
    <Badge color="info">{id}</Badge>
    {name}
  </ModalHeader>

  <ModalBody>
    {@render children?.()}
  </ModalBody>

  <ModalFooter>
    {#if disabled}
      <p>{disabled}</p>
    {:else}
      <Button
        size="sm"
        disabled={str == JSON.stringify(form)}
        color="warning"
        onclick={reset}>
        {$_('words.Reset')}
      </Button>
    {/if}
    <Button size="sm" color="info" onclick={toggle}>
      {closeButton}
    </Button>
  </ModalFooter>
</Modal>
