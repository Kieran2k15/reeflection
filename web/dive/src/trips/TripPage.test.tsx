// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { batchUpdateDives, deletePhoto, deleteTrip, getPhotos, getTrip, getTrips, listDives, renameTrip } from '../api'
import { makeDive, makeTrip } from '../test/fixtures'
import TripPage from './TripPage'

vi.mock('../api', () => ({
  batchUpdateDives: vi.fn().mockResolvedValue(1),
  deleteTrip: vi.fn().mockResolvedValue(undefined),
  deletePhoto: vi.fn(),
  getDive: vi.fn().mockResolvedValue(null), // the photo viewer looks up a photo's dive
  getPhotos: vi.fn().mockResolvedValue([]),
  photoURL: (id: string, size: string) => `/dive/pictures/${id}/${size}`,
  getTrip: vi.fn(),
  getTrips: vi.fn().mockResolvedValue([]),
  listDives: vi.fn(),
  renameTrip: vi.fn().mockResolvedValue(undefined),
}))

beforeEach(() => {
  vi.mocked(getPhotos).mockReset().mockResolvedValue([])
  vi.mocked(getTrip).mockReset()
  vi.mocked(listDives).mockReset().mockResolvedValue([])
})

// The trip page at /trips/<id> (with ?tab=… after it, if given), as the router shows it
function renderTripPage(id: string, { query = '', readOnly = false }: { query?: string, readOnly?: boolean } = {}): void {
  render(
    <MemoryRouter initialEntries={[`/trips/${id}${query}`]}>
      <Routes>
        <Route path="/trips/:id" element={<TripPage mapsKey="" readOnly={readOnly} />} />
      </Routes>
    </MemoryRouter>,
  )
}

