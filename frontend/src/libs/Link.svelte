<svelte:options
  customElement={{
    tag: 'open-browser',
    props: { href: { reflect: true, type: 'String' } },
  }} />

<!-- This allows us to open an external link in a browser. -->
<script lang="ts">
  import { BrowserOpenURL } from '/wailsjs/runtime/runtime'
  let { href } = $props()
  const openUrl = (e: MouseEvent) => {
    e.preventDefault()
    BrowserOpenURL(href)
  }
</script>

<!-- Custom elements project light-DOM children through a slot, not a snippet. -->
<a href="#top" onclick={openUrl}><slot></slot></a>
