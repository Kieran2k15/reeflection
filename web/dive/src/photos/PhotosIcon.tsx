import type { ReactElement } from 'react'

// A small camera for a dive or trip with photos, saying how many (as its label, for screen readers and on hover)
export default function PhotosIcon({ count }: { count: number }): ReactElement {
  const label = count === 1 ? '1 photo' : `${count} photos`
  return (
    <span className="info-icon" role="img" aria-label={label} title={label}>
      {/* Camera, from Lucide's camera icon (ISC licence) */}
      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d="M14.5 4h-5L7 7H4a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2V9a2 2 0 0 0-2-2h-3l-2.5-3z" />
        <circle cx="12" cy="13" r="3" />
      </svg>
    </span>
  )
}
