// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { describe, expect, test, vi } from 'vitest'
import { getTrip, type Trip } from '../api'
import { makeTrip } from '../test/fixtures'
import TripHeader from './TripHeader'

vi.mock('../api', () => ({ getTrip: vi.fn(), renameTrip: vi.fn() }))

describe('TripHeader', () => {

  // Going from trip A to trip B before A has loaded: A's late answer mustn't reach the page, or it would hide B's actions
  test("a slow load for the trip before isn't reported", async () => {
    let finishA: (trip: Trip) => void = () => {}
    vi.mocked(getTrip)
      .mockReturnValueOnce(new Promise((resolve) => { finishA = resolve }))
      .mockResolvedValueOnce(makeTrip({ id: 't-b', name: 'Bonaire' }))
    const onLoaded = vi.fn()

    const { rerender } = render(<MemoryRouter><TripHeader tripId="t-a" readOnly={false} onLoaded={onLoaded} /></MemoryRouter>)
    rerender(<MemoryRouter><TripHeader tripId="t-b" readOnly={false} onLoaded={onLoaded} /></MemoryRouter>)
    await screen.findByRole('heading', { name: 'Bonaire' })

    finishA(makeTrip({ id: 't-a', name: 'Sipadan' }))
    await new Promise((resolve) => setTimeout(resolve, 0))
    expect(onLoaded).toHaveBeenCalledTimes(1)
    expect(onLoaded).toHaveBeenLastCalledWith(expect.objectContaining({ id: 't-b' }))
    expect(screen.getByRole('heading', { name: 'Bonaire' })).toBeInTheDocument()
  })
})
