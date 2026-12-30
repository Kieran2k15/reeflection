// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { deletePhoto, getPhotos, getTrips, listDives, type Photo } from '../api'
import { makeDive, makeTrip } from '../test/fixtures'
import { uploadPhotos } from './photoUploads'
import PhotosPage from './PhotosPage'

vi.mock('../api', async (importOriginal) => ({
  ...await importOriginal<typeof import('../api')>(), getPhotos: vi.fn(), deletePhoto: vi.fn(), getTrips: vi.fn(), listDives: vi.fn(),
}))
vi.mock('./photoUploads', () => ({ uploadPhotos: vi.fn() }))

const photo = (id: string, dive_id: string | null = null): Photo => ({ id, dive_id, trip_id: null, taken_at: '2026-12-16T19:01:12', width: 2048, height: 1365 })
const file = (name: string) => new File(['jpeg'], name, { type: 'image/jpeg' })

beforeEach(() => {
  vi.mocked(getPhotos).mockReset()
  vi.mocked(deletePhoto).mockReset()
  vi.mocked(uploadPhotos).mockReset()
  vi.mocked(getTrips).mockReset().mockResolvedValue([]) // no trips: one grid, as before
  vi.mocked(listDives).mockReset().mockResolvedValue([])
})

function renderPage(readOnly = false) {
  render(<MemoryRouter><PhotosPage readOnly={readOnly} /></MemoryRouter>)
  return userEvent.setup()
}

