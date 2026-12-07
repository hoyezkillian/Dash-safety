import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// `base: './'` : chemins relatifs, le site marche aussi bien en local
// que sur GitHub Pages (servi sous /dash-safety/) ou sur un sous-domaine.
export default defineConfig({
  plugins: [react()],
  base: './',
})
