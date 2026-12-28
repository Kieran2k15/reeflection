import type { ReactElement } from 'react'
import { photoURL, type Photo } from '../api'
import { formatTime } from '../format'

// When a photo was taken, ex. "7:01 PM" (the camera's clock), or null if it doesn't say
export function photoTime(photo: Photo): string | null {
  return photo.taken_at ? formatTime(photo.taken_at.slice(11)) : null
}

// One photo's thumbnail, cropped to fill its tile, with when it was taken along the bottom. Opens full size when
// clicked. With onDelete, a delete button in the corner
export default function PhotoTile({ photo, onDelete }: { photo: Photo, onDelete?: () => void }): ReactElement {

  const time = photoTime(photo)

  return (
    <div className="photo-tile">
      <a href={photoURL(photo.id, 'full')} target="_blank" rel="noreferrer">
        <img src={photoURL(photo.id, 'thumb')} alt={time ? `Photo taken at ${time} (opens full size)` : 'Photo (opens full size)'} loading="lazy" />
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
