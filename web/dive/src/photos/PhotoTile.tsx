import type { ReactElement } from 'react'
import { photoURL, type Photo } from '../api'
import { formatTime } from '../shared/format'

// When a photo was taken (the camera's clock), ex. "7:01 PM", or with the day, "Nov 19, 7:01 PM". null if it doesn't say
export function photoTime(photo: Photo, withDay = false): string | null {
  if (!photo.taken_at) return null
  const time = formatTime(photo.taken_at.slice(11))
  if (!withDay) return time
  const [year, month, day] = photo.taken_at.slice(0, 10).split('-').map(Number)
  return `${new Date(year, month - 1, day).toLocaleDateString(undefined, { month: 'short', day: 'numeric' })}, ${time}`
}

// One photo's thumbnail, cropped to fill its tile. When it was taken is in its name, for screen readers (withDay: the
// day too, for a trip's photos), and in the viewer. A click calls onOpen (its grid opens PhotoViewer, where it can be
// deleted). It's still a link to the full-size photo, so Cmd-click or a middle click opens that in a new tab. With
// apart (ex. "Not on this dive"), a dashed outline and an unlinked-chain mark saying so: shown with a dive's photos,
// but not on it
export default function PhotoTile({ photo, withDay = false, apart, onOpen }: {
  photo: Photo
  withDay?: boolean
  apart?: string
  onOpen?: () => void
}): ReactElement {

  const time = photoTime(photo, withDay)

  return (
    <div className={apart ? 'photo-tile photo-tile-apart' : 'photo-tile'}>
      <a
        href={photoURL(photo.id, 'full')}
        target="_blank"
        rel="noreferrer"
        onClick={(e) => {
          // A plain click opens the viewer. With a key held (new tab or window), the link does what it does
          if (!onOpen || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return
          e.preventDefault()
          onOpen()
        }}
      >
        <img src={photoURL(photo.id, 'thumb')} alt={time ? `Photo taken at ${time}` : 'Photo'} loading="lazy" />
        {/* Inside the link, so a click on it opens the photo too */}
        {apart && (
          <span className="photo-apart" role="img" aria-label={apart} title={apart}>
            {/* A broken chain link */}
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <path d="M9 17H7A5 5 0 0 1 7 7h2" />
              <path d="M15 7h2a5 5 0 0 1 4 8" />
              <path d="M8 12h3" />
              <path d="M2 2l20 20" />
            </svg>
          </span>
        )}
      </a>
    </div>
  )
}
