import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { createHash } from 'node:crypto'
import { readFileSync } from 'node:fs'
import { defineConfig, type Plugin } from 'vite'

// Dev proxy: the browser talks to /api on the Vite origin and Vite
// forwards to the Go backend, so the HttpOnly session/refresh cookies
// stay same-origin (the browser, not JS, carries them). Production
// deployments must serve the app and the API from one origin, or set
// VITE_API_BASE to the API origin with CORS + credentials configured.
// VITE_PROXY_TARGET lets the dockerised dev server reach the backend service.
const target = process.env.VITE_PROXY_TARGET ?? 'http://localhost:8080'

// Fills src/sw.js with this build's files, so the app opens with no internet.
const offline: Plugin = {
  name: 'offline',
  apply: 'build',
  generateBundle(_, bundle) {
    const files = Object.keys(bundle).filter((f) => f.startsWith('assets/')).map((f) => `/${f}`).sort()
    files.push('/', '/favicon.svg', '/fonts/HankenGrotesk-Variable.woff2', '/illustrations/small/offline.webp', '/illustrations/small/no-permission.webp')
    const version = createHash('sha256').update(files.join()).digest('hex').slice(0, 10)
    const source = readFileSync(new URL('./src/sw.js', import.meta.url), 'utf8')
      .replace("'__VERSION__'", JSON.stringify(version)).replace("['__FILES__']", JSON.stringify(files))
    this.emitFile({ type: 'asset', fileName: 'sw.js', source })
  },
}

export default defineConfig({
  plugins: [react(), tailwindcss(), offline],
  server: {
    port: 5173,
    proxy: {
      '/api': { target, changeOrigin: true },
      '/health': { target, changeOrigin: true },
    },
  },
  preview: { port: 4173 },
})
