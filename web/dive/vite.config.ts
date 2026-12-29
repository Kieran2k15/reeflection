/// <reference types="vitest/config" />
import { sentryVitePlugin } from '@sentry/vite-plugin'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// Set by deploy_frontend.sh: uploads the source maps to Sentry, so stack traces show the real code
const sentryAuthToken = process.env.SENTRY_AUTH_TOKEN

// https://vite.dev/config/
export default defineConfig({

  plugins: [
    react(),

    // Only when deploying. Deletes the maps after uploading, so they're never public
    ...(sentryAuthToken ? [sentryVitePlugin({
      org: 'reeflectionai',
      project: 'reeflection-frontend',
      authToken: sentryAuthToken,
      release: { name: process.env.VITE_SENTRY_RELEASE },
      sourcemaps: { filesToDeleteAfterUpload: ['./dist/**/*.map'] },
      telemetry: false,
    })] : []),
  ],

  // Source maps without the link in the JS files ('hidden'), only for the upload to Sentry
  build: {
    sourcemap: sentryAuthToken ? 'hidden' : false,
  },

  // Tests (npm test). Component tests pick jsdom themselves, with // @vitest-environment jsdom at the top
  test: {
    setupFiles: ['./src/test/setup.ts'],

    // npm run coverage: what the tests reach, file by file (coverage/index.html for the details). Not enforced
    coverage: {
      provider: 'v8',
      include: ['src/**/*.{ts,tsx}'],
      exclude: ['src/**/*.test.{ts,tsx}', 'src/test/**', 'src/main.tsx', 'src/vite-env.d.ts'],
      reporter: ['text-summary', 'text', 'html'],
    },
  },

  server: {
    
    port: 5173,
    strictPort: true,

    proxy: {
      '/auth/': 'http://localhost:8080',
      '/dive/': 'http://localhost:8080',
    },
  },
})
