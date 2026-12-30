import { useCallback, useState, type ReactElement } from 'react'
import { Link, useParams, useSearchParams } from 'react-router'
import { type Trip } from '../api'
import AddDivesDialog from '../components/AddDivesDialog'
import DiveSelectionActions from '../components/DiveSelectionActions'
import DiveSiteMap, { divePosition } from '../components/DiveSiteMap'
import DiveTable from '../components/DiveTable'
import PhotosPanel from '../components/PhotosPanel'
import PhotosTab from '../components/PhotosTab'
import TripHeader from '../components/TripHeader'
import TripSettings from '../components/TripSettings'
import { useDiveList } from '../useDiveList'
import { usePhotos } from '../usePhotos'

// The trip page's tabs
const TABS = [
  { name: 'overview', label: 'Overview' },
  { name: 'photos', label: 'Photos' },
  { name: 'settings', label: 'Settings' },
] as const

// /trips/:id: one trip. Its name and dates, then an Overview (a few photos, a map of all its dive sites, and its dives),
// a Photos tab (all its photos: its own, and its dives') and a Settings tab (delete the trip)
export default function TripPage({ mapsKey, readOnly }: { mapsKey: string, readOnly: boolean }): ReactElement {

  const { id = '' } = useParams()

  // The trip's dives, the checked ones, and saving names typed into the table (shared with the Dives page)
  const { dives, error, selected, toggleOne, toggleAll, saveName, reload } = useDiveList(id)

  // What the header found for this trip ID (null until it has checked), and the trip: null if there's no such trip.
  // The actions and "no dives yet" help wait for it, so a trip that doesn't exist (or is another user's) never shows them
  const [checked, setChecked] = useState<{ id: string, trip: Trip | null } | null>(null)
  const trip = checked?.id === id ? checked.trip : null

  // The Add dives dialog is open
  const [adding, setAdding] = useState(false)

  // Stable for each trip ID, since TripHeader loads the trip again whenever onLoaded changes
  const handleLoaded = useCallback((loaded: Trip | null): void => setChecked({ id, trip: loaded }), [id])

  // Which tab shows, in the address (ex. ?tab=photos) so a link or reload keeps it. Overview by default, and always for
  // read-only sessions, like a dive's page
  const [searchParams, setSearchParams] = useSearchParams()
  const tab = TABS.find(({ name }) => name === searchParams.get('tab') && !readOnly)?.name ?? 'overview'

  // The trip's photos: its own and its dives'. A few on the Overview, all of them on the Photos tab
  const { photos, error: photosError, reload: reloadPhotos, remove: removePhoto } = usePhotos(id ? { tripId: id } : undefined)

  // Dives moved into or out of the trip: its dives, and its photos (theirs come and go with them), read again
  async function reloadDivesAndPhotos(): Promise<void> {
    reloadPhotos()
    await reload()
  }

  // A photo deleted: gone from the photos, and the dives read again for their photo counts in the table
  function photoDeleted(photoId: string): void {
    removePhoto(photoId)
    reload()
  }

  // CASE: Error loading
  if (error) {
    return <p className="error">Couldn't load this trip's dives: {error}</p>
  }

  // CASE: still loading
  if (dives === null) {
    return <p className="muted">Loading trip...</p>
  }

  // The map only shows when some of the dives have GPS
  const showMap = mapsKey !== '' && dives.some((dive) => divePosition(dive) !== null)

  // Every dive site on the trip, one pin per site
  const map = showMap && (
    <section className="panel">
      <h2>Dive sites</h2>
      <DiveSiteMap dives={dives} mapsKey={mapsKey} className="dive-map-all" />
    </section>
  )

  // The first few photos, the rest on the Photos tab
  const photosPanel = trip && (
    <PhotosPanel photos={photos} readOnly={readOnly} heading="Photos" addLabel="Add photos from this trip" withDay
      onShowAll={() => setSearchParams({ tab: 'photos' }, { replace: true })} onChanged={reloadDivesAndPhotos} />
  )

  return (
    <>
      <Link to="/trips" className="back">← All trips</Link>

      { /* Page header: the trip's name and dates, with the actions for checked dives and Add dives on the right.
           Keyed on the dive count, so the dates and count load again after dives move */ }
      <div className="page-head page-head-row">
        <TripHeader key={`${id}-${dives.length}`} tripId={id} readOnly={readOnly} onLoaded={handleLoaded} />
        {!readOnly && trip && (
          <div className="list-actions">
            <DiveSelectionActions dives={dives} selected={selected} onChanged={reloadDivesAndPhotos} inTrip />
            <button className="button button-small" onClick={() => setAdding(true)}>+ Add dives</button>
          </div>
        )}
      </div>

      {/* Picks dives to put in this trip, then loads the trip's dives again */}
      {!readOnly && trip && (
        <AddDivesDialog
          tripId={id}
          open={adding}
          onClose={() => setAdding(false)}
          onAdded={() => {
            setAdding(false)
            reloadDivesAndPhotos()
          }}
        />
      )}

      {/* The tabs, once the trip is found. Read-only sessions just see the overview */}
      {!readOnly && trip && (
        <div className="tabs" role="group" aria-label="Trip page">
          {TABS.map(({ name, label }) => (
            <button
              key={name}
              aria-pressed={tab === name}
              className={tab === name ? 'tab active' : 'tab'}
              onClick={() => setSearchParams(name === 'overview' ? {} : { tab: name }, { replace: true })}
            >
              {label}
              {/* How many photos, once there are some */}
              {name === 'photos' && photos !== null && photos.length > 0 && <span className="tab-count">{photos.length}</span>}
            </button>
          ))}
        </div>
      )}

      {/* key: a fresh tab for each trip, so an upload's summary doesn't carry over */}
      {tab === 'photos' && trip && (
        <PhotosTab key={id} place={{ tripId: id }} photos={photos} error={photosError} onUploaded={reloadDivesAndPhotos} onDeleted={photoDeleted} />
      )}

      {tab === 'settings' && trip && <TripSettings trip={trip} />}

      {tab === 'overview' && (
        <>
          {/* CASE: no dives yet */}
          {dives.length === 0 && trip && (
            <div className="empty">
              <p>No dives in this trip yet.</p>
            </div>
          )}

          {/* The map, then the photos: side by side when there are both (stacked on a phone), else one under the other.
              With no photos yet, their slim prompt goes under the map */}
          {showMap && photos !== null && photos.length > 0
            ? <div className="dive-columns trip-overview-columns">{map}{photosPanel}</div>
            : <>{map}{photosPanel}</>}

          {dives.length > 0 && (
            <DiveTable dives={dives} selected={selected} readOnly={readOnly}
              onToggleOne={toggleOne} onToggleAll={toggleAll} onSaveName={saveName} />
          )}
        </>
      )}
    </>
  )
}
