import { defineConfig } from 'vite';
import vue from '@vitejs/plugin-vue';
import { fileURLToPath, URL } from 'node:url';

// Backend URL for the dev server proxy. Override with API_PROXY_TARGET.
const apiTarget = process.env.API_PROXY_TARGET ?? 'http://localhost:8080';

// Top-level API paths called by src/utils/api.js and src/stores/users.js.
// Browser page loads for these paths (e.g. /login, which is also a UI route)
// are served the SPA instead of being proxied.
const apiPaths = ['/login', '/logout', '/me', '/users', '/roles', '/healthcheck'];

const proxy = Object.fromEntries(
  apiPaths.map((path) => [
    path,
    {
      target: apiTarget,
      changeOrigin: true,
      bypass: (req) => (req.headers.accept?.includes('text/html') ? '/index.html' : null),
    },
  ]),
);

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    proxy,
  },
  build: {
    outDir: '../dist',
    emptyOutDir: true,
  },
});
