// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { MemoryRouter } from 'react-router'
import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest'
import { deletePhoto, getDive, getPhotoFile, getTrip, getTrips, listDives, updatePhoto, type Photo } from '../api'
import { makeDive, makeTrip } from '../test/fixtures'
import PhotosPanel from './PhotosPanel'
import PhotoViewer, { photoFileName, photoTakenAt } from './PhotoViewer'

vi.mock('../api', async (importOriginal) => ({
  ...await importOriginal<typeof import('../api')>(),
  getDive: vi.fn(), getTrip: vi.fn(), getTrips: vi.fn(), listDives: vi.fn(), updatePhoto: vi.fn(), deletePhoto: vi.fn(), getPhotoFile: vi.fn(),
}))

const photo = (id: string, fields: Partial<Photo> = {}): Photo =>
  ({ id, dive_id: 'd1', trip_id: null, taken_at: '2026-12-16T19:01:12', width: 2048, height: 1365, ...fields })

const PHOTOS = [photo('p1'), photo('p2', { taken_at: '2026-12-17T08:30:00' }), photo('p3', { taken_at: null })]

beforeEach(() => {
  vi.mocked(getDive).mockResolvedValue(makeDive({ id: 'd1', site_name: 'Cape Kri', dive_date: '2026-12-16', dive_time: '10:28:00', trip_id: 't1' }))
  vi.mocked(getTrip).mockImplementation(async (id) => TRIPS.find((trip) => trip.id === id) ?? null)
  vi.mocked(getTrips).mockResolvedValue(TRIPS)
  vi.mocked(listDives).mockImplementation(async (tripId = '') => DIVES.filter((dive) => !tripId || dive.trip_id === tripId))
  vi.mocked(updatePhoto).mockResolvedValue()
  vi.mocked(deletePhoto).mockReset().mockResolvedValue()
})

const TRIPS = [makeTrip({ id: 't1', name: 'Raja Ampat' }), makeTrip({ id: 't2', name: 'Bonaire' })]
const DIVES = [
  makeDive({ id: 'd1', site_name: 'Cape Kri', dive_date: '2026-12-16', trip_id: 't1' }),
  makeDive({ id: 'd2', site_name: 'Blue Magic', dive_date: '2026-12-17', trip_id: 't1' }),
  makeDive({ id: 'd3', site_name: 'Salt Pier', dive_date: '2026-09-03', trip_id: 't2' }),
  makeDive({ id: 'd4', site_name: 'Breakwater', dive_date: '2026-06-13' }),
]

afterEach(() => {
  vi.restoreAllMocks()
})

// The viewer as a grid uses it: which photo is open, kept by the parent
function Viewer({ photos = PHOTOS, start = 'p1', readOnly = false, onChanged, onDeleted, onClose = () => {} }: {
  photos?: Photo[]
  start?: string
  readOnly?: boolean
  onChanged?: () => void
  onDeleted?: (id: string) => void
  onClose?: () => void
}) {
  const [id, setId] = useState(start)
  return <PhotoViewer photos={photos} id={id} readOnly={readOnly} onShow={setId} onChanged={onChanged} onDeleted={onDeleted} onClose={onClose} />
}

function renderViewer(props: Parameters<typeof Viewer>[0] = {}) {
  render(<MemoryRouter><Viewer {...props} /></MemoryRouter>)
  return userEvent.setup()
}

const viewer = () => screen.getByRole('dialog')
const shown = () => within(viewer()).getByRole('img').getAttribute('src')

