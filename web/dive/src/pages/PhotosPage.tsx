import { useEffect, useState } from 'react'
import { getPhotos, type Photo } from '../api'
import PhotosTab from '../components/PhotosTab'
import PhotoTile from '../components/PhotoTile'

// Every photo the user uploaded, newest first: on a dive, in a trip, or neither. Photos added here are on neither.
// Read-only (the demo) just shows them
export default function PhotosPage({ readOnly = false }: { readOnly?: boolean }) {

  // null while loading
  const [photos, setPhotos] = useState<Photo[] | null>(null)
  const [error, setError] = useState('')

  // Reloading keeps the photos shown until the new list arrives
  function load(): void {
    setError('')
    getPhotos()
      .then(setPhotos)
      .catch((err) => setError(err instanceof Error ? err.message : String(err)))
  }

  useEffect(load, [])

  return (
    <>
      <div className="page-head">
        <h1>Photos</h1>
      </div>

      {readOnly ? (
        <>
          {error && <p className="error">Couldn't load the photos: {error}</p>}
          {photos === null && !error && <p className="muted">Loading photos...</p>}
          {photos?.length === 0 && <p className="muted">No photos yet.</p>}
          {photos && photos.length > 0 && (
            <div className="photo-grid photo-grid-large">
              {photos.map((photo) => <PhotoTile key={photo.id} photo={photo} withDay />)}
            </div>
          )}
        </>
      ) : (
        <PhotosTab
          photos={photos}
          error={error}
          onUploaded={load}
          onDeleted={(id) => setPhotos((list) => list?.filter((photo) => photo.id !== id) ?? null)}
        />
      )}
    </>
  )
}
