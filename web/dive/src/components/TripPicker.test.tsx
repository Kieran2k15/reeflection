// @vitest-environment jsdom
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { createTrip, getTrips } from '../api'
import { makeTrip } from '../test/fixtures'
import TripPicker from './TripPicker'

vi.mock('../api', () => ({ getTrips: vi.fn(), createTrip: vi.fn() }))

const TRIPS = [
  makeTrip({ id: 't-sipadan', name: 'Sipadan, Malaysia' }),
  makeTrip({ id: 't-redsea', name: 'Red Sea, Egypt' }),
]

beforeEach(() => {
  vi.mocked(getTrips).mockReset().mockResolvedValue(TRIPS)
  vi.mocked(createTrip).mockReset()
})

// A dive's trip line, as on the dive page
function renderPicker(onPick: (tripId: string) => Promise<void>, readOnly = false) {
  render(
    <MemoryRouter>
      <TripPicker value="t-sipadan" readOnly={readOnly} onPick={onPick} />
    </MemoryRouter>,
  )
  return userEvent.setup()
}

describe('TripPicker for one dive', () => {

  test('shows the trip as a link, with a pencil that opens the menu', async () => {
    const user = renderPicker(vi.fn())
    expect(await screen.findByRole('link', { name: 'Sipadan, Malaysia' })).toHaveAttribute('href', '/trips/t-sipadan')
    await user.click(screen.getByRole('button', { name: 'Change trip' }))
    expect(screen.getByRole('combobox')).toBeInTheDocument()
  })

  test('picking a trip saves it and closes the menu', async () => {
    const onPick = vi.fn().mockResolvedValue(undefined)
    const user = renderPicker(onPick)
    await screen.findByRole('link', { name: 'Sipadan, Malaysia' })
    await user.click(screen.getByRole('button', { name: 'Change trip' }))
    await user.click(screen.getByText('Red Sea, Egypt'))
    expect(onPick).toHaveBeenCalledWith('t-redsea')
    expect(screen.queryByRole('combobox')).not.toBeInTheDocument()
  })

  // The menu shows each trip's dive count, so it reads the trips again after the dive moves
  test('after a pick, the menu shows the new dive counts', async () => {
    vi.mocked(getTrips)
      .mockResolvedValueOnce([{ ...TRIPS[0], dive_count: 1 }, TRIPS[1]])
      .mockResolvedValueOnce([TRIPS[0], { ...TRIPS[1], dive_count: 1 }])
    const user = renderPicker(vi.fn().mockResolvedValue(undefined))
    await screen.findByRole('link', { name: 'Sipadan, Malaysia' })

    await user.click(screen.getByRole('button', { name: 'Change trip' }))
    await user.click(screen.getByText('Red Sea, Egypt'))
    expect(getTrips).toHaveBeenCalledTimes(2)

    await user.click(screen.getByRole('button', { name: 'Change trip' }))
    const trips = screen.getAllByRole('option').map((option) => option.textContent).filter((text) => text !== 'Remove from trip')
    expect(trips).toEqual(['Sipadan, Malaysia0 dives✓', 'Red Sea, Egypt1 dive'])
  })

  test('a failed save stays open with the error', async () => {
    const user = renderPicker(vi.fn().mockRejectedValue(new Error('server down')))
    await screen.findByRole('link', { name: 'Sipadan, Malaysia' })
    await user.click(screen.getByRole('button', { name: 'Change trip' }))
    await user.click(screen.getByText('Red Sea, Egypt'))
    expect(await screen.findByText("Couldn't save: server down")).toBeInTheDocument()
    expect(screen.getByRole('combobox')).toBeInTheDocument()
  })

  test('creates a new trip, then puts the dive in it', async () => {
    vi.mocked(createTrip).mockResolvedValue(makeTrip({ id: 't-bonaire', name: 'Bonaire' }))
    const onPick = vi.fn().mockResolvedValue(undefined)
    const user = renderPicker(onPick)
    await screen.findByRole('link', { name: 'Sipadan, Malaysia' })
    await user.click(screen.getByRole('button', { name: 'Change trip' }))
    await user.type(screen.getByRole('combobox'), 'Bonaire{Enter}')
    expect(createTrip).toHaveBeenCalledWith('Bonaire')
    expect(onPick).toHaveBeenCalledWith('t-bonaire')
    expect(screen.queryByRole('combobox')).not.toBeInTheDocument()
  })

  // The first list is still loading when a trip is created: its late answer mustn't drop the new trip
  test('a slow first load does not replace the list refreshed after creating a trip', async () => {
    const bonaire = makeTrip({ id: 't-bonaire', name: 'Bonaire' })
    let finishFirst: (trips: typeof TRIPS) => void = () => {}

    // The first load hangs; later ones answer with the trips the server has, Bonaire once it's created
    vi.mocked(getTrips)
      .mockReturnValueOnce(new Promise((resolve) => { finishFirst = resolve }))
      .mockImplementation(async () => (vi.mocked(createTrip).mock.calls.length > 0 ? [bonaire, ...TRIPS] : TRIPS))
    vi.mocked(createTrip).mockResolvedValue(bonaire)
    const user = renderPicker(vi.fn().mockResolvedValue(undefined))

    await user.click(screen.getByRole('button', { name: 'Change trip' }))
    await user.type(screen.getByRole('combobox'), 'Bonaire{Enter}')
    await waitFor(() => expect(screen.queryByRole('combobox')).not.toBeInTheDocument())
    finishFirst(TRIPS)

    await user.click(screen.getByRole('button', { name: 'Change trip' }))
    expect(await screen.findByText('Bonaire')).toBeInTheDocument()
  })

  // The trip exists, but the dive isn't in it: say so, rather than closing as if it worked
  test('creating a trip, then failing to add the dive, shows the error', async () => {
    vi.mocked(createTrip).mockResolvedValue(makeTrip({ id: 't-bonaire', name: 'Bonaire' }))
    const user = renderPicker(vi.fn().mockRejectedValue(new Error('server down')))
    await screen.findByRole('link', { name: 'Sipadan, Malaysia' })
    await user.click(screen.getByRole('button', { name: 'Change trip' }))
    await user.type(screen.getByRole('combobox'), 'Bonaire{Enter}')
    expect(await screen.findByText("Couldn't save: server down")).toBeInTheDocument()
    expect(screen.getByRole('combobox')).toBeInTheDocument()

    // The trip was made, so the trips are read again straight away
    expect(getTrips).toHaveBeenCalledTimes(2)
  })

  // Keyboard users carry on from where they opened the menu
  test('Escape closes the menu and puts focus back on the pencil', async () => {
    const user = renderPicker(vi.fn())
    await screen.findByRole('link', { name: 'Sipadan, Malaysia' })
    await user.click(screen.getByRole('button', { name: 'Change trip' }))
    await user.keyboard('{Escape}')
    expect(screen.queryByRole('combobox')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Change trip' })).toHaveFocus()
  })

  // Otherwise the menu would say "Loading trips..." for good
  test('if the trips failed to load, opening the menu tries again', async () => {
    vi.mocked(getTrips).mockRejectedValueOnce(new Error('server down')).mockResolvedValue(TRIPS)
    const user = renderPicker(vi.fn())
    await screen.findByText("Couldn't load the trip")

    await user.click(screen.getByRole('button', { name: 'Change trip' }))
    expect(await screen.findByText('Red Sea, Egypt')).toBeInTheDocument()
    expect(getTrips).toHaveBeenCalledTimes(2)
  })

  // The pencil's mousedown would otherwise close the menu just before its click opens it again
  test('the pencil closes the menu again', async () => {
    const user = renderPicker(vi.fn())
    await screen.findByRole('link', { name: 'Sipadan, Malaysia' })
    await user.click(screen.getByRole('button', { name: 'Change trip' }))
    await user.click(screen.getByRole('button', { name: 'Change trip' }))
    expect(screen.queryByRole('combobox')).not.toBeInTheDocument()
  })

  // A dive in a trip never claims to be in none, even before the trip names have loaded
  test('while the trips load, a dive in a trip shows … not "Add to a trip"', () => {
    vi.mocked(getTrips).mockReturnValue(new Promise(() => {}))
    renderPicker(vi.fn())
    expect(screen.getByText('…')).toBeInTheDocument()
    expect(screen.queryByText('Add to a trip')).not.toBeInTheDocument()
  })

  test('if the trips fail to load, a dive in a trip says so', async () => {
    vi.mocked(getTrips).mockRejectedValue(new Error('server down'))
    renderPicker(vi.fn())
    expect(await screen.findByText("Couldn't load the trip")).toBeInTheDocument()
    expect(screen.queryByText('Add to a trip')).not.toBeInTheDocument()
  })

  test('a dive in no trip says "Add to a trip"', async () => {
    render(
      <MemoryRouter>
        <TripPicker value={null} onPick={vi.fn()} />
      </MemoryRouter>,
    )
    expect(await screen.findByText('Add to a trip')).toBeInTheDocument()
  })

  test('read-only: just the link, no pencil', async () => {
    renderPicker(vi.fn(), true)
    expect(await screen.findByRole('link', { name: 'Sipadan, Malaysia' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Change trip' })).not.toBeInTheDocument()
  })
})

describe('TripPicker for the checked dives', () => {

  function renderBatch(onPick: (tripId: string) => Promise<void>) {
    render(
      <MemoryRouter>
        <TripPicker prompt="Add 3 to trip…" onPick={onPick} />
      </MemoryRouter>,
    )
    return userEvent.setup()
  }

  test('the button opens the menu, with no trip ticked', async () => {
    const user = renderBatch(vi.fn())
    await user.click(screen.getByRole('button', { name: 'Add 3 to trip…' }))
    await screen.findByText('Red Sea, Egypt')
    expect(screen.getAllByRole('option').filter((option) => option.getAttribute('aria-selected') === 'true')).toHaveLength(0)
  })

  test('picking a trip moves the dives and closes the menu', async () => {
    const onPick = vi.fn().mockResolvedValue(undefined)
    const user = renderBatch(onPick)
    await user.click(screen.getByRole('button', { name: 'Add 3 to trip…' }))
    await user.click(await screen.findByText('Red Sea, Egypt'))
    expect(onPick).toHaveBeenCalledWith('t-redsea')
    expect(screen.queryByRole('combobox')).not.toBeInTheDocument()
  })

  // A trip's page has Remove from trip as its own button, so the menu for the checked dives doesn't offer it
  test('no Remove from trip for the checked dives', async () => {
    const user = renderBatch(vi.fn())
    await user.click(screen.getByRole('button', { name: 'Add 3 to trip…' }))
    await screen.findByRole('combobox')
    expect(screen.queryByText('Remove from trip')).not.toBeInTheDocument()
  })

  test('creates a new trip for the dives', async () => {
    vi.mocked(createTrip).mockResolvedValue(makeTrip({ id: 't-bonaire', name: 'Bonaire' }))
    const onPick = vi.fn().mockResolvedValue(undefined)
    const user = renderBatch(onPick)
    await user.click(screen.getByRole('button', { name: 'Add 3 to trip…' }))
    await user.type(screen.getByRole('combobox'), 'Bonaire{Enter}')
    expect(onPick).toHaveBeenCalledWith('t-bonaire')
  })
})
