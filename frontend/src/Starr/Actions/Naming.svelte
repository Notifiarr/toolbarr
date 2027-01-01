<script lang="ts">
  import ConfigForm from './ConfigForm.svelte'
  let {
    info = $bindable(),
    instance = $bindable(),
    tab = $bindable(),
    updating = $bindable(),
    mutating = $bindable(false),
  } = $props()
</script>

<ConfigForm bind:info bind:instance bind:tab bind:updating bind:mutating />