describe('PhotoViewer', () => {

  test("the photo big, when it was taken, and its dive and the dive's trip", async () => {
    renderViewer({ readOnly: true })
    expect(viewer()).toHaveAttribute('open')
    expect(shown()).toBe('/dive/pictures/p1/full')
    expect(within(viewer()).getByText(photoTakenAt(PHOTOS[0])!)).toBeInTheDocument()
    expect(within(viewer()).getByText('1 of 3')).toBeInTheDocument()
    expect(await within(viewer()).findByRole('link', { name: 'Cape Kri' })).toHaveAttribute('href', '/dives/d1')
    expect(within(viewer()).getByText('Dec 16, 2026 · 10:28 AM')).toBeInTheDocument()
    expect(within(viewer()).getByRole('link', { name: 'Raja Ampat' })).toHaveAttribute('href', '/trips/t1')
  })

  test('a dive in no trip: just the dive', async () => {
    vi.mocked(getDive).mockResolvedValueOnce(makeDive({ id: 'd1', site_name: 'Cape Kri' }))
    renderViewer({ readOnly: true })
    expect(await within(viewer()).findByRole('link', { name: 'Cape Kri' })).toBeInTheDocument()
    expect(within(viewer()).queryByRole('heading', { name: 'Trip' })).toBeNull()
    expect(getTrip).not.toHaveBeenCalled()
  })

  test('back and forward, with the buttons and the arrow keys, and none past either end', async () => {
    const user = renderViewer()
    expect(within(viewer()).queryByRole('button', { name: 'Previous photo' })).toBeNull()

    await user.click(within(viewer()).getByRole('button', { name: 'Next photo' }))
    expect(shown()).toBe('/dive/pictures/p2/full')
    expect(within(viewer()).getByText('2 of 3')).toBeInTheDocument()

    await user.keyboard('{ArrowRight}')
    expect(shown()).toBe('/dive/pictures/p3/full')
    expect(within(viewer()).queryByRole('button', { name: 'Next photo' })).toBeNull()
    expect(within(viewer()).getByText("Not available")).toBeInTheDocument()

    await user.keyboard('{ArrowRight}') // already the last
    expect(shown()).toBe('/dive/pictures/p3/full')

    await user.keyboard('{ArrowLeft}')
    await user.click(within(viewer()).getByRole('button', { name: 'Previous photo' }))
    expect(shown()).toBe('/dive/pictures/p1/full')
  })

  // ← and → move the cursor there
  test('arrow keys while typing (the trip search, the date picker) stay put', async () => {
    const user = renderViewer({ start: 'p2' })
    await within(viewer()).findByRole('link', { name: 'Raja Ampat' })

    await user.click(within(viewer()).getByRole('button', { name: 'Change trip' }))
    await user.type(within(viewer()).getByRole('combobox', { name: 'Find or create a trip' }), 'Bon{ArrowLeft}')
    expect(shown()).toBe('/dive/pictures/p2/full')

    await user.click(within(viewer()).getByRole('button', { name: 'Change when it was taken' }))
    await user.keyboard('{ArrowRight}')
    expect(shown()).toBe('/dive/pictures/p2/full')
  })

  // The browser puts the focus back where it was (the photo that opened it) when a dialog is closed, not just removed
  test('closes its dialog when it goes', () => {
    const close = vi.spyOn(HTMLDialogElement.prototype, 'close')
    const { unmount } = render(<MemoryRouter><Viewer /></MemoryRouter>)
    unmount()
    expect(close).toHaveBeenCalled()
  })

  test('one photo: no back, forward or count', () => {
    renderViewer({ photos: [PHOTOS[0]] })
    expect(within(viewer()).queryByRole('button', { name: /^(Previous|Next) photo$/ })).toBeNull()
    expect(within(viewer()).queryByText('1 of 1')).toBeNull()
  })

  test('closes with the X, Escape, or a click outside it', async () => {
    const onClose = vi.fn()
    const user = renderViewer({ onClose })

    await user.click(within(viewer()).getByRole('button', { name: 'Close' }))
    fireEvent(viewer(), new Event('cancel', { cancelable: true })) // what the browser fires for Escape
    expect(onClose).toHaveBeenCalledTimes(2)

    // Outside: on the dialog itself (its backdrop), away from its box. jsdom's boxes are all 0 by 0 at 0, 0
    fireEvent.mouseDown(viewer(), { clientX: 500, clientY: 500 })
    fireEvent.click(viewer(), { clientX: 500, clientY: 500 })
    expect(onClose).toHaveBeenCalledTimes(3)
  })

  test("a click inside, or a drag that ends outside, doesn't close it", () => {
    const onClose = vi.fn()
    renderViewer({ onClose })

    fireEvent.mouseDown(within(viewer()).getByRole('img'))
    fireEvent.click(within(viewer()).getByRole('img'))

    fireEvent.mouseDown(within(viewer()).getByRole('img'), { clientX: 0, clientY: 0 })
    fireEvent.click(viewer(), { clientX: 500, clientY: 500 })
    expect(onClose).not.toHaveBeenCalled()
  })

  test('when its photo goes (moved or deleted), shows the one that took its place, or closes with none left', () => {
    const onClose = vi.fn()
    const { rerender } = render(<MemoryRouter><Viewer start="p2" onClose={onClose} /></MemoryRouter>)
    rerender(<MemoryRouter><Viewer photos={[PHOTOS[0], PHOTOS[2]]} start="p2" onClose={onClose} /></MemoryRouter>)
    expect(shown()).toBe('/dive/pictures/p3/full')

    rerender(<MemoryRouter><Viewer photos={[]} start="p2" onClose={onClose} /></MemoryRouter>)
    expect(onClose).toHaveBeenCalled()
  })

  test("a trip's own photo: just the trip. One on neither says so", async () => {
    renderViewer({ photos: [photo('p1', { dive_id: null, trip_id: 't1' }), photo('p2', { dive_id: null })], readOnly: true })
    expect(await within(viewer()).findByRole('link', { name: 'Raja Ampat' })).toHaveAttribute('href', '/trips/t1')
    expect(within(viewer()).queryByRole('heading', { name: 'Dive' })).toBeNull()
    expect(getDive).not.toHaveBeenCalled()

    fireEvent.keyDown(document, { key: 'ArrowRight' })
    expect(await within(viewer()).findByRole('heading', { name: 'Dive and trip' })).toBeInTheDocument()
    expect(within(viewer()).getByText('None')).toBeInTheDocument()
  })

  test('a dive with no site name is named by its location', async () => {
    vi.mocked(getDive).mockResolvedValueOnce(makeDive({ id: 'd1', location: 'Raja Ampat, Indonesia' }))
    renderViewer()
    expect(await within(viewer()).findByRole('link', { name: 'Raja Ampat, Indonesia' })).toBeInTheDocument()
  })

  test('photoTakenAt: the day and time in full', () => {
    expect(photoTakenAt(PHOTOS[0])).toMatch(/2026 at 7:01 PM$/)
    expect(photoTakenAt(PHOTOS[2])).toBeNull()
  })
})

