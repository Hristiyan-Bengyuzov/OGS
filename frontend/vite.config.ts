import { fileURLToPath, URL } from 'node:url'
import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig, type Plugin } from 'vite'

// TikTok does not play videos on a site that is called just "localhost", so pages open on ogs.localhost instead.
// Browsers know by themselves that this is the same computer.
const openOnOgsLocalhost: Plugin = {
  name: 'open-on-ogs-localhost',
  configureServer: ({ middlewares }) => {
    middlewares.use((req, res, next) => {
      const { host = '', accept = '' } = req.headers
      if (req.method !== 'GET' || !/^localhost(:\d+)?$/.test(host) || !accept.includes('text/html')) return next()
      res.writeHead(302, { Location: `http://ogs.${host}${req.url}`, 'Cache-Control': 'no-store' }).end()
    })
  },
}

// The Go API runs on :8080. Proxying /api keeps the browser on one origin,
// so the backend needs no CORS setup in development.
export default defineConfig({
  plugins: [react(), tailwindcss(), openOnOgsLocalhost],
  resolve: {
    alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) },
  },
  server: {
    port: 5173,
    strictPort: true,
    proxy: {
      '/api': { target: process.env.VITE_API_PROXY ?? 'http://localhost:8080', changeOrigin: true },
    },
  },
})
