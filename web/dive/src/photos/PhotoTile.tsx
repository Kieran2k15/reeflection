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

// One photo's thumbnail, cropped to fill its tile, with when it was taken along the bottom (withDay: the day too, for
// a trip's photos). A click calls onOpen (its grid opens PhotoViewer). It's still a link to the full-size photo, so
// Cmd-click or a middle click opens that in a new tab. With onDelete, a delete button in the corner
export default function PhotoTile({ photo, withDay = false, onOpen, onDelete }: {
  photo: Photo
  withDay?: boolean
  onOpen?: () => void
  onDelete?: () => void
}): ReactElement {

  const time = photoTime(photo, withDay)

  return (
    <div className="photo-tile">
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
        {time && <span className="photo-time" aria-hidden="true">{time}</span>}
      </a>
      {onDelete && (
        <button type="button" className="photo-delete" aria-label={time ? `Delete the photo taken at ${time}` : 'Delete this photo'} onClick={onDelete}>
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
            <path d="M6 6l12 12M18 6L6 18" />
          </svg>
        </button>
      )}
    </div>
  )
}
