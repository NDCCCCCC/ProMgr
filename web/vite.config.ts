import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    }
  },
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://localhost:8080',
      '/swagger': 'http://localhost:8080',
      '/uploads': 'http://localhost:8080'
    }
  },
  build: {
    outDir: 'dist',
    assetsDir: 'assets',
    emptyOutDir: true,
    // pdfjs-dist 4.0.x uses top-level await at its ESM entry (pdf.mjs). esbuild's
    // default targets (chrome87, edge88, es2020, safari14) reject top-level await,
    // so bump to es2022 (TLA landed in ES2022). build.target covers the production
    // build; the dev server's dep pre-bundling uses optimizeDeps.esbuildOptions.target
    // (its own target, independent of build.target) — set both.
    target: 'es2022'
  },
  optimizeDeps: {
    esbuildOptions: {
      target: 'es2022'
    }
  }
})