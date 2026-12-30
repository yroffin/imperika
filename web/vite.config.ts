import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [
    react(),
    // Go needs dist/ to compile: the build empties it, this puts the file back.
    { name: 'keep-dist', generateBundle() { this.emitFile({ type: 'asset', fileName: '.gitkeep', source: '' }) } },
  ],
  build: {
    chunkSizeWarningLimit: 900, // three.js alone is above the default
    // The server looks for the sky of each system by the id in its name, and refuses to start without it (ADR 0038).
    rolldownOptions: {
      output: { assetFileNames: ({ originalFileNames: [from = ''] }) => `assets/${from.includes('/skies/') ? 'skies/' : ''}[name]-[hash][extname]` },
    },
  },
  server: { proxy: { '/api': 'http://127.0.0.1:8090' } },
  test: { testTimeout: 20_000 }, // `make -j check` runs the tests of the server at the same time, and some here draw many rays
})
