import { conf } from '../config'
import { init, register, locale } from 'svelte-i18n'

/*
https://phrase.com/blog/posts/a-step-by-step-guide-to-svelte-localization-with-svelte-i18n-v3/
https://phrase.com/blog/posts/how-to-localize-a-svelte-app-with-svelte-i18n/
https://lokalise.com/blog/svelte-i18n/
*/

// Start with English.
const initialLocale = 'en'
register(initialLocale, () => import(`../locale/${initialLocale}.json`))
init({ fallbackLocale: initialLocale, initialLocale })

// Keep it up to date in case the user changes the conf.
conf.subscribe(val => {
  const lang = val.Lang || initialLocale
  // The ../locale is intentional for vite to work properly.
  register(lang, () => import(`../locale/${lang}.json`))
  locale.set(lang)
})
