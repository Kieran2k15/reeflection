import * as Sentry from '@sentry/react'
import { StrictMode, useEffect } from 'react'
import { createRoot } from 'react-dom/client'
import { createBrowserRouter, RouterProvider, useRouteError } from 'react-router'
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

// A data router, so pages can ask before leaving (useLeaveWarning). App has its own routes.
// Its errorElement reports page crashes to Sentry, like the boundary below
const router = createBrowserRouter([{ path: '*', element: <App />, errorElement: <PageCrash /> }])

createRoot(document.getElementById('root')!, {
  // Errors no error boundary caught, and ones React recovered from by itself
  onUncaughtError: Sentry.reactErrorHandler(),
  onRecoverableError: Sentry.reactErrorHandler(),
}).render(
  <StrictMode>
    {/* Reports a crash while drawing the page, and shows this instead of a blank page */}
    <Sentry.ErrorBoundary fallback={<CrashMessage />}>
      <RouterProvider router={router} />
    </Sentry.ErrorBoundary>
  </StrictMode>,
)

// A crash the router caught: reported once, then the crash message
function PageCrash() {
  const error = useRouteError()
  useEffect(() => { Sentry.captureException(error) }, [error])
  return <CrashMessage />
}

function CrashMessage() {
  return (
    <div className="empty">
      <p>Something went wrong. It's been reported.</p>
      <button className="button" onClick={() => window.location.reload()}>Reload</button>
    </div>
  )
}
