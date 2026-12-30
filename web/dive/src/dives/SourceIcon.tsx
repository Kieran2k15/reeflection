import type { ReactElement } from 'react'
import { formatSource } from '../shared/format'

// Where a dive came from: a watch (dive computer), pencil (typed in) or book (scanned). Icons from Lucide (ISC licence)
export default function SourceIcon({ format }: { format: string }): ReactElement {
  const label = formatSource(format)
  return (
    <span className="source-icon" role="img" aria-label={label} title={label}>
      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        {format === 'manual' && (
          // pencil
          <path d="M21.174 6.812a1 1 0 0 0-3.986-3.987L3.842 16.174a2 2 0 0 0-.5.83l-1.321 4.352a.5.5 0 0 0 .623.622l4.353-1.32a2 2 0 0 0 .83-.497z" />
        )}
        {format === 'logbook' && (
          // book-open
          <>
            <path d="M12 7v14" />
            <path d="M3 18a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h5a4 4 0 0 1 4 4 4 4 0 0 1 4-4h5a1 1 0 0 1 1 1v13a1 1 0 0 1-1 1h-6a3 3 0 0 0-3 3 3 3 0 0 0-3-3z" />
          </>
        )}
        {format !== 'manual' && format !== 'logbook' && (
          // watch
          <>
            <circle cx="12" cy="12" r="6" />
            <polyline points="12 10 12 12 13 13" />
            <path d="m16.13 7.66-.81-4.05a2 2 0 0 0-2-1.61h-2.68a2 2 0 0 0-2 1.61l-.78 4.05" />
            <path d="m7.88 16.36.8 4a2 2 0 0 0 2 1.61h2.72a2 2 0 0 0 2-1.61l.81-4.05" />
          </>
        )}
      </svg>
    </span>
  )
}
