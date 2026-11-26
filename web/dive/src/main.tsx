import * as Sentry from '@sentry/react'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router'
import App from './App.tsx'
import './styles.css'

// Error reporting to Sentry, for builds with a DSN (.env.production). Off in the dev server
if (import.meta.env.VITE_SENTRY_DSN) {
  Sentry.init({
    dsn: import.meta.env.VITE_SENTRY_DSN,
    environment: import.meta.env.PROD ? 'production' : 'local',
    release: import.meta.env.VITE_SENTRY_RELEASE, // the same name as the API's release for this commit
    dataCollection: { userInfo: false, cookies: false }, // no user details (ex. IP address) or cookies
    integrations: [Sentry.browserTracingIntegration()],
    tracesSampleRate: 0.1,
  })
}

createRoot(document.getElementById('root')!, {
  // Errors no error boundary caught, and ones React recovered from by itself
  onUncaughtError: Sentry.reactErrorHandler(),
  onRecoverableError: Sentry.reactErrorHandler(),
}).render(
  <StrictMode>
    {/* Reports a crash while drawing the page, and shows this instead of a blank page */}
    <Sentry.ErrorBoundary fallback={<CrashMessage />}>
      <BrowserRouter>
        <App />
      </BrowserRouter>
    </Sentry.ErrorBoundary>
  </StrictMode>,
)

function CrashMessage() {
  return (
    <div className="empty">
      <p>Something went wrong. It's been reported.</p>
      <button className="button" onClick={() => window.location.reload()}>Reload</button>
    </div>
  )
}
