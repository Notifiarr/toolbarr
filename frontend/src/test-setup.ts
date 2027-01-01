import '@testing-library/jest-dom/vitest'
import { addMessages, init, waitLocale } from 'svelte-i18n'
import en from './libs/locale/en.json'

const emptyConfig = {
  Dark: false,
  DevMode: false,
  Lang: 'en',
  Instances: {},
  Hide: {},
  Instance: {},
}

;(window as any).go = {
  app: {
    App: {
      GetConfig: async () => emptyConfig,
      GetConfigLock: async () => ({
        NeedsUnlock: false,
        NeedsSetup: false,
        HasPassword: false,
      }),
      Version: async () => ({ Title: 'Toolbarr', StartTime: 0 }),
      Languages: async () => ({ en: 'English' }),
    },
  },
}

Object.defineProperty(window, 'matchMedia', {
  writable: true,
  value: (query: string) => ({
    matches: false,
    media: query,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => false,
  }),
})

await addMessages('en', en)
await init({ fallbackLocale: 'en', initialLocale: 'en' })
await waitLocale()