describe('PhotosPage', () => {

  test('photos under their trips and dives, newest first', async () => {
    vi.mocked(getPhotos).mockResolvedValue([photo('p1', 'd2'), photo('p2', 'd1'), photo('p3', 'd3')])
    vi.mocked(getTrips).mockResolvedValue([makeTrip({ id: 't1', name: 'Raja Ampat', last_dive: '2026-11-20' }), makeTrip({ id: 't2', name: 'Bonaire', last_dive: '2026-09-09' })])
    vi.mocked(listDives).mockResolvedValue([
      makeDive({ id: 'd1', trip_id: 't1' }), makeDive({ id: 'd2', trip_id: null, site_name: 'Breakwater', dive_date: '2026-10-05' }), makeDive({ id: 'd3', trip_id: 't2' }),
    ])
    renderPage()

    const headings = await screen.findAllByRole('heading', { level: 2 })
    expect(headings.map((h) => h.textContent)).toEqual(['Raja Ampat', expect.stringMatching(/^Breakwater/), 'Bonaire'])
    expect(screen.getAllByRole('img')).toHaveLength(3)
    expect(screen.getByText('+ Add photos')).toBeInTheDocument()
  })

  test('photos added go on top, under Just added, though their dates are older', async () => {
    vi.mocked(getPhotos)
      .mockResolvedValueOnce([photo('p1', 'd1')])
      .mockResolvedValueOnce([photo('p1', 'd1'), { ...photo('p9'), taken_at: '2020-01-01T10:00:00' }])
    vi.mocked(getTrips).mockResolvedValue([makeTrip({ id: 't1', name: 'Raja Ampat' })])
    vi.mocked(listDives).mockResolvedValue([makeDive({ id: 'd1', trip_id: 't1' })])
    vi.mocked(uploadPhotos).mockResolvedValue([{ file: file('a.jpg'), uploaded: { id: 'p9', diveId: null, tripId: null, duplicate: false } }])
    const user = renderPage()
    await screen.findByRole('heading', { name: 'Raja Ampat' })

    await user.upload(document.querySelector<HTMLInputElement>('input[type=file]')!, [file('a.jpg')])

    await screen.findByRole('heading', { name: 'Just added' })
    expect(screen.getAllByRole('heading', { level: 2 }).map((h) => h.textContent)).toEqual(['Just added', 'Raja Ampat'])
  })

  test("a photo on nothing, from the day of a dive with photos, shows with them, marked as not on it", async () => {
    vi.mocked(getPhotos).mockResolvedValue([photo('p1', 'd1'), photo('p2')]) // both Dec 16
    vi.mocked(listDives).mockResolvedValue([makeDive({ id: 'd1', trip_id: null, site_name: 'Breakwater', dive_date: '2026-12-16' })])
    renderPage()

    expect(await screen.findByRole('heading', { name: /^Breakwater/ })).toBeInTheDocument()
    expect(screen.getAllByRole('img', { name: 'Not on this dive' })).toHaveLength(1)
  })

  test('a click on the not-on-this-dive mark opens the photo too', async () => {
    vi.mocked(getPhotos).mockResolvedValue([photo('p1', 'd1'), photo('p2')]) // both Dec 16
    vi.mocked(listDives).mockResolvedValue([makeDive({ id: 'd1', trip_id: null, site_name: 'Breakwater', dive_date: '2026-12-16' })])
    const user = renderPage()

    await user.click(await screen.findByRole('img', { name: 'Not on this dive' }))
    expect(screen.getByRole('dialog')).toBeInTheDocument()
  })

  test("the trips don't load: the photos in one grid", async () => {
    vi.mocked(getPhotos).mockResolvedValue([photo('p1', 'd1')])
    vi.mocked(getTrips).mockRejectedValue(new Error('Server error'))
    renderPage()
    expect(await screen.findByRole('img')).toBeInTheDocument()
    expect(screen.queryByRole('heading', { level: 2 })).toBeNull()
  })

  test('every photo, with the day on each, and a tile to add more', async () => {
    vi.mocked(getPhotos).mockResolvedValue([photo('p1', 'd1'), photo('p2')])
    renderPage()

    expect(await screen.findAllByRole('img')).toHaveLength(2)
    expect(getPhotos).toHaveBeenCalledWith(undefined)
    expect(screen.getAllByRole('img')[0]).toHaveAccessibleName(/^Photo taken at Dec 16, /)
    expect(screen.getByText('+ Add photos')).toBeInTheDocument()
  })

  test('none yet: the box to drop them in', async () => {
    vi.mocked(getPhotos).mockResolvedValue([])
    renderPage()
    expect(await screen.findByText('Drop photos here')).toBeInTheDocument()
  })

  test('photos added go on no dive or trip, then the photos are read again', async () => {
    vi.mocked(getPhotos).mockResolvedValueOnce([]).mockResolvedValueOnce([photo('p9')])
    vi.mocked(uploadPhotos).mockResolvedValue([{ file: file('a.jpg'), uploaded: { id: 'p9', diveId: null, tripId: null, duplicate: false } }])
    const user = renderPage()
    await screen.findByText('Drop photos here')

    await user.upload(document.querySelector<HTMLInputElement>('input[type=file]')!, [file('a.jpg')])

    expect(uploadPhotos).toHaveBeenCalledWith([expect.objectContaining({ name: 'a.jpg' })], undefined, expect.any(Function))
    expect(await screen.findByRole('img')).toBeInTheDocument()
    expect(getPhotos).toHaveBeenCalledTimes(2)
  })

  // Two uploads in a row: the first one's read comes back last, and doesn't replace the second's
  test('a slow older read does not replace a newer one', async () => {
    let finishFirst: (photos: Photo[]) => void = () => {}
    vi.mocked(getPhotos)
      .mockResolvedValueOnce([])
      .mockReturnValueOnce(new Promise((resolve) => { finishFirst = resolve }))
      .mockResolvedValueOnce([photo('p1'), photo('p2')])
    vi.mocked(uploadPhotos).mockResolvedValue([])
    const user = renderPage()
    await screen.findByText('Drop photos here')

    const input = () => document.querySelector<HTMLInputElement>('input[type=file]')!
    await user.upload(input(), [file('a.jpg')])
    await user.upload(input(), [file('b.jpg')])
    expect(await screen.findAllByRole('img')).toHaveLength(2)

    finishFirst([photo('p1')])
    await new Promise((resolve) => setTimeout(resolve, 0))
    expect(screen.getAllByRole('img')).toHaveLength(2)
  })

  test('a deleted photo goes from the page', async () => {
    vi.mocked(getPhotos).mockResolvedValue([photo('p1'), photo('p2')])
    vi.mocked(deletePhoto).mockResolvedValue()
    const user = renderPage()
    await screen.findAllByRole('img')

    await user.click(screen.getAllByRole('img')[0])
    await user.click(screen.getByRole('button', { name: 'Delete photo' }))
    await user.click(screen.getByRole('button', { name: 'Delete' }))

    expect(deletePhoto).toHaveBeenCalledWith('p1')
    await vi.waitFor(() => expect(document.querySelectorAll('.photo-grid img')).toHaveLength(1)) // the viewer moves on to p2
  })

  test("a failure to load says why", async () => {
    vi.mocked(getPhotos).mockRejectedValue(new Error('server down'))
    renderPage()
    expect(await screen.findByText("Couldn't load the photos: server down")).toBeInTheDocument()
  })

  // The demo account: just the photos
  test('read-only: no adding or deleting', async () => {
    vi.mocked(getPhotos).mockResolvedValue([photo('p1')])
    renderPage(true)

    expect(await screen.findByRole('img')).toBeInTheDocument()
    expect(screen.queryByText('+ Add photos')).toBeNull()
    expect(screen.queryByRole('button', { name: /^Delete/ })).toBeNull()
  })

  test('read-only: loading, like the Photos tab', () => {
    vi.mocked(getPhotos).mockReturnValue(new Promise(() => {}))
    renderPage(true)
    expect(screen.getByText('Loading photos...')).toBeInTheDocument()
  })

  test('read-only with none yet', async () => {
    vi.mocked(getPhotos).mockResolvedValue([])
    renderPage(true)
    expect(await screen.findByText('No photos yet.')).toBeInTheDocument()
    expect(screen.queryByText('Drop photos here')).toBeNull()
  })
})
