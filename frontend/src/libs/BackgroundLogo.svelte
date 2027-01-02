<script lang="ts">
  import golift from '/src/assets/images/golift.png'
  import starr from '/src/assets/images/servarr.png'
  import notifiarr from '/src/assets/images/notifiarr.png'
  let {
    url = $bindable(golift),
    hidden = $bindable(false),
    children = undefined,
  } = $props()

  let logo = $derived.by(() => {
    switch (url) {
      case 'starr':
        return starr
      case 'notifiarr':
        return notifiarr
      default:
        return golift
    }
  })
</script>

<div id="container" style={hidden ? 'display:none' : ''}>
  <div id="logo" class={{ starr: url == 'starr' }} style:background-image="url({logo})">
  </div>
  <div id="background">
    {@render children?.()}
  </div>
</div>

<style>
  #container {
    position: relative;
    height: 100%;
    overflow: visible;
  }

  #logo {
    position: fixed;
    left: 10px;
    bottom: 10px;
    width: 100px;
    height: 100px;
    background-position: left bottom;
    background-size: 100px;
    background-repeat: no-repeat;
    pointer-events: none;
    z-index: 0;
  }

  /* Dim the white Servarr watermark in dark mode so it does not glare through cards. */
  :global(body.dark-mode) #logo.starr {
    filter: brightness(0.48);
  }

  #background {
    position: relative;
    z-index: 1;
    min-height: 100%;
  }
</style>
