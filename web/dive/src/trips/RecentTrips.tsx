import { useEffect, useState, type ReactElement } from 'react'
import { Link } from 'react-router'
import { getTrips, type Trip } from '../api'
import TripLabel from './TripLabel'

// Trips list cap
const RECENT_TRIPS = 5

// Recent trips on the Summary page: cover, name, dates and number of dives, linking to each trip.
// The same rows as the trip menu on a dive's page.
// Hidden until there's a trip with dives, and if the trips can't be loaded (the page doesn't need them)
export default function RecentTrips(): ReactElement | null {

  // null = loading
  const [trips, setTrips] = useState<Trip[] | null>(null)

  useEffect(() => {

    // Set by the cleanup below when the page closes, so a slow answer doesn't update a page that's gone
    let ignore = false

    getTrips()
      .then((list) => { if (!ignore) setTrips(list) })
      .catch(() => { if (!ignore) setTrips([]) })

    return () => { ignore = true }
  }, [])

  // Trips with dives only: a trip just made, with nothing in it yet, isn't worth showing here
  const withDives = trips?.filter((trip) => trip.dive_count > 0) ?? []

  if (withDives.length === 0) return null

  return (
    <section className="panel">
      <div className="panel-head">
        <h2>Recent trips</h2>
        <Link to="/trips">All {trips?.length}</Link>
      </div>

      <ul className="trip-list">
        {withDives.slice(0, RECENT_TRIPS).map((trip) => (
          <li key={trip.id}>
            <Link to={`/trips/${trip.id}`} className="trip-list-link">
              <TripLabel trip={trip} />
            </Link>
          </li>
        ))}
      </ul>
    </section>
  )
}
