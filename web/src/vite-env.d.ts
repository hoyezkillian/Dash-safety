/// <reference types="vite/client" />

// Variables lues dans web/.env.local (voir .env.example)
interface ImportMetaEnv {
  readonly VITE_API_URL?: string
  readonly VITE_API_TOKEN?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}

/** Dernier tag v* au moment du build (vite.config.ts), vide si inconnu. */
declare const __APP_VERSION__: string
