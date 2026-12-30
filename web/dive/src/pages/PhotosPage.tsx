import PhotosTab from '../components/PhotosTab'
import PhotoTile from '../components/PhotoTile'
import { usePhotos } from '../usePhotos'

// Every photo the user uploaded, newest first: on a dive, in a trip, or neither. Photos added here are on neither.
// Read-only (the demo) just shows them
export default function PhotosPage({ readOnly = false }: { readOnly?: boolean }) {

  // null while loading
  const { photos, error, reload, remove } = usePhotos('all')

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
          onUploaded={reload}
          onDeleted={remove}
        />
      )}
    </>
  )
}
