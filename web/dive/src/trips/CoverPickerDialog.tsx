import { useEffect, useState, type ReactElement } from 'react'
import { getDrawings, getPhotos, setTripCover, type Photo, type Picture, type Trip } from '../api'
import { photoTime } from '../photos/PhotoTile'
import { defaultPicture, hasDrawing } from './tripCovers'
import ConfirmDialog from '../shared/ConfirmDialog'
import TripCover from './TripCover'

type Tab = 'photos' | 'sketches'

// Picks a trip's cover: one of the trip's photos (its own and its dives'), or a sketch, with the default (picked from
// the trip's ID) first among the sketches. One pick from either tab. Click one then Save, or double-click it. Saving
// stores it on the trip, then tells the page which one was picked
export default function CoverPickerDialog({ trip, onClose, onPicked }: {
  trip: Trip | null // the trip to pick for. null = closed
  onClose: () => void
  onPicked: (tripId: string, cover: Picture | null) => void
}): ReactElement {

  // The trip's photos, and the sketches the web app can draw except the trip's default (the Default option).
  // null = still loading
  const [photos, setPhotos] = useState<Photo[] | null>(null)
  const [sketches, setSketches] = useState<Picture[] | null>(null)

  // The tab showing: where the current cover is. null until they've loaded
  const [tab, setTab] = useState<Tab | null>(null)

  // The picture picked so far, a photo's or a sketch's ID. null = the default
  const [picked, setPicked] = useState<string | null>(null)

  // Whether one has been clicked. Until then Save changes nothing: a cover the picker doesn't offer (ex. a photo moved
  // out of the trip since) shows as the default, and an untouched Save mustn't swap it for the default. Clicking
  // Default and saving does reset it
  const [chosen, setChosen] = useState(false)

  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  // The trip's photos couldn't be loaded: said on the Photos tab, and the sketches can still be picked
  const [photosError, setPhotosError] = useState('')

  // Each time the dialog opens, load both and start from the trip's current cover. A cover that isn't offered (ex. a
  // sketch that was removed, or a photo moved out of the trip) shows as the default
  useEffect(() => {

    if (!trip) return

    setPhotos(null)
    setSketches(null)
    setTab(null)
    setPicked(null)
    setChosen(false)
    setError('')
    setPhotosError('')

    // Ignore a reply that comes back after the dialog closed or moved to another trip
    let current = true

    // Each on its own: the sketches can be picked without the photos. Without the sketches (and the Default among them)
    // nothing can be, so that failure is the whole picker's
    Promise.allSettled([getPhotos({ tripId: trip.id }), getDrawings()])
      .then(([photosResult, drawingsResult]) => {
        if (!current) return

        if (drawingsResult.status === 'rejected') {
          setError(`Couldn't load the pictures: ${message(drawingsResult.reason)}`)
          return
        }

        const drawings = drawingsResult.value
        const tripPhotos = photosResult.status === 'fulfilled' ? photosResult.value : []
        if (photosResult.status === 'rejected') setPhotosError(`Couldn't load the trip's photos: ${message(photosResult.reason)}`)

        const drawable = drawings.filter((picture) => hasDrawing(picture.id) && picture.id !== defaultPicture(trip.id))
        const isPhoto = tripPhotos.some((photo) => photo.id === trip.cover_id)
        const isSketch = drawable.some((picture) => picture.id === trip.cover_id)
        setPhotos(tripPhotos)
        setSketches(drawable)
        setPicked(isPhoto || isSketch ? trip.cover_id : null)

        // Its photos first, unless the cover is a sketch picked on purpose (or there are no photos)
        setTab(isPhoto || (!isSketch && tripPhotos.length > 0) ? 'photos' : 'sketches')
      })

    return () => { current = false }
  }, [trip])

  // Stores a picture on the trip. Waits for a save already going, so a double-click doesn't save twice.
  // clicked: one was clicked (a double-click passes true, before its click's state has landed)
  async function save(cover: string | null, clicked = chosen): Promise<void> {

    if (!trip || saving) return

    // None clicked: close, keeping the cover as it is
    if (!clicked) {
      onClose()
      return
    }

    setSaving(true)
    setError('')

    try {
      await setTripCover(trip.id, cover)
      onPicked(trip.id, cover === null ? null : { id: cover })
    } catch (err) {
      setError(`Couldn't save the picture: ${(err as Error).message}`)
    } finally {
      setSaving(false)
    }
  }

  // The trip's saved cover, marked "Current". null = the default, ex. none picked, or one that isn't offered
  const offered = [...(photos ?? []), ...(sketches ?? [])]
  const currentId = offered.find((picture) => picture.id === trip?.cover_id)?.id ?? null

  // One choice: its picture, with "Default" and "Current" on it where they apply
  function option(tripId: string, id: string | null, label: string, title?: string): ReactElement {
    return (
      <button
        key={id ?? 'default'}
        type="button"
        className="cover-option"
        aria-label={label}
        aria-pressed={picked === id}
        title={title}
        onClick={() => { setPicked(id); setChosen(true) }}
        onDoubleClick={() => save(id, true)}
        disabled={saving}
      >
        <TripCover id={tripId} cover={id} />
        <span className="cover-option-labels">
          {id === null && <span className="cover-option-label">Default</span>}
          {id === currentId && <span className="cover-option-label">Current</span>}
        </span>
      </button>
    )
  }

  const loaded = photos !== null && sketches !== null

  return (
    <ConfirmDialog open={trip !== null} title="Choose a cover" confirmLabel="Save" busy={saving} confirmDisabled={!loaded} closeOnClickAway onConfirm={() => save(picked)} onCancel={onClose}>
      {trip && (
        <>
          {!loaded && !error && <p className="muted">Loading pictures...</p>}

          {loaded && (
            <>
              <div className="tabs cover-picker-tabs" role="group" aria-label="Covers">
                <button type="button" aria-pressed={tab === 'photos'} className={tab === 'photos' ? 'tab active' : 'tab'} onClick={() => setTab('photos')}>
                  Photos{photos.length > 0 && <span className="tab-count">{photos.length}</span>}
                </button>
                <button type="button" aria-pressed={tab === 'sketches'} className={tab === 'sketches' ? 'tab active' : 'tab'} onClick={() => setTab('sketches')}>
                  Sketches
                </button>
              </div>

              {tab === 'photos' && photos.length === 0 && (
                <div className="cover-picker cover-picker-empty">
                  {photosError
                    ? <p className="error">{photosError}</p>
                    : <p className="muted">No photos in this trip yet. Add them on the trip's Photos tab, then pick one here.</p>}
                </div>
              )}
              {tab === 'photos' && photos.length > 0 && (
                <div className="cover-picker">
                  {photos.map((photo, index) => option(trip.id, photo.id, `Photo ${index + 1}`, photoTime(photo, true) ?? undefined))}
                </div>
              )}

              {/* The default first, then every sketch, all on the trip's own water */}
              {tab === 'sketches' && (
                <div className="cover-picker">
                  {option(trip.id, null, 'Default', 'Default, picked for this trip')}
                  {sketches.map((sketch, index) => option(trip.id, sketch.id, `Sketch ${index + 1}`))}
                </div>
              )}
            </>
          )}

          {error && <p className="error">{error}</p>}
        </>
      )}
    </ConfirmDialog>
  )
}

// What went wrong, as words
function message(reason: unknown): string {
  return reason instanceof Error ? reason.message : String(reason)
}
