import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { fileURLToPath } from 'node:url'
import { defineConfig, loadEnv } from 'vite'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, '.', '')
  return {
    plugins: [react(), tailwindcss()],
    resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
    server: {
      // /api separa as chamadas das rotas do próprio front (ex.: /packages)
      proxy: {
        '/api': {
          target: env.API_URL || 'http://localhost:8081',
          rewrite: (path) => path.replace(/^\/api/, ''),
        },
      },
    },
  }
})
