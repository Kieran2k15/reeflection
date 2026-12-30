import { useEffect, useRef, useState, type MouseEvent, type ReactElement, type ReactNode } from 'react'
import { Link } from 'react-router'
import { deletePhoto, getDive, getPhotoFile, getTrip, listDives, photoURL, updatePhoto, type Dive, type Photo, type Trip } from '../api'
import { formatDate, formatDiveWhen, formatTime } from '../shared/format'
import { PencilIcon } from '../shared/InlineEdit'
import TripPicker from '../trips/TripPicker'

// When a photo was taken, in full, ex. "Tuesday, December 16, 2026 at 7:01 PM". null if the photo doesn't say
export function photoTakenAt(photo: Photo): string | null {
  return photo.taken_at ? formatTakenAt(photo.taken_at) : null
}

// The name a downloaded photo is saved as: when it was taken, ex. "photo-2026-12-16-19-01-12.jpg", or its ID if it
// doesn't say
export function photoFileName(photo: Photo): string {
  return `photo-${photo.taken_at ? photo.taken_at.replace(/[:T]/g, '-') : photo.id}.jpg`
}

// A local time like "2026-12-16T19:01:12", in full
function formatTakenAt(takenAt: string): string {
  const [year, month, day] = takenAt.slice(0, 10).split('-').map(Number)
  const date = new Date(year, month - 1, day).toLocaleDateString(undefined, { weekday: 'long', year: 'numeric', month: 'long', day: 'numeric' })
  return `${date} at ${formatTime(takenAt.slice(11))}`
}

