import { type ReactElement } from 'react'
import { Link } from 'react-router'

// A page for something that isn't there, ex. a trip that was deleted or a dive link with a typo:
// a warning icon, what's missing, why that might be, and a button back to the list
export default function NotFound({ title, message, to, linkLabel }: {
  title: string // ex. "Trip not found"
  message: string
  to: string // where the button goes, ex. "/trips"
  linkLabel: string
}): ReactElement {
  return (
    <div className="empty not-found">
      <WarningIcon />
      <h1>{title}</h1>
      <p>{message}</p>
      <Link className="button" to={to}>{linkLabel}</Link>
    </div>
  )
}

// Warning triangle, from Lucide's triangle-alert icon (ISC licence)
function WarningIcon(): ReactElement {
  return (
    <svg className="not-found-icon" width="40" height="40" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3" />
      <path d="M12 9v4" />
      <path d="M12 17h.01" />
    </svg>
  )
}
