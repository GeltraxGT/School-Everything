import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// Dev proxy: the browser talks to /api on the Vite origin and Vite
// forwards to the Go backend, so the HttpOnly session/refresh cookies
// stay same-origin (the browser, not JS, carries them). Production
// deployments must serve the app and the API from one origin, or set
// VITE_API_BASE to the API origin with CORS + credentials configured.
// VITE_PROXY_TARGET lets the dockerised dev server reach the backend service.
const target = process.env.VITE_PROXY_TARGET ?? 'http://localhost:8080'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    port: 5173,
    proxy: {
      '/api': { target, changeOrigin: true },
      '/health': { target, changeOrigin: true },
    },
  },
  preview: { port: 4173 },
})