describe('moving a photo to another dive or trip', () => {

  const diveSelect = () => within(viewer()).getByRole('combobox', { name: 'Dive' })
  const options = () => within(diveSelect()).getAllByRole('option').map((option) => option.textContent)

  // The dive's pencil opens the list of dives
  async function openDives(user: ReturnType<typeof userEvent.setup>): Promise<void> {
    await user.click(await within(viewer()).findByRole('button', { name: 'Change dive' }))
    await waitFor(() => expect(diveSelect()).toBeEnabled())
  }

  test("its trip and dive, each with a pencil; the dive's opens a list of the trip's dives", async () => {
    const user = renderViewer()
    expect(await within(viewer()).findByRole('link', { name: 'Raja Ampat' })).toHaveAttribute('href', '/trips/t1')
    expect(within(viewer()).getByRole('link', { name: 'Cape Kri' })).toBeInTheDocument()
    expect(within(viewer()).queryByRole('combobox', { name: 'Dive' })).toBeNull()
    expect(listDives).not.toHaveBeenCalled()

    await openDives(user)
    expect(options()).toEqual(['No dive', 'Dec 16, 2026 · Cape Kri', 'Dec 17, 2026 · Blue Magic'])
    expect(diveSelect()).toHaveValue('d1')
    expect(listDives).toHaveBeenCalledWith('t1')
  })

  test('Escape closes the list of dives, not the viewer; so does the pencil', async () => {
    const onClose = vi.fn()
    const user = renderViewer({ onClose })
    await openDives(user)
    await user.keyboard('{Escape}')
    expect(within(viewer()).queryByRole('combobox', { name: 'Dive' })).toBeNull()
    expect(onClose).not.toHaveBeenCalled()

    await openDives(user)
    await user.click(within(viewer()).getByRole('button', { name: 'Change dive' }))
    expect(within(viewer()).queryByRole('combobox', { name: 'Dive' })).toBeNull()
  })

  test('another dive: saved, and the photos are read again', async () => {
    const onChanged = vi.fn()
    const user = renderViewer({ onChanged })
    await openDives(user)

    vi.mocked(getDive).mockResolvedValue(DIVES[1])
    await user.selectOptions(diveSelect(), 'd2')
    expect(updatePhoto).toHaveBeenCalledWith('p1', { dive_id: 'd2' })
    expect(onChanged).toHaveBeenCalled()
    expect(await within(viewer()).findByRole('link', { name: 'Blue Magic' })).toBeInTheDocument()
    expect(within(viewer()).queryByRole('combobox', { name: 'Dive' })).toBeNull() // closed once saved
  })

  test("no dive, in a trip: it's the trip's own photo", async () => {
    const user = renderViewer()
    await openDives(user)
    await user.selectOptions(diveSelect(), '')
    expect(updatePhoto).toHaveBeenCalledWith('p1', { trip_id: 't1' })
    expect(await within(viewer()).findByRole('link', { name: 'Raja Ampat' })).toBeInTheDocument()
    expect(within(viewer()).queryByRole('link', { name: 'Cape Kri' })).toBeNull()
    expect(within(viewer()).getByText('Add to a dive')).toBeInTheDocument()
  })

  test("another trip: off its dive, and the dives to pick from are the new trip's", async () => {
    const user = renderViewer()
    await within(viewer()).findByRole('link', { name: 'Raja Ampat' })

    await user.click(within(viewer()).getByRole('button', { name: 'Change trip' }))
    await user.click(within(viewer()).getByText('Bonaire'))
    expect(updatePhoto).toHaveBeenCalledWith('p1', { trip_id: 't2' })

    expect(await within(viewer()).findByRole('link', { name: 'Bonaire' })).toBeInTheDocument()
    await openDives(user)
    expect(options()).toEqual(['No dive', 'Sep 3, 2026 · Salt Pier'])
    expect(diveSelect()).toHaveValue('')
  })

  test('the same trip it is already in (through its dive): nothing changes', async () => {
    const user = renderViewer()
    await within(viewer()).findByRole('link', { name: 'Raja Ampat' })
    await user.click(within(viewer()).getByRole('button', { name: 'Change trip' }))
    await user.click(within(viewer()).getByRole('option', { name: /Raja Ampat/ }))
    expect(updatePhoto).not.toHaveBeenCalled()
  })

  test('remove from trip: off its dive too', async () => {
    const user = renderViewer()
    await within(viewer()).findByRole('link', { name: 'Raja Ampat' })
    await user.click(within(viewer()).getByRole('button', { name: 'Change trip' }))
    await user.click(within(viewer()).getByText('Remove from trip'))
    expect(updatePhoto).toHaveBeenCalledWith('p1', { dive_id: '', trip_id: '' })
  })

  test('in no trip: every dive to pick from, and a dive brings its trip', async () => {
    const user = renderViewer({ photos: [photo('p1', { dive_id: null })] })
    await openDives(user)
    expect(options()).toHaveLength(5)
    expect(listDives).toHaveBeenCalledWith('')

    vi.mocked(getDive).mockResolvedValue(DIVES[2])
    await user.selectOptions(diveSelect(), 'd3')
    expect(updatePhoto).toHaveBeenCalledWith('p1', { dive_id: 'd3' })
    expect(await within(viewer()).findByRole('link', { name: 'Bonaire' })).toBeInTheDocument()
  })

  test("a save that fails says why, and doesn't change it", async () => {
    vi.mocked(updatePhoto).mockRejectedValue(new Error('dive not found'))
    const onChanged = vi.fn()
    const user = renderViewer({ onChanged })
    await openDives(user)

    await user.selectOptions(diveSelect(), 'd2')
    expect(await within(viewer()).findByText("Couldn't save: dive not found")).toBeInTheDocument()
    expect(diveSelect()).toBeInTheDocument() // still open, to try again
    expect(within(viewer()).getByRole('link', { name: 'Cape Kri' })).toBeInTheDocument()
    expect(onChanged).not.toHaveBeenCalled()
  })

  test('read-only: no changing them', async () => {
    renderViewer({ readOnly: true })
    await within(viewer()).findByRole('link', { name: 'Raja Ampat' })
    expect(within(viewer()).queryByRole('combobox')).toBeNull()
    expect(within(viewer()).queryByRole('button', { name: 'Change trip' })).toBeNull()
    expect(within(viewer()).queryByRole('button', { name: 'Change dive' })).toBeNull()
  })
})

