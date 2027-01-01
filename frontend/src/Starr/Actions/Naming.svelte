<script lang="ts">
  import ConfigForm from './ConfigForm.svelte'
  let {
    info = $bindable(),
    instance = $bindable(),
    tab = $bindable(),
    updating = $bindable(),
  } = $props()
</script>

<ConfigForm bind:info bind:instance bind:tab bind:updating />
