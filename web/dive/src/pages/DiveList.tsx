import { useEffect, useState, type ReactElement } from 'react'
import { Link } from 'react-router'
import { getTrips } from '../api'
import DiveSelectionActions from '../components/DiveSelectionActions'
import DiveTable from '../components/DiveTable'
import LatestDiveCard from '../components/LatestDiveCard'
import { useDiveList } from '../useDiveList'

// Home page: every dive in a table, newest first
export default function DiveList({ mapsKey, readOnly = false }: { mapsKey: string, readOnly?: boolean }): ReactElement {

  // The dives, the checked ones, and saving names typed into the table (shared with a trip's page)
  const { dives, error, selected, toggleOne, toggleAll, saveName, reload } = useDiveList()

  // Trip names by ID, for the link to each dive's trip
  const [tripNames, setTripNames] = useState<Map<string, string>>(new Map())

  // The trips the dives are in, as text, ex. "t-1 t-2". null until the dives have loaded
  const tripIds = dives === null ? null : [...new Set(dives.map((dive) => dive.trip_id).filter((id) => id !== null))].sort().join(' ')

  // Read the trip names once the dives are in, and again when their trips change (ex. dives added to a new trip),
  // not on every name edit. If this fails the table just shows no trip links
  useEffect(() => {

    if (tripIds === null) return

    // Set by the cleanup when the trips change again, so a slow earlier answer can't replace newer names
    let ignore = false

    getTrips()
      .then((trips) => { if (!ignore) setTripNames(new Map(trips.map((trip) => [trip.id, trip.name]))) })
      .catch(() => { if (!ignore) setTripNames(new Map()) })

    return () => { ignore = true }
  }, [tripIds])

  // CASE: Error loading
  if (error) {
    return <p className="error">Couldn't load dives: {error}</p>
  }

  // CASE: Loading dives, dives not set yet
  if (dives === null) {
    return <p className="muted">Loading dives...</p>
  }

  // CASE: Loaded but no dives available
  if (dives.length === 0) {
    return (
      <div className="empty">
        <p>No dives yet</p>
        {!readOnly && <Link className="button" to="/upload">Upload a dive log</Link>}
      </div>
    )
  }

  return (
    <>
      { /* Page header */ }
      <div className="page-head page-head-row">
        
        { /* Page title */ }
        <h1>Dives</h1>

        {/* Add to trip and Delete, to the right of the header, only when at least one dive is checked */}
        {!readOnly && <DiveSelectionActions dives={dives} selected={selected} onChanged={reload} />}
      </div>

      {/* A small look at the latest dive. If dives[0] changes, it reloads */}
      <LatestDiveCard key={dives[0].id} mapsKey={mapsKey} />

      {/* Dive Table */}
      <DiveTable dives={dives} selected={selected} readOnly={readOnly}
        onToggleOne={toggleOne} onToggleAll={toggleAll} onSaveName={saveName} tripNames={tripNames} />
    </>
  )
}