describe('downloading a photo', () => {

  test('saves the full-size copy, named for when it was taken', async () => {
    const blob = new Blob(['jpeg'], { type: 'image/jpeg' })
    vi.mocked(getPhotoFile).mockResolvedValue(blob)
    URL.createObjectURL = vi.fn(() => 'blob:photo')
    URL.revokeObjectURL = vi.fn()
    let saved: { href: string, download: string } | null = null
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) {
      saved = { href: this.href, download: this.download }
    })
    const user = renderViewer()

    await user.click(screen.getByRole('button', { name: 'Download photo' }))

    expect(getPhotoFile).toHaveBeenCalledWith('p1')
    await waitFor(() => expect(saved).toEqual({ href: 'blob:photo', download: 'photo-2026-12-16-19-01-12.jpg' }))
  })

  test("a download that fails says why", async () => {
    vi.mocked(getPhotoFile).mockRejectedValue(new Error('Server error'))
    const user = renderViewer({ readOnly: true }) // the demo can download too
    await user.click(screen.getByRole('button', { name: 'Download photo' }))
    expect(await screen.findByText("Couldn't download it: Server error")).toBeInTheDocument()
  })

  test("a download that fails after moving to another photo isn't shown with that one", async () => {
    let fail: (reason: Error) => void = () => {}
    vi.mocked(getPhotoFile).mockReturnValue(new Promise((_, reject) => { fail = reject }))
    const user = renderViewer()

    await user.click(screen.getByRole('button', { name: 'Download photo' }))
    await user.click(screen.getByRole('button', { name: 'Next photo' }))
    fail(new Error('Server error'))

    await waitFor(() => expect(shown()).toBe('/dive/pictures/p2/full'))
    await new Promise((resolve) => setTimeout(resolve, 0))
    expect(screen.queryByText(/Couldn't download it/)).toBeNull()
  })

  test('photoFileName: when it was taken, or its ID', () => {
    expect(photoFileName(photo('p1'))).toBe('photo-2026-12-16-19-01-12.jpg')
    expect(photoFileName(photo('p9', { taken_at: null }))).toBe('photo-p9.jpg')
  })
})

