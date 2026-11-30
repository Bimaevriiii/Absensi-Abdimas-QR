import { defineConfig, loadEnv, type Plugin } from 'vite';
import react from '@vitejs/plugin-react';
import { readFileSync } from 'node:fs';

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '');
  const api = new URL(env.API_ORIGIN || 'http://localhost:18089');
  if (!['http:', 'https:'].includes(api.protocol) || api.username || api.password || api.pathname !== '/' || api.search || api.hash) {
    throw Error('API_ORIGIN must be an http(s) origin.');
  }
  const runtimeConfig: Plugin = {
    name: 'hadir-runtime-config',
    configureServer(server) {
      server.middlewares.use('/runtime-config.js', (_request, response) => {
        response.setHeader('Content-Type', 'application/javascript');
        response.setHeader('Cache-Control', 'no-store');
        response.end('window.HADIR_CONFIG = ' + JSON.stringify({ apiOrigin: api.origin }) + ';');
      });
    },
    configurePreviewServer(server) {
      server.middlewares.use('/runtime-config.js', (_request, response) => {
        response.setHeader('Content-Type', 'application/javascript');
        response.setHeader('Cache-Control', 'no-store');
        response.end('window.HADIR_CONFIG = ' + JSON.stringify({ apiOrigin: api.origin }) + ';');
      });
    },
  };
  return {
    plugins: [react(), runtimeConfig],
    server: {
      https: env.HTTPS_CERT && env.HTTPS_KEY ? { cert: readFileSync(env.HTTPS_CERT), key: readFileSync(env.HTTPS_KEY) } : undefined,
    },
  };
});
