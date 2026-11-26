/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_API_URL?: string
  readonly VITE_SENTRY_DSN?: string // Error reporting, off when unset (ex. the dev server)
  readonly VITE_SENTRY_RELEASE?: string // ex. reeflection@4d67f82a1b2c, set by deploy_frontend.sh
}
