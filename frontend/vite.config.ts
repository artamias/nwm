import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';

// Dev: `npm run dev` serves the UI on :5173 and proxies /api to the Go backend on :8080.
export default defineConfig({
  plugins: [tailwindcss(), svelte()],
  server: { port: 5173, proxy: { '/api': 'http://127.0.0.1:8080' } },
  build: { outDir: 'dist', sourcemap: false },
});
