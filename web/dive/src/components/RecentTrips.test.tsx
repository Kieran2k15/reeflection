// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { getTrips } from '../api'
import { makeTrip } from '../test/fixtures'
import RecentTrips from './RecentTrips'

vi.mock('../api', () => ({ getTrips: vi.fn() }))

beforeEach(() => {
  vi.mocked(getTrips).mockReset()
})

function renderRecentTrips(): void {
  render(<MemoryRouter><RecentTrips /></MemoryRouter>)
}

describe('RecentTrips', () => {

  test('each trip links to its page, with its dates and dive count', async () => {
    vi.mocked(getTrips).mockResolvedValue([
      makeTrip({ id: 't-raja', name: 'Raja Ampat 2026', first_dive: '2026-11-14T08:00:00', last_dive: '2026-11-20T08:00:00', dive_count: 21 }),
    ])
    renderRecentTrips()
    const link = await screen.findByRole('link', { name: /Raja Ampat 2026/ })
    expect(link).toHaveAttribute('href', '/trips/t-raja')
    expect(link).toHaveTextContent('21 dives')
  })

  test('shows at most five trips, leaving out ones with no dives', async () => {
    vi.mocked(getTrips).mockResolvedValue([
      makeTrip({ id: 't-empty', name: 'Empty', dive_count: 0 }),
      ...['A', 'B', 'C', 'D', 'E', 'F'].map((name) => makeTrip({ id: `t-${name}`, name: `Trip ${name}`, dive_count: 1 })),
    ])
    renderRecentTrips()
    await screen.findByText('Trip A')
    expect(screen.queryByText('Empty')).not.toBeInTheDocument()
    expect(screen.queryByText('Trip F')).not.toBeInTheDocument()
    expect(screen.getAllByRole('listitem')).toHaveLength(5)
    expect(screen.getByRole('link', { name: 'All 7' })).toHaveAttribute('href', '/trips')
  })

  test('hidden when no trip has dives', async () => {
    vi.mocked(getTrips).mockResolvedValue([makeTrip({ id: 't-empty', name: 'Empty' })])
    renderRecentTrips()
    await vi.waitFor(() => expect(getTrips).toHaveBeenCalled())
    expect(screen.queryByText('Recent trips')).not.toBeInTheDocument()
  })

  test('hidden if the trips fail to load', async () => {
    vi.mocked(getTrips).mockRejectedValue(new Error('server down'))
    renderRecentTrips()
    await vi.waitFor(() => expect(getTrips).toHaveBeenCalled())
    expect(screen.queryByText('Recent trips')).not.toBeInTheDocument()
  })
})
