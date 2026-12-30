import { useEffect, useState, type ReactElement } from 'react'
import { getDrawings, setTripCover, type Picture, type Trip } from '../api'
import { defaultPicture, hasDrawing } from './tripCovers'
import ConfirmDialog from '../shared/ConfirmDialog'
import TripCover from './TripCover'

// Picks a trip's cover picture: the default (picked from the trip's ID), or one of the pictures from the API.
// Click a picture then Save, or double-click it. Saving stores it on the trip, then tells the page which one was picked
export default function CoverPickerDialog({ trip, onClose, onPicked }: {
  trip: Trip | null // the trip to pick for. null = closed
  onClose: () => void
  onPicked: (tripId: string, cover: Picture | null) => void
}): ReactElement {

  // The pictures to pick from: the built-in drawings the web app can draw, except the trip's default, which is the Default option. null = still loading
  const [pictures, setPictures] = useState<Picture[] | null>(null)

  // The picture picked so far. null = the default
  const [picked, setPicked] = useState<Picture | null>(null)

  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  // Each time the dialog opens, load the pictures and start from the trip's current one.
  // A cover that isn't in the list (ex. a drawing that was removed, or the default's own drawing) shows as the default, which is what the card shows
  useEffect(() => {

    if (!trip) return

    setPictures(null)
    setPicked(null)
    setError('')

    // Ignore a reply that comes back after the dialog closed or moved to another trip
    let current = true

    getDrawings()
      .then((loaded) => {
        if (!current) return
        const drawable = loaded.filter((picture) => hasDrawing(picture.id) && picture.id !== defaultPicture(trip.id))
        setPictures(drawable)
        setPicked(drawable.find((picture) => picture.id === trip.cover_id) ?? null)
      })
      .catch((err) => {
        if (current) setError(`Couldn't load the pictures: ${err.message}`)
      })

    return () => { current = false }
  }, [trip])

  // Stores a picture on the trip. Waits for a save already going, so a double-click doesn't save twice
  async function save(cover: Picture | null): Promise<void> {

    if (!trip || saving) return

    setSaving(true)
    setError('')

    try {
      await setTripCover(trip.id, cover?.id ?? null)
      onPicked(trip.id, cover)
    } catch (err) {
      setError(`Couldn't save the picture: ${(err as Error).message}`)
    } finally {
      setSaving(false)
    }
  }

  // The trip's saved picture, marked "Current". null = the default, ex. none picked, or one that isn't offered
  const currentId = pictures?.find((picture) => picture.id === trip?.cover_id)?.id ?? null

  return (
    <ConfirmDialog open={trip !== null} title="Choose a cover" confirmLabel="Save" busy={saving} confirmDisabled={pictures === null} closeOnClickAway onConfirm={() => save(picked)} onCancel={onClose}>
      {trip && (
        <>
          {pictures === null && !error && <p className="muted">Loading pictures...</p>}

          {/* The default first, then every picture, all on the trip's own water */}
          {pictures !== null && (
            <div className="cover-picker">
              {[null, ...pictures].map((picture, index) => (
                <button
                  key={picture?.id ?? 'default'}
                  type="button"
                  className="cover-option"
                  aria-label={picture ? `Picture ${index}` : 'Default'}
                  aria-pressed={(picked?.id ?? null) === (picture?.id ?? null)}
                  title={picture ? undefined : 'Default, picked for this trip'}
                  onClick={() => setPicked(picture)}
                  onDoubleClick={() => save(picture)}
                  disabled={saving}
                >
                  <TripCover id={trip.id} cover={picture?.id ?? null} />

                  {/* "Default" on the default, and "Current" on the trip's saved picture (both, if that's the default) */}
                  <span className="cover-option-labels">
                    {picture === null && <span className="cover-option-label">Default</span>}
                    {(picture?.id ?? null) === currentId && <span className="cover-option-label">Current</span>}
                  </span>
                </button>
              ))}
            </div>
          )}

          {error && <p className="error">{error}</p>}
        </>
      )}
    </ConfirmDialog>
  )
}
