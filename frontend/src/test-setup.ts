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

class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}

if (!('ResizeObserver' in globalThis)) {
  ;(globalThis as any).ResizeObserver = ResizeObserverStub
}

if (!Element.prototype.animate) {
  Element.prototype.animate = function () {
    return {
      finished: Promise.resolve(),
      cancel() {},
      finish() {},
      play() {},
      pause() {},
      addEventListener() {},
      removeEventListener() {},
      onfinish: null,
    } as unknown as Animation
  }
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
