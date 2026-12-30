import { type ReactElement } from 'react'
import { Link } from 'react-router'
import { type Trip } from '../api'
import { formatDateRange } from '../shared/format'
import { PencilIcon } from '../shared/InlineEdit'
import TripCover from './TripCover'
import PhotosIcon from '../photos/PhotosIcon'

// One trip on the Trips page: its picture, name, dates, number of dives and photos, linking to its dives.
// onEditCover adds a button over the picture to change it (not on read-only pages)
export default function TripCard({ trip, onEditCover }: { trip: Trip, onEditCover?: () => void }): ReactElement {
  return (
    <div className="panel trip-card">
      <Link to={`/trips/${trip.id}`} className="trip-card-link">
        <TripCover id={trip.id} cover={trip.cover_id} />

        <div className="trip-card-body">
          <span className="trip-card-name">{trip.name}</span>
          <span className="muted">
            {trip.first_dive && trip.last_dive ? formatDateRange(trip.first_dive, trip.last_dive) : 'No dives yet'}
          </span>
          <span className="muted trip-card-counts">
            {trip.dive_count} {trip.dive_count === 1 ? 'dive' : 'dives'}
            {/* A camera with how many photos, once there are some, like a dive in the Dives list */}
            {trip.photo_count > 0 && (
              <span className="trip-card-photos">
                <PhotosIcon count={trip.photo_count} />
                <span aria-hidden="true">{trip.photo_count}</span>
              </span>
            )}
          </span>
        </div>
      </Link>

      {/* Outside the link, since a button can't go inside one */}
      {onEditCover && (
        <button type="button" className="trip-cover-edit" onClick={onEditCover} aria-label={`Change the cover for ${trip.name}`} title="Change cover">
          <PencilIcon />
        </button>
      )}
    </div>
  )
}
