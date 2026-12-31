import { svelteTesting } from '@testing-library/svelte/vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  build: { chunkSizeWarningLimit: 1000, sourcemap: false },
  base: './',
  plugins: [svelte(), svelteTesting()],
  test: {
    expect: { requireAssertions: true },
    environment: 'jsdom',
    include: ['src/**/*.{test,spec}.{js,ts}'],
    setupFiles: ['./src/test-setup.ts'],
  },
})
