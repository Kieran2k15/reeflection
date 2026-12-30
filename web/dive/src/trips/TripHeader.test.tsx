// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'
import { describe, expect, test, vi } from 'vitest'
import { getTrip, renameTrip, type Trip } from '../api'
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

  // Renamed on trip A's page, then off to trip B before the rename finished: A mustn't be reported to the page
  test("a rename that finishes after the header is gone isn't reported", async () => {
    vi.mocked(getTrip).mockResolvedValue(makeTrip({ id: 't-a', name: 'Sipadan' }))
    let finishRename: () => void = () => {}
    vi.mocked(renameTrip).mockReturnValue(new Promise((resolve) => { finishRename = () => resolve() }))
    const onLoaded = vi.fn()
    const { unmount } = render(<MemoryRouter><TripHeader tripId="t-a" readOnly={false} onLoaded={onLoaded} /></MemoryRouter>)
    await screen.findByRole('heading', { name: 'Sipadan' })
    const user = userEvent.setup()

    await user.click(screen.getByRole('button', { name: 'Rename trip' }))
    await user.clear(screen.getByRole('textbox', { name: 'Rename trip' }))
    await user.type(screen.getByRole('textbox', { name: 'Rename trip' }), 'Mabul{Enter}')
    unmount()
    finishRename()
    await new Promise((resolve) => setTimeout(resolve, 0))
    expect(onLoaded).toHaveBeenCalledTimes(1)
  })
})
