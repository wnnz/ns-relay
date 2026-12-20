import path from 'node:path'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
      },
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    sourcemap: false,
    rollupOptions: {
      output: {
        manualChunks(id) {
          const norm = id.replace(/\\/g, '/')
          if (!norm.includes('node_modules')) return
          if (norm.includes('markdown-it') || norm.includes('dompurify')) return 'vendor-markdown'
          if (norm.includes('reka-ui') || norm.includes('lucide-vue-next') || norm.includes('@floating-ui')) {
            return 'vendor-ui'
          }
          if (norm.includes('/vue/') || norm.includes('vue-router') || norm.includes('pinia') || norm.includes('@vue/')) {
            return 'vendor-vue'
          }
        },
      },
    },
  },
})