// A popup over the page showing one of photos, big, with when it was taken and where it is beside it (below on a
// phone, where it fills the screen). Back and forward go through photos (also the arrow keys). Closes with the X,
// Escape, or a click outside it. id: the photo showing; onShow: show another. Unless readOnly, its trip and dive can
// be changed there; onChanged then reads the photos again (a photo moved off this dive or trip leaves its grid). With
// onDeleted, it can be deleted there too, which then takes it out of photos
export default function PhotoViewer({ photos, id, readOnly = false, onShow, onChanged = () => {}, onDeleted, onClose }: {
  photos: Photo[]
  id: string
  readOnly?: boolean
  onShow: (id: string) => void
  onChanged?: () => void
  onDeleted?: (id: string) => void
  onClose: () => void
}): ReactElement | null {

  const ref = useRef<HTMLDialogElement>(null)

  // Saving the photo failed: why. Cleared by the next photo
  const [downloadError, setDownloadError] = useState('')
  useEffect(() => setDownloadError(''), [id])

  // The photo showing now, for a download that fails after another photo is showing: that failure isn't this one's
  const showingId = useRef(id)
  showingId.current = id

  // Whether the last mouse press was outside the popup: a click off it closes it, but not a drag that ends there
  const pressedOutside = useRef(false)

  const index = photos.findIndex((photo) => photo.id === id)
  const photo = photos[index]
  const previous = photos[index - 1]
  const next = photos[index + 1]

  // Opens as a modal over the page. Closed (not just removed) when it goes, so the browser puts the focus back where it
  // was, on the photo that opened it
  useEffect(() => {
    const dialog = ref.current
    if (dialog && !dialog.open) dialog.showModal()
    return () => dialog?.close()
  }, [])

  // The arrow keys go back and forward. On the page, not the popup: the button pressed last can go (at the end), taking
  // the focus with it. Not while typing (the trip search, the date picker): there they move the cursor
  useEffect(() => {
    function arrows(event: KeyboardEvent): void {
      if (event.target instanceof Element && event.target.closest('input, select, textarea')) return
      if (event.key === 'ArrowLeft' && previous) onShow(previous.id)
      if (event.key === 'ArrowRight' && next) onShow(next.id)
    }
    document.addEventListener('keydown', arrows)
    return () => document.removeEventListener('keydown', arrows)
  }, [previous, next, onShow])

  // Where it was in the list, and what it was, for when it goes: it stays showing until the next one does (the <dialog>
  // mustn't go, or it would come back closed)
  const lastIndex = useRef(index)
  const lastPhoto = useRef(photo)
  if (photo) {
    lastIndex.current = index
    lastPhoto.current = photo
  }

  // The photo went (ex. moved to another dive, or deleted): the one that took its place, or the one before it at the
  // end. None left: nothing to show
  useEffect(() => {
    if (photo) return
    const instead = photos[Math.min(lastIndex.current, photos.length - 1)]
    if (instead) onShow(instead.id)
    else onClose()
  }, [photo])

  const showing = photo ?? lastPhoto.current
  if (!showing) return null

  // Outside the popup: on the dimmed page around it (the backdrop counts as the dialog itself)
  function isOutside(event: MouseEvent<HTMLDialogElement>): boolean {
    const box = event.currentTarget.getBoundingClientRect()
    const inside = event.clientX >= box.left && event.clientX <= box.right && event.clientY >= box.top && event.clientY <= box.bottom
    return event.target === event.currentTarget && !inside
  }

  const taken = photoTakenAt(showing)

  // Saves the photo showing (its full-size copy) to the computer
  async function download(photo: Photo): Promise<void> {
    setDownloadError('')
    try {
      const url = URL.createObjectURL(await getPhotoFile(photo.id))
      const link = document.createElement('a')
      link.href = url
      link.download = photoFileName(photo)
      link.click()
      setTimeout(() => URL.revokeObjectURL(url), 1000) // once the browser has started saving it
    } catch (err) {
      if (showingId.current === photo.id) setDownloadError(err instanceof Error ? err.message : String(err))
    }
  }

  return (
    <dialog
      ref={ref}
      className="photo-viewer"
      aria-label="Photo"
      // Esc: the browser fires "cancel". The parent closes it (it stops showing the viewer)
      onCancel={(e) => { e.preventDefault(); onClose() }}
      onMouseDown={(e) => { pressedOutside.current = isOutside(e) }}
      onClick={(e) => { if (pressedOutside.current && isOutside(e)) onClose() }}
    >
      <div className="photo-viewer-stage">
        <img
          key={showing.id} // a new <img>, so the last photo doesn't show while the next one loads
          src={photoURL(showing.id, 'full')}
          alt={taken ? `Photo taken ${taken}` : 'Photo'}
          width={showing.width ?? undefined}
          height={showing.height ?? undefined}
        />

        {photos.length > 1 && <span className="photo-viewer-count">{index + 1} of {photos.length}</span>}

        <button type="button" className="photo-viewer-button photo-viewer-download" onClick={() => download(showing)} aria-label="Download photo" title="Download">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <path d="M12 4v11M7 10l5 5 5-5M5 20h14" />
          </svg>
        </button>

        <button type="button" className="photo-viewer-button photo-viewer-close" onClick={onClose} aria-label="Close" title="Close">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
            <path d="M6 6l12 12M18 6L6 18" />
          </svg>
        </button>

        {previous && (
          <button type="button" className="photo-viewer-button photo-viewer-previous" onClick={() => onShow(previous.id)} aria-label="Previous photo" title="Previous">
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <path d="M15 5l-7 7 7 7" />
            </svg>
          </button>
        )}
        {next && (
          <button type="button" className="photo-viewer-button photo-viewer-next" onClick={() => onShow(next.id)} aria-label="Next photo" title="Next">
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <path d="M9 5l7 7-7 7" />
            </svg>
          </button>
        )}
      </div>

      <aside className="photo-viewer-info">
        {downloadError && <p className="error">Couldn't download it: {downloadError}</p>}
        <PhotoDetails key={`details-${showing.id}`} photo={showing} readOnly={readOnly} onChanged={onChanged} onLeave={onClose} />
        {!readOnly && onDeleted && <PhotoDelete key={`delete-${showing.id}`} photo={showing} onDeleted={onDeleted} />}
      </aside>
    </dialog>
  )
}

// Where a photo is: a dive, or a trip as the trip's own photo, or neither
type Place = { dive_id: string | null, trip_id: string | null }

// When the photo was taken, then its trip and dive, each as a link, looked up by ID. A dive's photo is in the dive's
// trip (if it has one); a trip's own photo is on no dive. The trip and dive show once they've loaded. onLeave:
// following a link. Unless readOnly, each can be changed, saved as soon as it's picked: a trip, then a dive in it, or
// a dive, which brings its trip. A trip the dive isn't in clears the dive (the photo becomes the trip's own)
function PhotoDetails({ photo, readOnly, onChanged, onLeave }: {
  photo: Photo
  readOnly: boolean
  onChanged: () => void
  onLeave: () => void
}): ReactElement {

  // Where it is: from the photo, then as changed here (until the photos are read again)
  const [place, setPlace] = useState<Place>({ dive_id: photo.dive_id, trip_id: photo.trip_id })
  useEffect(() => setPlace({ dive_id: photo.dive_id, trip_id: photo.trip_id }), [photo.dive_id, photo.trip_id])

  // When it was taken, the same way
  const [takenAt, setTakenAt] = useState(photo.taken_at)
  useEffect(() => setTakenAt(photo.taken_at), [photo.taken_at])

  // undefined while loading; null: none, or it couldn't be found
  const [dive, setDive] = useState<Dive | null | undefined>(undefined)
  const [trip, setTrip] = useState<Trip | null | undefined>(undefined)

  useEffect(() => {
    let current = true
    setDive(undefined)
    setTrip(undefined)

    async function load(): Promise<void> {
      const onDive = place.dive_id ? await getDive(place.dive_id).catch(() => null) : null
      const tripId = onDive?.trip_id ?? place.trip_id
      const inTrip = tripId ? await getTrip(tripId).catch(() => null) : null
      if (!current) return
      setDive(onDive)
      setTrip(inTrip)
    }

    load()
    return () => { current = false }
  }, [place.dive_id, place.trip_id])

  // Saves when it was taken ("" clears it), shows it, and has the photos read again (their order may change)
  async function saveTakenAt(time: string): Promise<void> {
    await updatePhoto(photo.id, { taken_at: time })
    setTakenAt(time || null)
    onChanged()
  }

  const taken = (
    <TakenAt
      takenAt={takenAt}
      diveStart={dive?.dive_time ? `${dive.dive_date}T${dive.dive_time}` : null}
      readOnly={readOnly}
      onSave={saveTakenAt}
    />
  )

  if (dive === undefined || trip === undefined) return taken

  // Saves a move, shows it, and has the photos read again
  async function move(changes: { dive_id?: string, trip_id?: string }, to: Place): Promise<void> {
    await updatePhoto(photo.id, changes)
    setPlace(to)
    onChanged()
  }

  // A trip, or "" for none (off its dive too). Already in it (through its dive): nothing changes
  async function pickTrip(tripId: string): Promise<void> {
    if (tripId === '') return move({ dive_id: '', trip_id: '' }, { dive_id: null, trip_id: null })
    if (tripId === trip?.id) return
    return move({ trip_id: tripId }, { dive_id: null, trip_id: tripId })
  }

  // A dive, or "" for none: the trip's own photo if it's in one, otherwise on nothing
  async function pickDive(diveId: string): Promise<void> {
    if (diveId !== '') return move({ dive_id: diveId }, { dive_id: diveId, trip_id: null })
    if (trip) return move({ trip_id: trip.id }, { dive_id: null, trip_id: trip.id })
    return move({ dive_id: '' }, { dive_id: null, trip_id: null })
  }

  const diveLink = dive && <Link to={`/dives/${dive.id}`} onClick={onLeave}>{dive.site_name || dive.location || 'Untitled dive'}</Link>
  const diveWhen = dive && <p className="muted">{formatDiveWhen(dive)}</p>

  if (!readOnly) {
    return (
      <>
        {taken}
        <section>
          <h2>Trip</h2>
          <TripPicker value={trip?.id ?? null} onPick={pickTrip} />
        </section>
        <section>
          <h2>Dive</h2>
          <DivePicker tripId={trip?.id ?? null} diveId={dive?.id ?? null} onPick={pickDive}>
            {diveLink ?? <span className="unnamed">Add to a dive</span>}
          </DivePicker>
          {diveWhen}
        </section>
      </>
    )
  }

  if (!dive && !trip) {
    return (
      <>
        {taken}
        <section>
          <h2>Dive and trip</h2>
          <p className="muted">None</p>
        </section>
      </>
    )
  }

  return (
    <>
      {taken}
      {trip && (
        <section>
          <h2>Trip</h2>
          <p><Link to={`/trips/${trip.id}`} onClick={onLeave}>{trip.name}</Link></p>
        </section>
      )}
      {dive && (
        <section>
          <h2>Dive</h2>
          <p>{diveLink}</p>
          {diveWhen}
        </section>
      )}
    </>
  )
}

// When the photo was taken, with a pencil (unless readOnly) that opens a date and time picker: Save, Cancel, or Clear.
// diveStart: its dive's local start, if it has one, for "Use the dive's time" (also right away when it has no time,
// ex. a photo saved from Facebook, which strips it). onSave gets a time like "2026-12-16T19:01:00", or "" to clear it
function TakenAt({ takenAt, diveStart, readOnly, onSave }: {
  takenAt: string | null
  diveStart: string | null
  readOnly: boolean
  onSave: (takenAt: string) => Promise<void>
}): ReactElement {

  const [editing, setEditing] = useState(false)

  // The picker's value: minutes, like "2026-12-16T19:01" (<input type="datetime-local">)
  const [value, setValue] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const pencil = useRef<HTMLButtonElement>(null)

  function open(): void {
    setValue(takenAt?.slice(0, 16) ?? diveStart?.slice(0, 16) ?? '')
    setError('')
    setEditing(true)
  }

  function close(): void {
    setEditing(false)
    setError('')
  }

  // The picker gives minutes; the API wants seconds too
  async function save(time: string): Promise<void> {
    setBusy(true)
    setError('')
    try {
      await onSave(time.length === 16 ? `${time}:00` : time)
      setEditing(false)
    } catch (err) {
      setError(`Couldn't save: ${err instanceof Error ? err.message : String(err)}`)
    } finally {
      setBusy(false)
    }
  }

  const useDiveTime = diveStart && (
    <button type="button" className="link-button" onClick={() => save(diveStart)} disabled={busy}>Use the dive's time</button>
  )

  return (
    <section>
      <h2>Taken</h2>
      <p className="inline-edit">
        <span className={takenAt ? undefined : 'muted'}>{takenAt ? formatTakenAt(takenAt) : 'Not available'}</span>
        {!readOnly && (
          <button
            ref={pencil}
            type="button"
            className="inline-edit-button"
            title="Change when it was taken"
            aria-label="Change when it was taken"
            aria-expanded={editing}
            onClick={() => (editing ? close() : open())}
          >
            <PencilIcon />
          </button>
        )}
      </p>

      {/* No time, but on a dive that has one: one click */}
      {!readOnly && !editing && !takenAt && useDiveTime}

      {editing && (
        <form className="photo-viewer-taken" onSubmit={(e) => { e.preventDefault(); save(value) }}>
          <input
            type="datetime-local"
            aria-label="Date and time taken"
            value={value}
            required
            autoFocus
            onChange={(e) => setValue(e.target.value)}
            onKeyDown={(e) => {
              // Escape closes the picker, not the whole viewer
              if (e.key !== 'Escape') return
              e.preventDefault()
              e.stopPropagation()
              close()
              pencil.current?.focus()
            }}
          />
          <div className="photo-viewer-taken-actions">
            <button type="submit" className="button button-small" disabled={busy || !value}>{busy ? 'Saving...' : 'Save'}</button>
            <button type="button" className="button button-secondary button-small" onClick={close} disabled={busy}>Cancel</button>
            {useDiveTime}
            {takenAt && <button type="button" className="link-button" onClick={() => save('')} disabled={busy}>Clear</button>}
          </div>
        </form>
      )}
      {error && <p className="error">{error}</p>}
    </section>
  )
}

// The photo's dive (children: its link, or a prompt), with a pencil like TripPicker's that opens a list to pick another
// from: the trip's dives, or every dive when it's in no trip ("" is no dive). Picking saves it (onPick) and closes the
// list; a failure shows under it. Escape or the pencil again closes it without a change
function DivePicker({ tripId, diveId, onPick, children }: {
  tripId: string | null
  diveId: string | null
  onPick: (diveId: string) => Promise<void>
  children: ReactNode
}): ReactElement {

  const [editing, setEditing] = useState(false)

  // null while loading
  const [dives, setDives] = useState<Dive[] | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  // The pencil, for focus to go back to after Escape, and the list
  const pencil = useRef<HTMLButtonElement>(null)
  const list = useRef<HTMLSelectElement>(null)

  // Focus on the list once it has the dives (it can't take focus before, while disabled)
  useEffect(() => {
    if (dives) list.current?.focus()
  }, [dives])

  // The dives to pick from, read when the list opens (and again for another trip)
  useEffect(() => {
    if (!editing) return
    let current = true
    setDives(null)
    listDives(tripId ?? '')
      .then((list) => { if (current) setDives(list) })
      .catch((err) => { if (current) setError(err.message) })
    return () => { current = false }
  }, [editing, tripId])

  function close(): void {
    setEditing(false)
    setError('')
  }

  async function pick(id: string): Promise<void> {
    setBusy(true)
    setError('')
    try {
      await onPick(id)
      setEditing(false)
    } catch (err) {
      setError(`Couldn't save: ${err instanceof Error ? err.message : String(err)}`)
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <p className="inline-edit">
        {children}
        <button
          ref={pencil}
          type="button"
          className="inline-edit-button"
          title="Change dive"
          aria-label="Change dive"
          aria-expanded={editing}
          onClick={() => (editing ? close() : setEditing(true))}
        >
          <PencilIcon />
        </button>
      </p>

      {editing && (
        <select
          ref={list}
          className="photo-viewer-dives"
          aria-label="Dive"
          value={diveId ?? ''}
          disabled={dives === null || busy}
          onChange={(e) => pick(e.target.value)}
          onKeyDown={(e) => {
            // Escape closes the list, not the whole viewer
            if (e.key !== 'Escape') return
            e.preventDefault()
            e.stopPropagation()
            close()
            pencil.current?.focus()
          }}
        >
          <option value="">{dives === null ? 'Loading dives...' : 'No dive'}</option>
          {dives?.map((d) => (
            <option key={d.id} value={d.id}>{formatDate(d.dive_date)} · {d.site_name || d.location || 'Untitled dive'}</option>
          ))}
        </select>
      )}
      {error && <p className="error">{error}</p>}
    </>
  )
}

// Deleting the photo, at the bottom of the details. Asks first, there in the popup: a second popup over this one would
// be one too many. Once it's deleted, onDeleted takes it out of the list, and the viewer moves on to the next one
function PhotoDelete({ photo, onDeleted }: { photo: Photo, onDeleted: (id: string) => void }): ReactElement {

  const [asking, setAsking] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function remove(): Promise<void> {
    setBusy(true)
    setError('')
    try {
      await deletePhoto(photo.id)
      onDeleted(photo.id)
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err))
      setBusy(false)
    }
  }

  if (!asking) {
    return <button type="button" className="link-button photo-viewer-delete" onClick={() => setAsking(true)}>Delete photo</button>
  }

  return (
    <div className="photo-viewer-delete" role="group" aria-label="Delete this photo">
      <p>Delete this photo? It can't be undone.</p>
      <div className="photo-viewer-delete-actions">
        <button type="button" className="button button-small button-danger" onClick={remove} disabled={busy}>
          {busy ? 'Deleting...' : 'Delete'}
        </button>
        <button type="button" className="button button-small button-secondary" onClick={() => setAsking(false)} disabled={busy}>
          Cancel
        </button>
      </div>
      {error && <p className="error">Couldn't delete it: {error}</p>}
    </div>
  )
}
