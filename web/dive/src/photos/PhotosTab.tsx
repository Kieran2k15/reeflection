import { useState, type ReactElement } from 'react'
import { Link } from 'react-router'
import { deletePhoto, type Photo, type PhotoPlace, type UploadedPhoto } from '../api'
import { uploadPhotos, type PhotoUploadResult } from './photoUploads'
import ConfirmDialog from '../shared/ConfirmDialog'
import PhotoTile from './PhotoTile'
import PhotoViewer from './PhotoViewer'

// A dive's or trip's Photos tab: add photos (dropped or picked), and all of its photos, each one deletable. A trip's are
// its own and its dives', and photos added there are the trip's own. With no place, every photo (the Photos page), and
// photos added there are on no dive or trip. With none yet, a big box to drop them in. Once
// there are some, a small "+ Add photos" tile at the start of the grid, like Trips
export default function PhotosTab({ place, photos, error, onUploaded, onDeleted }: {
  place?: PhotoPlace // where photos added here go
  photos: Photo[] | null
  error: string // loading the photos failed
  onUploaded: () => void // read the photos again (also after one is moved to another dive or trip)
  onDeleted: (id: string) => void
}): ReactElement {

  // The upload going on: how many of how many are done
  const [progress, setProgress] = useState<{ done: number, total: number } | null>(null)

  // What happened to the last upload's photos
  const [results, setResults] = useState<PhotoUploadResult[] | null>(null)

  // The photo being deleted (asked first), and whether that failed
  const [deleting, setDeleting] = useState<Photo | null>(null)
  const [deleteBusy, setDeleteBusy] = useState(false)
  const [deleteError, setDeleteError] = useState('')

  // The photo open in the viewer
  const [viewing, setViewing] = useState<string | null>(null)

  async function upload(files: File[]): Promise<void> {
    if (files.length === 0 || progress) return

    setResults(null)
    setProgress({ done: 0, total: files.length })

    const done = await uploadPhotos(files, place, () => setProgress((p) => p && { ...p, done: p.done + 1 }))

    setProgress(null)
    setResults(done)
    onUploaded()
  }

  async function confirmDelete(): Promise<void> {
    if (!deleting) return
    setDeleteBusy(true)
    setDeleteError('')
    try {
      await deletePhoto(deleting.id)
      onDeleted(deleting.id)
      setDeleting(null)
    } catch (err) {
      setDeleteError(err instanceof Error ? err.message : String(err))
    } finally {
      setDeleteBusy(false)
    }
  }

  return (
    <>
      {error && <p className="error">Couldn't load the photos: {error}</p>}

      {photos === null && !error && <p className="muted">Loading photos...</p>}

      {/* None yet: the big box */}
      {photos !== null && photos.length === 0 && <AddPhotos progress={progress} onFiles={upload} />}

      {results && <UploadSummary results={results} shown={photos ?? []} />}

      {/* Some: the small add tile, then the photos. How many is on the tab */}
      {photos !== null && photos.length > 0 && (
        <div className="photo-grid photo-grid-large">
          <AddPhotos tile progress={progress} onFiles={upload} />
          {photos.map((photo) => (
            <PhotoTile key={photo.id} photo={photo} withDay={!place || 'tripId' in place} onOpen={() => setViewing(photo.id)} onDelete={() => { setDeleteError(''); setDeleting(photo) }} />
          ))}
        </div>
      )}

      {viewing && photos && <PhotoViewer photos={photos} id={viewing} onShow={setViewing} onChanged={onUploaded} onClose={() => setViewing(null)} />}

      <ConfirmDialog
        open={deleting !== null}
        title="Delete this photo?"
        confirmLabel="Delete"
        danger
        busy={deleteBusy}
        onConfirm={confirmDelete}
        onCancel={() => setDeleting(null)}
      >
        <p>It can't be undone.</p>
        {deleteError && <p className="error">{deleteError}</p>}
      </ConfirmDialog>
    </>
  )
}

// Where photos are dropped, or clicked to pick them: a big box, or with tile a small one the size of a photo.
// Shows the upload's progress while it runs
function AddPhotos({ tile = false, progress, onFiles }: {
  tile?: boolean
  progress: { done: number, total: number } | null
  onFiles: (files: File[]) => void
}): ReactElement {

  // A photo is being dragged over it
  const [dragging, setDragging] = useState(false)

  const classes = (tile ? 'photo-tile photo-add' : 'drop-zone') + (dragging ? ' dragging' : '')

  return (
    <label
      className={classes}
      onDragOver={(e) => {
        e.preventDefault() // without this the browser opens the photo instead
        setDragging(true)
      }}
      onDragLeave={() => setDragging(false)}
      onDrop={(e) => {
        e.preventDefault()
        setDragging(false)
        onFiles(Array.from(e.dataTransfer.files))
      }}
    >
      <input
        type="file"
        multiple
        accept="image/*"
        disabled={progress !== null}
        onChange={(e) => {
          onFiles(Array.from(e.target.files ?? []))
          e.target.value = '' // so picking the same photos again still counts as a change
        }}
      />
      {progress && <strong>Adding photos... {progress.done} of {progress.total}</strong>}
      {!progress && tile && <strong>+ Add photos</strong>}
      {!progress && !tile && (
        <>
          <strong>Drop photos here</strong>
          <span className="muted">JPEG, PNG or WebP</span>
        </>
      )}
    </label>
  )
}

// What happened to an upload's photos: how many were added, how many were already uploaded (and where they are, since
// they stay there), and which couldn't be added and why. shown: the photos on this tab, so a photo already uploaded
// here (to this dive, or to this trip or one of its dives) says so
function UploadSummary({ results, shown }: { results: PhotoUploadResult[], shown: Photo[] }): ReactElement {

  const duplicates = results.filter((r) => r.uploaded?.duplicate).map((r) => r.uploaded!)
  const added = results.filter((r) => r.uploaded && !r.uploaded.duplicate).length
  const failed = results.filter((r) => r.error !== undefined)

  const here = new Set(shown.map((p) => p.id))
  const alreadyHere = duplicates.filter((d) => here.has(d.id)).length

  // Already on another dive or in another trip: how many, and where (a link when it's one place)
  const elsewhere = duplicates.filter((d) => !here.has(d.id) && (d.diveId || d.tripId))
  const places = [...new Set(elsewhere.map(placeLink))]

  // Already uploaded to no dive or trip
  const nowhere = duplicates.filter((d) => !here.has(d.id) && !d.diveId && !d.tripId).length

  const plural = (n: number, one: string, many: string) => (n === 1 ? one : many)

  return (
    <div className="photo-upload-summary" role="status">
      {added > 0 && <p>Added {added} {plural(added, 'photo', 'photos')}.</p>}
      {alreadyHere > 0 && <p className="muted">{alreadyHere} {plural(alreadyHere, 'was', 'were')} already here.</p>}
      {elsewhere.length > 0 && (
        <p className="muted">
          {elsewhere.length} {plural(elsewhere.length, 'was', 'were')} already on{' '}
          {places.length === 1
            ? <Link to={places[0]}>{elsewhere[0].diveId ? 'another dive' : 'another trip'}</Link>
            : 'other dives or trips'}
          , so {plural(elsewhere.length, 'it stays', 'they stay')} there.
        </p>
      )}
      {nowhere > 0 && <p className="muted">{nowhere} {plural(nowhere, 'was', 'were')} already uploaded, not on a dive or trip.</p>}
      {failed.length > 0 && (
        <>
          <p className="error">{failed.length} couldn't be added:</p>
          <ul className="photo-upload-errors">
            {failed.map((r, i) => <li key={i}><strong>{r.file.name}</strong>: {r.error}</li>)}
          </ul>
        </>
      )}
    </div>
  )
}

// The Photos tab of the dive or trip a photo already uploaded is on
function placeLink(photo: UploadedPhoto): string {
  return photo.diveId ? `/dives/${photo.diveId}?tab=photos` : `/trips/${photo.tripId}?tab=photos`
}