describe('deleting a photo', () => {

  test('asks first, then deletes it and says so', async () => {
    const onDeleted = vi.fn()
    const user = renderViewer({ onDeleted })

    await user.click(screen.getByRole('button', { name: 'Delete photo' }))
    expect(deletePhoto).not.toHaveBeenCalled()
    expect(screen.getByText("Delete this photo? It can't be undone.")).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Delete' }))
    expect(deletePhoto).toHaveBeenCalledWith('p1')
    expect(onDeleted).toHaveBeenCalledWith('p1')
  })

  test('Cancel keeps it', async () => {
    const user = renderViewer({ onDeleted: vi.fn() })
    await user.click(screen.getByRole('button', { name: 'Delete photo' }))
    await user.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(deletePhoto).not.toHaveBeenCalled()
    expect(screen.getByRole('button', { name: 'Delete photo' })).toBeInTheDocument()
  })

  test('a delete that fails says why, and the photo stays', async () => {
    vi.mocked(deletePhoto).mockRejectedValue(new Error('Server error'))
    const onDeleted = vi.fn()
    const user = renderViewer({ onDeleted })
    await user.click(screen.getByRole('button', { name: 'Delete photo' }))
    await user.click(screen.getByRole('button', { name: 'Delete' }))
    expect(await screen.findByText("Couldn't delete it: Server error")).toBeInTheDocument()
    expect(onDeleted).not.toHaveBeenCalled()
  })

  test('moving to another photo stops asking', async () => {
    const user = renderViewer({ onDeleted: vi.fn() })
    await user.click(screen.getByRole('button', { name: 'Delete photo' }))
    await user.click(screen.getByRole('button', { name: 'Next photo' }))
    expect(screen.getByRole('button', { name: 'Delete photo' })).toBeInTheDocument()
  })

  // An Overview reads its photos again after a delete. The photo goes straight away, even if that never comes back
  test("on an Overview, the deleted photo goes without waiting for the photos to be read again", async () => {
    const user = userEvent.setup()
    render(<MemoryRouter><PhotosPanel photos={[PHOTOS[0], PHOTOS[1]]} readOnly={false} addLabel="Add photos" onShowAll={() => {}} onChanged={() => {}} /></MemoryRouter>)

    await user.click(screen.getAllByRole('img')[0])
    await user.click(screen.getByRole('button', { name: 'Delete photo' }))
    await user.click(screen.getByRole('button', { name: 'Delete' }))

    expect(deletePhoto).toHaveBeenCalledWith('p1')
    await waitFor(() => expect(shown()).toBe('/dive/pictures/p2/full')) // the viewer moved on
    expect(document.querySelectorAll('.photo-grid img')).toHaveLength(1)
  })

  test('read-only, or nowhere to delete it from: no delete', () => {
    renderViewer({ readOnly: true, onDeleted: vi.fn() })
    expect(screen.queryByRole('button', { name: 'Delete photo' })).toBeNull()
  })
})

