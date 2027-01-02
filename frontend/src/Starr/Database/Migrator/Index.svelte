<script lang="ts">
  import type { StarrApp, Instance } from '/src/libs/config'
  import {
    Card,
    CardBody,
    CardFooter,
    CardHeader,
    CardTitle,
    Button,
  } from '@sveltestrap/sveltestrap'
  import T, { _ } from '/src/libs/Translate.svelte'
  import { MigratorInfo } from '/wailsjs/go/starrs/Starrs'
  import { toast } from '/src/libs/funcs'
  import { conf } from '/src/libs/config'
  import Loading from '/src/Starr/loading.svelte'
  import Form from './Form.svelte'
  import { untrack } from 'svelte'
  let { starrApp, instance = $bindable(), showTitle } = $props()

  let info: any = $state()
  let loadError = $state('')

  function loadInfo() {
    info = undefined
    loadError = ''
    if (instance && instance.DBPath) {
      MigratorInfo(instance).then(
        rep => (info = rep),
        err => {
          loadError = String(err)
          toast('error', err)
        },
      )
    }
  }

  $effect(() => {
    const current = instance
    const path = instance?.DBPath
    if (current || path) untrack(() => loadInfo())
  })
</script>

<Card color={$conf.Dark ? 'secondary' : 'light'} class="mt-2">
  <span class={showTitle ? '' : 'd-none'}>
    <CardHeader>
      <CardTitle class="mb-0">{$_('instances.FilesystemPathsMigrator')}</CardTitle>
    </CardHeader>
  </span>

  <CardBody>
    <p><T id="instances.MigratorDescription" {starrApp} /></p>
    {#if instance}
      {#if instance.DBPath == ''}
        <Card body color="danger">
          <T id="instances.NoDatabasePathConfigured" {starrApp} name={instance.Name} />
        </Card>
      {:else if info}
        <!-- We have all the pieces we need. Load the form component. -->
        <Form {instance} bind:info />
      {:else if loadError}
        <Card body color="danger">
          <T id="instances.LoadFailed" {starrApp} />
          <div class="mt-2">{loadError}</div>
          <Button class="mt-2" size="sm" color="light" onclick={loadInfo}>
            {$_('words.Retry')}
          </Button>
        </Card>
      {:else}
        <Loading />
      {/if}
    {:else}
      <Card body color="danger">
        <T id="instances.NoDatabasePathConfigured" {starrApp} name="***" />
      </Card>
    {/if}
  </CardBody>

  {#if instance && instance.DBPath}
    <CardFooter><code>{instance.DBPath}</code></CardFooter>
  {/if}
</Card>
