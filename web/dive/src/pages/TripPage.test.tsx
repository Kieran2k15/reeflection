// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { batchUpdateDives, deleteTrip, getTrip, getTrips, listDives, renameTrip } from '../api'
import { makeDive, makeTrip } from '../test/fixtures'
import TripPage from './TripPage'

vi.mock('../api', () => ({
  batchUpdateDives: vi.fn().mockResolvedValue(1),
  deleteTrip: vi.fn().mockResolvedValue(undefined),
  getTrip: vi.fn(),
  getTrips: vi.fn().mockResolvedValue([]),
  listDives: vi.fn(),
  renameTrip: vi.fn().mockResolvedValue(undefined),
}))

beforeEach(() => {
  vi.mocked(getTrip).mockReset()
  vi.mocked(listDives).mockReset().mockResolvedValue([])
})

// The trip page at /trips/<id>, as the router shows it
function renderTripPage(id: string): void {
  render(
    <MemoryRouter initialEntries={[`/trips/${id}`]}>
      <Routes>
        <Route path="/trips/:id" element={<TripPage mapsKey="" readOnly={false} />} />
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
  test('the gear deletes the trip, after confirming', async () => {
    vi.mocked(getTrip).mockResolvedValue(makeTrip({ id: 't-sipadan', name: 'Sipadan', dive_count: 0 }))
    renderTripPage('t-sipadan')
    await screen.findByRole('heading', { name: 'Sipadan' })
    const user = userEvent.setup()

    await user.click(screen.getByRole('button', { name: 'Trip settings' }))
    await user.click(screen.getByRole('menuitem', { name: 'Delete trip' }))
    expect(screen.queryByRole('menuitem', { name: 'Delete trip' })).not.toBeInTheDocument()
    expect(deleteTrip).not.toHaveBeenCalled()

    await user.click(screen.getByRole('button', { name: 'Delete' }))
    expect(deleteTrip).toHaveBeenCalledWith('t-sipadan')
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

  // The gear's dialog names the trip, so it has to follow a rename
  test('after a rename, Delete asks about the new name', async () => {
    vi.mocked(getTrip).mockResolvedValue(makeTrip({ id: 't-sipadan', name: 'Sipadan', dive_count: 0 }))
    renderTripPage('t-sipadan')
    await screen.findByRole('heading', { name: 'Sipadan' })
    const user = userEvent.setup()

    await user.click(screen.getByRole('button', { name: 'Rename trip' }))
    await user.clear(screen.getByRole('textbox', { name: 'Rename trip' }))
    await user.type(screen.getByRole('textbox', { name: 'Rename trip' }), 'Mabul{Enter}')
    expect(renameTrip).toHaveBeenCalledWith('t-sipadan', 'Mabul')

    await user.click(await screen.findByRole('button', { name: 'Trip settings' }))
    await user.click(screen.getByRole('menuitem', { name: 'Delete trip' }))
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

  test('read-only: no Add dives or settings', async () => {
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
    expect(screen.queryByRole('button', { name: 'Trip settings' })).not.toBeInTheDocument()
  })
})
