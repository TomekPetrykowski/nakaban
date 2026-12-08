import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'

// In development the Go server runs on :8080; the proxy is unused while the UI runs on mock data.
const backend = 'http://localhost:8080'

export default defineConfig({
  plugins: [svelte()],
  server: {
    proxy: {
      '/api': backend,
      '/files': backend,
      '/mcp': backend,
    },
  },
})
