import { useEffect, useMemo, useState } from 'react'
import { getTrips, listDives, type Dive, type Trip } from '../api'
import PhotosTab from './PhotosTab'
import PhotoTile from './PhotoTile'
import PhotoViewer from './PhotoViewer'
import PhotoSections, { photoSections, sectionPhotos } from './PhotoSections'
import { usePhotos } from './usePhotos'

// Every photo the user uploaded, newest first, under a heading for each trip, each dive outside a trip, and each day's
// photos on no dive or trip (PhotoSections). Photos added here are on neither. Read-only (the demo) just shows them
export default function PhotosPage({ readOnly = false }: { readOnly?: boolean }) {

  // null while loading
  const { photos, error, reload, remove } = usePhotos('all')

  // The photo open in the viewer (read-only; PhotosTab has its own)
  const [viewing, setViewing] = useState<string | null>(null)

  // The trips and dives, to put the photos under them. null while loading. If they don't load, the photos show in one
  // grid, ungrouped
  const [tripsAndDives, setTripsAndDives] = useState<{ trips: Trip[], dives: Dive[] } | 'failed' | null>(null)

  useEffect(() => {
    let current = true
    Promise.all([getTrips(), listDives()])
      .then(([trips, dives]) => { if (current) setTripsAndDives({ trips, dives }) })
      .catch(() => { if (current) setTripsAndDives('failed') })
    return () => { current = false }
  }, [])

  // In sections. undefined (one grid) when none of the photos is on a dive or in a trip, or they didn't load
  const sections = useMemo(() => {
    if (!photos || !tripsAndDives || tripsAndDives === 'failed') return undefined
    const all = photoSections(photos, tripsAndDives.trips, tripsAndDives.dives)
    return all.some((section) => section.kind !== 'day') ? all : undefined
  }, [photos, tripsAndDives])

  // Loading until the trips are in too, so the photos don't show in one grid and then jump into their trips
  const shown = tripsAndDives === null ? null : photos

  return (
    <>
      <div className="page-head">
        <h1>Photos</h1>
      </div>

      {readOnly ? (
        <>
          {error && <p className="error">Couldn't load the photos: {error}</p>}
          {shown === null && !error && <p className="muted">Loading photos...</p>}
          {shown?.length === 0 && <p className="muted">No photos yet.</p>}
          {shown && shown.length > 0 && (
            sections
              ? <PhotoSections sections={sections} tile={(photo, apart) => <PhotoTile key={photo.id} photo={photo} withDay apart={apart} onOpen={() => setViewing(photo.id)} />} />
              : <div className="photo-grid photo-grid-large">
                  {shown.map((photo) => <PhotoTile key={photo.id} photo={photo} withDay onOpen={() => setViewing(photo.id)} />)}
                </div>
          )}
          {viewing && shown && <PhotoViewer photos={sections ? sections.flatMap(sectionPhotos) : shown} id={viewing} readOnly onShow={setViewing} onClose={() => setViewing(null)} />}
        </>
      ) : (
        <PhotosTab
          photos={shown}
          sections={sections}
          error={error}
          onUploaded={reload}
          onDeleted={remove}
        />
      )}
    </>
  )
}
