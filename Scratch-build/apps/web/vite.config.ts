import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// Dev proxy: the browser talks to /api on the Vite origin and Vite
// forwards to the Go backend, so the HttpOnly session/refresh cookies
// stay same-origin (the browser, not JS, carries them). Production
// deployments must serve the app and the API from one origin, or set
// VITE_API_BASE to the API origin with CORS + credentials configured.
export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    port: 5173,
    proxy: {
      '/api': { target: 'http://localhost:8080', changeOrigin: true },
      '/health': { target: 'http://localhost:8080', changeOrigin: true },
    },
  },
  preview: { port: 4173 },
})
