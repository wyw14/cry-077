import { loadEnv } from 'vite'
import { defineConfig } from 'vitest/config'
import vue from '@vitejs/plugin-vue'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), 'CRY_')
  const apiOrigin = env.CRY_API_ORIGIN || 'http://localhost:8080'
  const requestedPort = Number.parseInt(env.CRY_WEB_PORT || '', 10)

  return {
    plugins: [vue()],
    server: {
      host: '127.0.0.1',
      port: Number.isFinite(requestedPort) ? requestedPort : 5173,
      strictPort: true,
      proxy: {
        '/api': { target: apiOrigin, changeOrigin: false },
      },
    },
    build: {
      outDir: 'dist',
      emptyOutDir: true,
      reportCompressedSize: true,
    },
    test: {
      environment: 'jsdom',
      clearMocks: true,
    },
  }
})
