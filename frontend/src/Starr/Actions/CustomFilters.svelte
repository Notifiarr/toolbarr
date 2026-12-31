<script lang="ts">
  import type { Instance } from '/src/libs/config'
  import { Card } from '@sveltestrap/sveltestrap'
  import T, { _ } from '/src/libs/Translate.svelte'
  import { toast } from '/src/libs/funcs'
  let { info = $bindable(), instance = $bindable() } = $props()
</script>

<Card body color="danger">{$_('incompletePage')}</Card>
<br />
{instance.Name} Custom Filters: {info.length}
