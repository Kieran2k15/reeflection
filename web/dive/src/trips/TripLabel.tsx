import { type ReactElement } from 'react'
import { type Trip } from '../api'
import { formatDateRange } from '../shared/format'
import TripCover from './TripCover'

// A trip on one line: a small cover, its name, and its dates and number of dives under the name.
// Used by the trip menu on a dive's page and by Recent trips on the Summary page
export default function TripLabel({ trip }: { trip: Trip }): ReactElement {
  return (
    <span className="trip-label">
      <TripCover id={trip.id} cover={trip.cover_id} />
      <span className="trip-label-text">
        <span className="trip-label-name">{trip.name}</span>
        <span className="muted">
          {trip.first_dive && trip.last_dive ? `${formatDateRange(trip.first_dive, trip.last_dive)} · ` : ''}
          {trip.dive_count} {trip.dive_count === 1 ? 'dive' : 'dives'}
        </span>
      </span>
    </span>
  )
}
