import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [
    react(),
    // Go needs dist/ to compile: the build empties it, this puts the file back.
    { name: 'keep-dist', generateBundle() { this.emitFile({ type: 'asset', fileName: '.gitkeep', source: '' }) } },
  ],
  build: { chunkSizeWarningLimit: 900 }, // three.js alone is above the default
  server: { proxy: { '/api': 'http://127.0.0.1:8090' } },
  test: { testTimeout: 20_000 }, // `make -j check` runs the tests of the server at the same time, and some here draw many rays
})
