import { useState, type ReactElement } from 'react'
import { Link } from 'react-router'
import PhotoTile from '../photos/PhotoTile'
import PhotoViewer from '../photos/PhotoViewer'
import { usePhotos } from '../photos/usePhotos'

// How many photos the Summary page shows: two rows of four, so the latest dive under them stays in view (two rows of
// three on a phone: the CSS hides the last two)
export const LATEST_PHOTOS = 8

// The newest photos on the Summary page, by when they were taken, linking to the Photos page for the rest. A click
// opens the viewer, going through these. While they load, empty tiles hold their place, so the latest dive under them
// doesn't jump down when they come. Hidden with no photos, and if they can't be loaded (the page doesn't need them)
export default function LatestPhotosPanel({ readOnly }: { readOnly: boolean }): ReactElement | null {

  const { photos, error, reload, remove } = usePhotos('all')

  // The photo open in the viewer
  const [viewing, setViewing] = useState<string | null>(null)

  if (error || photos?.length === 0) return null

  // Loading: the panel, with empty tiles
  if (!photos) {
    return (
      <section className="panel" aria-busy="true">
        <div className="panel-head">
          <h2>Latest photos</h2>
        </div>
        <div className="photo-grid photo-grid-latest" aria-hidden="true">
          {Array.from({ length: LATEST_PHOTOS }, (_, i) => <div key={i} className="photo-tile" />)}
        </div>
      </section>
    )
  }

  const latest = photos.slice(0, LATEST_PHOTOS)

  return (
    <section className="panel">
      <div className="panel-head">
        <h2>Latest photos</h2>
        <Link to="/photos">All {photos.length}</Link>
      </div>

      <div className="photo-grid photo-grid-latest">
        {latest.map((photo) => <PhotoTile key={photo.id} photo={photo} withDay onOpen={() => setViewing(photo.id)} />)}
      </div>

      {viewing && (
        <PhotoViewer
          photos={latest}
          id={viewing}
          readOnly={readOnly}
          onShow={setViewing}
          onChanged={reload}
          onDeleted={remove}
          onClose={() => setViewing(null)}
        />
      )}
    </section>
  )
}
