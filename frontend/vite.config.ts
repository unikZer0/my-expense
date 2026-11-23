import { defineConfig } from 'vite';

export default defineConfig({
  build: { rollupOptions: { output: { manualChunks: id => /features\/i18n\/(translations|lao)\./.test(id.replaceAll('\\', '/')) ? 'translations' : undefined } } },
  server: { port: 5173, strictPort: true, proxy: { '/api': 'http://localhost:8000' } },
});
