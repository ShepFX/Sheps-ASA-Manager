import { defineConfig } from 'vite'

export default defineConfig({
  oxc: { jsx: { runtime: 'automatic', importSource: 'preact' } },
  build: { assetsInlineLimit: 0, rolldownOptions: { input: ['index.html', 'map.html'] } },
  server: { proxy: { '/api': 'http://127.0.0.1:8470' } },
})
