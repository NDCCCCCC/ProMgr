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
    // pdfjs-dist 4.0.x uses top-level await at module entry (pdf.worker.min.mjs).
    // esbuild default targets (chrome87, edge88, es2020) reject top-level await,
    // so bump to es2022 (TS target matches). One-line infra fix — not test-record work.
    target: 'es2022'
  }
})