describe('Trip page', () => {

  test("loads the trip's dives", async () => {
    vi.mocked(getTrip).mockResolvedValue(makeTrip({ id: 't-sipadan', name: 'Sipadan', dive_count: 1 }))
    vi.mocked(listDives).mockResolvedValue([makeDive({ id: 'd1', location: 'Barracuda Point', trip_id: 't-sipadan' })])
    renderTripPage('t-sipadan')
    expect(await screen.findByRole('heading', { name: 'Sipadan' })).toBeInTheDocument()
    expect(screen.getByText('Barracuda Point')).toBeInTheDocument()
    expect(listDives).toHaveBeenCalledWith('t-sipadan')
  })

  test('an empty trip explains how to add dives', async () => {
    vi.mocked(getTrip).mockResolvedValue(makeTrip({ id: 't-new', name: 'New trip' }))
    renderTripPage('t-new')
    expect(await screen.findByText('No dives in this trip yet.')).toBeInTheDocument()
  })

  // Not "no dives yet, add some": there's nothing to add them to
  test('a trip that does not exist just says so, with a way back', async () => {
    vi.mocked(getTrip).mockResolvedValue(null)
    renderTripPage('t-gone')
    expect(await screen.findByRole('heading', { name: 'Trip not found' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Go to your trips' })).toHaveAttribute('href', '/trips')
    expect(screen.queryByText('No dives in this trip yet.')).not.toBeInTheDocument()
  })

  test('a failed load is not called "not found"', async () => {
    vi.mocked(getTrip).mockRejectedValue(new Error('server down'))
    renderTripPage('t-sipadan')
    expect(await screen.findByText("Couldn't load this trip: server down")).toBeInTheDocument()
    expect(screen.queryByText('Trip not found')).not.toBeInTheDocument()
  })

  // Ticking a dive re-renders the page. The header shouldn't load the trip again for that.
  test('loads the trip once, not again on every render', async () => {
    vi.mocked(getTrip).mockResolvedValue(makeTrip({ id: 't-sipadan', name: 'Sipadan', dive_count: 1 }))
    vi.mocked(listDives).mockResolvedValue([makeDive({ id: 'd1', location: 'Barracuda Point', trip_id: 't-sipadan' })])
    renderTripPage('t-sipadan')
    await screen.findByRole('heading', { name: 'Sipadan' })

    await userEvent.setup().click(screen.getByRole('checkbox', { name: /Select dive on/ }))
    expect(screen.getByRole('button', { name: 'Move 1 to trip…' })).toBeInTheDocument()
    expect(getTrip).toHaveBeenCalledTimes(1)
  })

  // Remove from trip instead of Delete, so deleting isn't mistaken for taking the dive out of the trip
  test('checked dives can be removed from the trip, not deleted', async () => {
    const barracuda = makeDive({ id: 'd1', location: 'Barracuda Point', trip_id: 't-sipadan' })
    vi.mocked(getTrip).mockResolvedValue(makeTrip({ id: 't-sipadan', name: 'Sipadan', dive_count: 1 }))
    vi.mocked(listDives).mockResolvedValueOnce([barracuda]).mockResolvedValueOnce([])
    renderTripPage('t-sipadan')
    await screen.findByRole('heading', { name: 'Sipadan' })
    const user = userEvent.setup()

    await user.click(screen.getByRole('checkbox', { name: /Select dive on/ }))
    expect(screen.queryByText('Delete 1')).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Remove 1 from trip' }))
    expect(batchUpdateDives).toHaveBeenCalledWith(['d1'], { trip_id: '' })
    expect(await screen.findByText('No dives in this trip yet.')).toBeInTheDocument()
  })

  // Delete trip is in the gear's menu, and asks first
  test('the Settings tab deletes the trip, after confirming, then goes back to the trips', async () => {
    vi.mocked(getTrip).mockResolvedValue(makeTrip({ id: 't-sipadan', name: 'Sipadan', dive_count: 0 }))
    render(
      <MemoryRouter initialEntries={['/trips/t-sipadan']}>
        <Routes>
          <Route path="/trips/:id" element={<TripPage mapsKey="" readOnly={false} />} />
          <Route path="/trips" element={<p>All trips</p>} />
        </Routes>
      </MemoryRouter>,
    )
    await screen.findByRole('heading', { name: 'Sipadan' })
    const user = userEvent.setup()

    await user.click(screen.getByRole('button', { name: 'Settings' }))
    await user.click(screen.getByRole('button', { name: 'Delete trip' }))
    expect(screen.getByRole('heading', { name: 'Delete Sipadan?' })).toBeInTheDocument()
    expect(deleteTrip).not.toHaveBeenCalled()

    await user.click(screen.getByRole('button', { name: 'Delete' }))
    expect(deleteTrip).toHaveBeenCalledWith('t-sipadan')
    expect(await screen.findByText('All trips')).toBeInTheDocument()
  })

  // One change to the checked dives at a time: a slower Remove could undo a move of the same dives
  test('Remove from trip waits while the dives are being moved', async () => {
    vi.mocked(getTrip).mockResolvedValue(makeTrip({ id: 't-sipadan', name: 'Sipadan', dive_count: 1 }))
    vi.mocked(getTrips).mockResolvedValue([makeTrip({ id: 't-mabul', name: 'Mabul' })])
    vi.mocked(listDives).mockResolvedValue([makeDive({ id: 'd1', location: 'Barracuda Point', trip_id: 't-sipadan' })])
    vi.mocked(batchUpdateDives).mockReturnValueOnce(new Promise(() => {}))
    renderTripPage('t-sipadan')
    await screen.findByRole('heading', { name: 'Sipadan' })
    const user = userEvent.setup()

    await user.click(screen.getByRole('checkbox', { name: /Select dive on/ }))
    await user.click(screen.getByRole('button', { name: 'Move 1 to trip…' }))
    await user.click(await screen.findByText('Mabul'))
    expect(screen.getByRole('button', { name: 'Remove 1 from trip' })).toBeDisabled()
  })

  // The delete dialog names the trip, so it has to follow a rename
  test('after a rename, Delete asks about the new name', async () => {
    vi.mocked(getTrip).mockResolvedValue(makeTrip({ id: 't-sipadan', name: 'Sipadan', dive_count: 0 }))
    renderTripPage('t-sipadan')
    await screen.findByRole('heading', { name: 'Sipadan' })
    const user = userEvent.setup()

    await user.click(screen.getByRole('button', { name: 'Rename trip' }))
    await user.clear(screen.getByRole('textbox', { name: 'Rename trip' }))
    await user.type(screen.getByRole('textbox', { name: 'Rename trip' }), 'Mabul{Enter}')
    expect(renameTrip).toHaveBeenCalledWith('t-sipadan', 'Mabul')

    await user.click(await screen.findByRole('button', { name: 'Settings' }))
    await user.click(screen.getByRole('button', { name: 'Delete trip' }))
    expect(screen.getByRole('heading', { name: 'Delete Mabul?' })).toBeInTheDocument()
  })

  test('+ Add dives puts picked dives in the trip, then shows them', async () => {
    const barracuda = makeDive({ id: 'd1', location: 'Barracuda Point', trip_id: 't-sipadan' })
    const mabul = makeDive({ id: 'd2', location: 'Mabul' })
    vi.mocked(getTrip).mockResolvedValue(makeTrip({ id: 't-sipadan', name: 'Sipadan', dive_count: 1 }))

    // The trip's dives, then every dive for the dialog, then the trip's dives again after adding
    vi.mocked(listDives)
      .mockResolvedValueOnce([barracuda])
      .mockResolvedValueOnce([barracuda, mabul])
      .mockResolvedValueOnce([barracuda, { ...mabul, trip_id: 't-sipadan' }])

    renderTripPage('t-sipadan')
    await screen.findByText('Barracuda Point')
    const user = userEvent.setup()

    await user.click(await screen.findByRole('button', { name: '+ Add dives' }))
    await user.click(await screen.findByText('Mabul'))
    await user.click(screen.getByRole('button', { name: 'Add 1 dive' }))

    expect(batchUpdateDives).toHaveBeenCalledWith(['d2'], { trip_id: 't-sipadan' })
    expect(await screen.findByRole('link', { name: 'Mabul' })).toBeInTheDocument()

    // The trip's photos are read again too: the new dive's photos are the trip's now
    expect(getPhotos).toHaveBeenCalledTimes(2)
  })

  // Until the header has found the trip, there's nothing to add dives to
  test('no Add dives until the trip is found', async () => {
    vi.mocked(getTrip).mockReturnValue(new Promise(() => {}))
    renderTripPage('t-sipadan')
    await screen.findByRole('heading', { name: 'Trip' })
    expect(screen.queryByRole('button', { name: '+ Add dives' })).not.toBeInTheDocument()
    expect(screen.queryByText('No dives in this trip yet.')).not.toBeInTheDocument()
  })

  test('no Add dives for a trip that does not exist', async () => {
    vi.mocked(getTrip).mockResolvedValue(null)
    renderTripPage('t-gone')
    await screen.findByRole('heading', { name: 'Trip not found' })
    expect(screen.queryByRole('button', { name: '+ Add dives' })).not.toBeInTheDocument()
  })

  test('read-only: no Add dives or Settings tab', async () => {
    vi.mocked(getTrip).mockResolvedValue(makeTrip({ id: 't-sipadan', name: 'Sipadan' }))
    render(
      <MemoryRouter initialEntries={['/trips/t-sipadan']}>
        <Routes>
          <Route path="/trips/:id" element={<TripPage mapsKey="" readOnly />} />
        </Routes>
      </MemoryRouter>,
    )
    await screen.findByRole('heading', { name: 'Sipadan' })
    expect(screen.queryByRole('button', { name: '+ Add dives' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Settings' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Delete trip' })).not.toBeInTheDocument()
  })

  // Photos: a few on the Overview, all of them (the trip's own and its dives') on the Photos tab, where more can be added
  test("the trip's photos: a few on the Overview, all on the Photos tab", async () => {
    vi.mocked(getTrip).mockResolvedValue(makeTrip({ id: 't-raja', name: 'Raja Ampat', dive_count: 1 }))
    vi.mocked(listDives).mockResolvedValue([makeDive({ id: 'd1', location: 'Cape Kri', trip_id: 't-raja' })])
    const photos = Array.from({ length: 6 }, (_, i) => ({ id: `p${i}`, dive_id: i < 3 ? 'd1' : null, trip_id: i < 3 ? null : 't-raja', taken_at: null, width: null, height: null }))
    vi.mocked(getPhotos).mockResolvedValue(photos)
    renderTripPage('t-raja')

    expect(await screen.findByRole('button', { name: 'All 6 photos →' })).toBeInTheDocument()
    expect(screen.getAllByRole('img', { name: /^Photo/ })).toHaveLength(4)
    expect(getPhotos).toHaveBeenCalledWith({ tripId: 't-raja' })

    await userEvent.click(screen.getByRole('button', { name: 'All 6 photos →' }))
    expect(await screen.findByText('+ Add photos')).toBeInTheDocument()
    expect(screen.getAllByRole('img', { name: /^Photo/ })).toHaveLength(6)
    expect(screen.queryByText('Cape Kri')).toBeNull() // the dives are on the Overview
  })

  test('a trip with no photos: a slim prompt to add some', async () => {
    vi.mocked(getTrip).mockResolvedValue(makeTrip({ id: 't-new', name: 'New trip' }))
    renderTripPage('t-new')
    expect(await screen.findByRole('button', { name: 'Add photos from this trip' })).toBeInTheDocument()
  })

  test('read-only: no tabs, even asked for the Photos tab, and no prompt to add photos', async () => {
    vi.mocked(getTrip).mockResolvedValue(makeTrip({ id: 't-demo', name: 'Demo trip' }))
    renderTripPage('t-demo', { query: '?tab=photos', readOnly: true })
    expect(await screen.findByRole('heading', { name: 'Demo trip' })).toBeInTheDocument()
    expect(screen.queryByRole('group', { name: 'Trip page' })).toBeNull()
    expect(screen.queryByText('+ Add photos')).toBeNull()
    expect(screen.queryByRole('button', { name: 'Add photos from this trip' })).toBeNull()
  })

  // Deleting one of a dive's photos from the trip changes that dive's photo count in the table, so the dives are read again
  test("deleting a photo on the Photos tab reads the dives again, for their photo counts", async () => {
    vi.mocked(getTrip).mockResolvedValue(makeTrip({ id: 't-raja', name: 'Raja Ampat', dive_count: 1 }))
    vi.mocked(listDives).mockResolvedValue([makeDive({ id: 'd1', location: 'Cape Kri', trip_id: 't-raja' })])
    vi.mocked(getPhotos).mockResolvedValue([{ id: 'p1', dive_id: 'd1', trip_id: null, taken_at: null, width: null, height: null }])
    vi.mocked(deletePhoto).mockResolvedValue()
    renderTripPage('t-raja', { query: '?tab=photos' })
    const user = userEvent.setup()

    // From the viewer: the tiles have no delete button
    await user.click(await screen.findByRole('img', { name: 'Photo' }))
    await user.click(screen.getByRole('button', { name: 'Delete photo' }))
    await user.click(screen.getByRole('button', { name: 'Delete' }))

    expect(deletePhoto).toHaveBeenCalledWith('p1')
    await vi.waitFor(() => expect(listDives).toHaveBeenCalledTimes(2))
    await vi.waitFor(() => expect(screen.queryByRole('img', { name: /^Photo/ })).toBeNull()) // the last one: the viewer closes too
  })
})
