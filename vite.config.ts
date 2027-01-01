import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig(({ mode }) => ({
  plugins: [react(), tailwindcss()],
  base: './',
  build: {
    outDir: mode === 'harness' ? 'build/renderer-test' : 'dist',
    target: 'es2022',
    sourcemap: false,
  },
}))