describe('changing when it was taken', () => {

  const picker = () => within(viewer()).getByLabelText('Date and time taken')

  test('the pencil opens a date and time picker, starting at its time; Save saves it', async () => {
    const onChanged = vi.fn()
    const user = renderViewer({ onChanged })
    await user.click(within(viewer()).getByRole('button', { name: 'Change when it was taken' }))
    expect(picker()).toHaveValue('2026-12-16T19:01')

    fireEvent.change(picker(), { target: { value: '2026-12-20T08:15' } })
    await user.click(within(viewer()).getByRole('button', { name: 'Save' }))
    expect(updatePhoto).toHaveBeenCalledWith('p1', { taken_at: '2026-12-20T08:15:00' })
    expect(onChanged).toHaveBeenCalled()
    expect(within(viewer()).queryByLabelText('Date and time taken')).toBeNull()
    expect(within(viewer()).getByText(/December 20, 2026 at 8:15 AM$/)).toBeInTheDocument()
  })

  // ex. a photo saved from Facebook, which strips the time
  test("no time, on a dive that has one: use the dive's time, in one click", async () => {
    const user = renderViewer({ photos: [photo('p1', { taken_at: null })] })
    expect(within(viewer()).getByText('Not available')).toBeInTheDocument()

    await user.click(await within(viewer()).findByRole('button', { name: "Use the dive's time" }))
    expect(updatePhoto).toHaveBeenCalledWith('p1', { taken_at: '2026-12-16T10:28:00' })
    expect(within(viewer()).getByText(/December 16, 2026 at 10:28 AM$/)).toBeInTheDocument()
    expect(within(viewer()).queryByRole('button', { name: "Use the dive's time" })).toBeNull()
  })

  test('no time and no dive: the picker starts empty, and Save waits for a time', async () => {
    const user = renderViewer({ photos: [photo('p1', { taken_at: null, dive_id: null })] })
    await user.click(within(viewer()).getByRole('button', { name: 'Change when it was taken' }))
    expect(picker()).toHaveValue('')
    expect(within(viewer()).getByRole('button', { name: 'Save' })).toBeDisabled()
    expect(within(viewer()).queryByRole('button', { name: "Use the dive's time" })).toBeNull()
  })

  test('Clear takes the time away', async () => {
    const user = renderViewer()
    await user.click(within(viewer()).getByRole('button', { name: 'Change when it was taken' }))
    await user.click(within(viewer()).getByRole('button', { name: 'Clear' }))
    expect(updatePhoto).toHaveBeenCalledWith('p1', { taken_at: '' })
    expect(within(viewer()).getByText('Not available')).toBeInTheDocument()
  })

  test('Escape or Cancel closes the picker, not the viewer, saving nothing', async () => {
    const onClose = vi.fn()
    const user = renderViewer({ onClose })
    await user.click(within(viewer()).getByRole('button', { name: 'Change when it was taken' }))
    await user.keyboard('{Escape}')
    expect(within(viewer()).queryByLabelText('Date and time taken')).toBeNull()

    await user.click(within(viewer()).getByRole('button', { name: 'Change when it was taken' }))
    await user.click(within(viewer()).getByRole('button', { name: 'Cancel' }))
    expect(within(viewer()).queryByLabelText('Date and time taken')).toBeNull()
    expect(onClose).not.toHaveBeenCalled()
    expect(updatePhoto).not.toHaveBeenCalled()
  })

  test("a save that fails says why, and the picker stays open", async () => {
    vi.mocked(updatePhoto).mockRejectedValue(new Error('taken_at must be a local time'))
    const user = renderViewer()
    await user.click(within(viewer()).getByRole('button', { name: 'Change when it was taken' }))
    await user.click(within(viewer()).getByRole('button', { name: 'Save' }))
    expect(await within(viewer()).findByText("Couldn't save: taken_at must be a local time")).toBeInTheDocument()
    expect(picker()).toBeInTheDocument()
  })

  test("read-only: no pencil, and no using the dive's time", async () => {
    renderViewer({ photos: [photo('p1', { taken_at: null })], readOnly: true })
    await within(viewer()).findByRole('link', { name: 'Cape Kri' })
    expect(within(viewer()).queryByRole('button', { name: 'Change when it was taken' })).toBeNull()
    expect(within(viewer()).queryByRole('button', { name: "Use the dive's time" })).toBeNull()
  })
})

describe('opening it from a grid', () => {

  test("a click on a photo opens it, going through all the dive's photos, not just the ones shown", async () => {
    const photos = [1, 2, 3, 4, 5, 6].map((n) => photo(`p${n}`))
    render(<MemoryRouter><PhotosPanel photos={photos} readOnly={false} addLabel="Add" onShowAll={() => {}} /></MemoryRouter>)
    const user = userEvent.setup()

    await user.click(screen.getAllByRole('img')[3])
    expect(within(viewer()).getByText('4 of 6')).toBeInTheDocument()
    await user.click(within(viewer()).getByRole('button', { name: 'Next photo' }))
    expect(within(viewer()).getByText('5 of 6')).toBeInTheDocument()
  })

  test('a click with Cmd held leaves it to the link (a new tab)', () => {
    render(<MemoryRouter><PhotosPanel photos={[photo('p1')]} readOnly={false} addLabel="Add" onShowAll={() => {}} /></MemoryRouter>)
    const link = screen.getByRole('img').closest('a')!
    expect(fireEvent.click(link, { metaKey: true })).toBe(true) // not prevented
    expect(screen.queryByRole('dialog')).toBeNull()
  })
})
