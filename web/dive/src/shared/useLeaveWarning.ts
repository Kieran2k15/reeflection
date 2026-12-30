import { useEffect, useLayoutEffect, useRef } from 'react'
import { useBlocker } from 'react-router'

// While active, asks before leaving: closing the tab (the browser's message) or moving within the app (this one).
// Needs a data router
export function useLeaveWarning(active: boolean, message = "You have changes that aren't saved. Leave anyway?"): void {

  // Read at the moment of leaving, so a page that just saved can move on
  const activeNow = useRef(active)
  useLayoutEffect(() => { activeNow.current = active }, [active])

  // Within the app: wait for yes or no
  const blocker = useBlocker(() => activeNow.current)
  useEffect(() => {
    if (blocker.state !== 'blocked') return
    if (window.confirm(message)) blocker.proceed()
    else blocker.reset()
  }, [blocker, message])

  // Closing or reloading the tab, or leaving the site
  useEffect(() => {
    if (!active) return

    function warn(event: BeforeUnloadEvent): void {
      event.preventDefault()
      event.returnValue = '' // older browsers ask only when this is set
    }

    window.addEventListener('beforeunload', warn)
    return () => window.removeEventListener('beforeunload', warn)
  }, [active])
}
