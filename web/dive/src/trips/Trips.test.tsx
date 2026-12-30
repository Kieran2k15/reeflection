// @vitest-environment jsdom
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { batchUpdateDives, createTrip, getDrawings, getPhotos, getTrip, getTrips, listDives, setTripCover } from '../api'
import { makeDive, makeTrip } from '../test/fixtures'
import { coverUrls } from './tripCovers'
import Trips from './Trips'

vi.mock('../api', () => ({
  batchUpdateDives: vi.fn(),
  createTrip: vi.fn(),
  getDrawings: vi.fn(),
  getPhotos: vi.fn(),
  getTrip: vi.fn(),
  getTrips: vi.fn(),
  listDives: vi.fn(),
  renameTrip: vi.fn(),
  setTripCover: vi.fn(),
}))

const SIPADAN = makeTrip({ id: 't-sipadan', name: 'Sipadan', first_dive: '2026-05-09', last_dive: '2026-05-11', dive_count: 3 })
const COZUMEL = makeTrip({ id: 't-cozumel', name: 'Cozumel', first_dive: '2025-06-02', last_dive: '2025-06-09', dive_count: 2 })
const BONAIRE = makeTrip({ id: 't-bonaire', name: 'Bonaire', first_dive: '2025-10-01', last_dive: '2025-10-01', dive_count: 1 })

beforeEach(() => {
  vi.mocked(getTrips).mockReset()
  vi.mocked(listDives).mockReset().mockResolvedValue([makeDive({ id: 'd-bonaire', location: 'Bonaire' })])
  vi.mocked(createTrip).mockReset().mockResolvedValue({ ...BONAIRE, first_dive: null, last_dive: null, dive_count: 0 })
  vi.mocked(batchUpdateDives).mockReset().mockResolvedValue(1)
  vi.mocked(getTrip).mockReset().mockResolvedValue(BONAIRE)
  vi.mocked(setTripCover).mockReset().mockResolvedValue(undefined)
  vi.mocked(getDrawings).mockReset().mockResolvedValue([{ id: 'da26e91d-7be0-f7bb-b7c1-f06f8f5acd24' }])
  vi.mocked(getPhotos).mockReset().mockResolvedValue([])
})

// The scene picture's URL on a trip's card
function cardScene(name: string): string {
  const card = screen.getByText(name, { selector: '.trip-card-name' }).closest('.trip-card')
  return card?.querySelectorAll('image')[1]?.getAttribute('href') ?? ''
}

function renderTrips(readOnly = false): void {
  render(<MemoryRouter><Trips readOnly={readOnly} /></MemoryRouter>)
}

// The trip names on the cards, in page order
function cardNames(): string[] {
  return [...document.querySelectorAll('.trip-card-name')].map((name) => name.textContent ?? '')
}

describe('Trips page', () => {

  test('shows the trips in the order the API sends them', async () => {
    vi.mocked(getTrips).mockResolvedValue([SIPADAN, COZUMEL])
    renderTrips()
    await screen.findByText('Sipadan')
    expect(cardNames()).toEqual(['Sipadan', 'Cozumel'])
  })

  // A new trip with dives belongs among the others by date, not first: the page loads the API's order again
  test('a new trip lands in its place by date', async () => {
    vi.mocked(getTrips).mockResolvedValueOnce([SIPADAN, COZUMEL]).mockResolvedValueOnce([SIPADAN, BONAIRE, COZUMEL])
    renderTrips()
    await screen.findByText('Sipadan')
    const user = userEvent.setup()

    await user.click(screen.getByRole('button', { name: '+ Add trip' }))
    await user.type(await screen.findByLabelText('Trip name'), 'Bonaire')
    await user.click(await screen.findByText('Bonaire', { selector: '.dive-checklist-place' }))
    await user.click(screen.getByRole('button', { name: 'Add trip' }))

    await screen.findByText('Bonaire', { selector: '.trip-card-name' })
    expect(cardNames()).toEqual(['Sipadan', 'Bonaire', 'Cozumel'])
    expect(getTrips).toHaveBeenCalledTimes(2)
  })

  test('read-only: no Add trip card', async () => {
    vi.mocked(getTrips).mockResolvedValue([SIPADAN])
    renderTrips(true)
    await screen.findByText('Sipadan')
    expect(screen.queryByRole('button', { name: '+ Add trip' })).not.toBeInTheDocument()
  })

  // Changing a picture saves it and updates the card where it is, without loading the trips again
  test('changing a trip\'s picture', async () => {
    vi.mocked(getTrips).mockResolvedValue([SIPADAN, COZUMEL])
    renderTrips()
    await screen.findByText('Sipadan')
    const user = userEvent.setup()

    const manta = coverUrls('t-cozumel', 'da26e91d-7be0-f7bb-b7c1-f06f8f5acd24').scene
    expect(cardScene('Cozumel')).not.toBe(manta)

    await user.click(screen.getByRole('button', { name: 'Change the cover for Cozumel' }))
    await user.click(await screen.findByRole('button', { name: 'Sketch 1' }))
    await user.click(screen.getByRole('button', { name: 'Save' }))

    expect(setTripCover).toHaveBeenCalledWith('t-cozumel', 'da26e91d-7be0-f7bb-b7c1-f06f8f5acd24')
    await waitFor(() => expect(cardScene('Cozumel')).toBe(manta))
    expect(cardNames()).toEqual(['Sipadan', 'Cozumel'])
    expect(getTrips).toHaveBeenCalledTimes(1)
  })

  test('read-only: no button to change a picture', async () => {
    vi.mocked(getTrips).mockResolvedValue([SIPADAN])
    renderTrips(true)
    await screen.findByText('Sipadan')
    expect(screen.queryByRole('button', { name: /Change the cover/ })).not.toBeInTheDocument()
  })

  test('says when the trips could not be loaded', async () => {
    vi.mocked(getTrips).mockRejectedValue(new Error('server down'))
    renderTrips()
    expect(await screen.findByText("Couldn't load trips: server down")).toBeInTheDocument()
  })
})
