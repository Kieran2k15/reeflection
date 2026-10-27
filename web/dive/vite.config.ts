import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  
  plugins: [react()],

  server: {
    
    port: 5173,
    strictPort: true,

    proxy: {
      '/auth': 'http://localhost:8080',
      '/dive': 'http://localhost:8080',
    },
  },
})
