<script lang="ts">
  import { Table } from '@sveltestrap/sveltestrap'
  let { info = $bindable() } = $props()

  let rows = $derived(
    Object.keys(info ?? {})
      .filter(key => info[key] !== '' && info[key] !== null && info[key] !== undefined)
      .map(key => ({ key, value: formatValue(info[key]) })),
  )

  function formatValue(value: unknown): string {
    if (typeof value == 'boolean') return value ? 'true' : 'false'
    if (typeof value == 'object') return JSON.stringify(value)
    return String(value)
  }
</script>

<Table bordered responsive size="sm">
  <tbody>
    {#each rows as row (row.key)}
      <tr>
        <th class="nowrap">{row.key}</th>
        <td><code>{row.value}</code></td>
      </tr>
    {/each}
  </tbody>
</Table>

<style>
  .nowrap {
    white-space: nowrap;
  }
</style>
