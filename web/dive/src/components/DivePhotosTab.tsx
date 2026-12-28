import { useState, type ReactElement } from 'react'
import { Link } from 'react-router'
import { deletePhoto, type Photo } from '../api'
import { uploadPhotos, type PhotoUploadResult } from '../photoUploads'
import ConfirmDialog from './ConfirmDialog'
import PhotoTile from './PhotoTile'

// A dive's Photos tab: add photos (dropped or picked), and all of the dive's photos, each one deletable. With none yet,
// a big box to drop them in. Once there are some, a small "+ Add photos" tile at the start of the grid, like Trips
export default function DivePhotosTab({ diveId, photos, error, onUploaded, onDeleted }: {
  diveId: string
  photos: Photo[] | null
  error: string // loading the photos failed
  onUploaded: () => void // read the photos again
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

  async function upload(files: File[]): Promise<void> {
    if (files.length === 0 || progress) return

    setResults(null)
    setProgress({ done: 0, total: files.length })

    const done = await uploadPhotos(files, diveId, () => setProgress((p) => p && { ...p, done: p.done + 1 }))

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

      {results && <UploadSummary results={results} diveId={diveId} />}

      {/* Some: the small add tile, then the photos. How many is on the tab */}
      {photos !== null && photos.length > 0 && (
        <div className="photo-grid photo-grid-large">
          <AddPhotos tile progress={progress} onFiles={upload} />
          {photos.map((photo) => (
            <PhotoTile key={photo.id} photo={photo} onDelete={() => { setDeleteError(''); setDeleting(photo) }} />
          ))}
        </div>
      )}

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
// they stay there), and which couldn't be added and why
function UploadSummary({ results, diveId }: { results: PhotoUploadResult[], diveId: string }): ReactElement {

  const duplicates = results.filter((r) => r.uploaded?.duplicate).map((r) => r.uploaded!)
  const added = results.filter((r) => r.uploaded && !r.uploaded.duplicate).length
  const alreadyHere = duplicates.filter((d) => d.diveId === diveId).length
  const failed = results.filter((r) => r.error !== undefined)

  // Already on other dives: how many, and which dives
  const onOtherDives = duplicates.filter((d) => d.diveId !== null && d.diveId !== diveId)
  const otherDives = [...new Set(onOtherDives.map((d) => d.diveId!))]

  // Already uploaded without a dive (ex. to a trip)
  const noDive = duplicates.filter((d) => d.diveId === null).length

  const plural = (n: number, one: string, many: string) => (n === 1 ? one : many)

  return (
    <div className="photo-upload-summary" role="status">
      {added > 0 && <p>Added {added} {plural(added, 'photo', 'photos')}.</p>}
      {alreadyHere > 0 && <p className="muted">{alreadyHere} {plural(alreadyHere, 'was', 'were')} already on this dive.</p>}
      {onOtherDives.length > 0 && (
        <p className="muted">
          {onOtherDives.length} {plural(onOtherDives.length, 'was', 'were')} already on{' '}
          {otherDives.length === 1
            ? <Link to={`/dives/${otherDives[0]}?tab=photos`}>another dive</Link>
            : 'other dives'}
          , so {plural(onOtherDives.length, 'it stays', 'they stay')} there.
        </p>
      )}
      {noDive > 0 && <p className="muted">{noDive} {plural(noDive, 'was', 'were')} already uploaded, not on a dive.</p>}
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
