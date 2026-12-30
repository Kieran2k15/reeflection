import { useState } from 'react'
import PhotosTab from '../components/PhotosTab'
import PhotoTile from '../components/PhotoTile'
import PhotoViewer from '../components/PhotoViewer'
import { usePhotos } from '../usePhotos'

// Every photo the user uploaded, newest first: on a dive, in a trip, or neither. Photos added here are on neither.
// Read-only (the demo) just shows them
export default function PhotosPage({ readOnly = false }: { readOnly?: boolean }) {

  // null while loading
  const { photos, error, reload, remove } = usePhotos('all')

  // The photo open in the viewer (read-only; PhotosTab has its own)
  const [viewing, setViewing] = useState<string | null>(null)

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
              {photos.map((photo) => <PhotoTile key={photo.id} photo={photo} withDay onOpen={() => setViewing(photo.id)} />)}
            </div>
          )}
          {viewing && photos && <PhotoViewer photos={photos} id={viewing} readOnly onShow={setViewing} onClose={() => setViewing(null)} />}
        </>
      ) : (
        <PhotosTab
          photos={photos}
          error={error}
          onUploaded={reload}
          onDeleted={remove}
        />
      )}
    </>
  )
}
