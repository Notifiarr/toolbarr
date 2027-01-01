<!-- this component allows a smoother syntax for html translations with values or href links. -->

<script module lang="ts">
  import { derived } from 'svelte/store'
  import { _, date as dt, locale } from 'svelte-i18n'
  export { _ } // pass it through
  export const isReady = derived(locale, $locale => typeof $locale === 'string')

  let formatDate: (arg0: Date | number) => string // type is DateFormatter, but not sure how to import it.
  dt.subscribe(val => (formatDate = val))

  export function date(date: string | Date): string {
    if (typeof date !== 'string') return formatDate(date)
    return formatDate(new Date(0).setUTCMilliseconds(Date.parse(date)))
  }
</script>

<script lang="ts">
  let {
    id,
    count = undefined,
    freepikURL = undefined,
    discordURL = undefined,
    githubURL = undefined,
    goLiftURL = undefined,
    name = undefined,
    notifiarrURL = undefined,
    page = undefined,
    pages = undefined,
    rawPixelURL = undefined,
    records = undefined,
    starrApp = undefined,
    svelteURL = undefined,
    table = undefined,
    title = undefined,
    total = undefined,
    url = undefined,
    wailsURL = undefined,
  } = $props()
</script>

{#if $isReady == true}
  <span>
    {@html $_(id, {
      values: {
        id,
        count,
        freepikURL,
        discordURL,
        githubURL,
        goLiftURL,
        name,
        notifiarrURL,
        page,
        pages,
        rawPixelURL,
        records,
        starrApp,
        svelteURL,
        table,
        title,
        total,
        url,
        wailsURL,
      },
    }).replaceAll(/<([/]?)a([ >])/gi, '<$1open-browser$2')}
  </span>
{/if}
