import type { ReactElement } from 'react'
import type { Photo } from '../api'
import PhotoTile from './PhotoTile'

// How many photos an Overview shows: one row of them (two on a phone). All of them are on its Photos tab
export const OVERVIEW_PHOTOS = 4

// The Photos panel on a dive's or trip's Overview: its first few photos, and a link to the Photos tab for the rest and
// for adding more. With none yet, just a slim prompt to add some (nothing for a read-only session). Nothing while they load
export default function PhotosPanel({ photos, readOnly, heading, addLabel, withDay = false, onShowAll }: {
  photos: Photo[] | null
  readOnly: boolean
  heading?: string // ex. "Photos" on a trip's page, with the link to all of them beside it. None on a dive's
  addLabel: string // the prompt with none yet, ex. "Add photos from this dive"
  withDay?: boolean // the day on each photo too, for a trip
  onShowAll: () => void // opens the Photos tab
}): ReactElement | null {

  if (photos === null) return null

  if (photos.length === 0) {
    if (readOnly) return null
    return (
      <button type="button" className="add-prompt" onClick={onShowAll}>
        {/* A camera */}
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
          <path d="M4 8h3l2-3h6l2 3h3v11H4z" />
          <circle cx="12" cy="13" r="3.5" />
        </svg>
        {addLabel}
      </button>
    )
  }

  const showAll = !readOnly && (
    <button className="link-button" onClick={onShowAll}>
      {photos.length === 1 ? 'All photos →' : `All ${photos.length} photos →`}
    </button>
  )

  // With a heading, the link to all of them is beside it. Without one, under the photos on the right
  return (
    <section className="panel" aria-label={heading ? undefined : 'Photos'}>
      {heading && (
        <div className="panel-head">
          <h2>{heading}</h2>
          {showAll}
        </div>
      )}
      <div className="photo-grid">
        {photos.slice(0, OVERVIEW_PHOTOS).map((photo) => <PhotoTile key={photo.id} photo={photo} withDay={withDay} />)}
      </div>
      {!heading && showAll && <p className="photo-panel-more">{showAll}</p>}
    </section>
  )
}
