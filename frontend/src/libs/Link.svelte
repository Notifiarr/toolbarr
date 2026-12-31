<svelte:options
  customElement={{
    tag: 'open-browser',
    props: { href: { reflect: true, type: 'String' } },
  }} />

<!-- This allows us to open an external link in a browser. -->
<script lang="ts">
  import { BrowserOpenURL } from '/wailsjs/runtime/runtime'
  let { href, children = undefined } = $props()
  const openUrl = (e: MouseEvent) => {
    e.preventDefault()
    BrowserOpenURL(href)
  }
</script>

<a href="#top" onclick={openUrl}>{@render children?.()}</a>
