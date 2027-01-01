<script lang="ts">
  import ConfigJSON from './ConfigJSON.svelte'
  let {
    info = $bindable(),
    instance = $bindable(),
    tab = $bindable(),
    updating = $bindable(),
  } = $props()
</script>

<ConfigJSON bind:info bind:instance bind:tab bind:updating />
