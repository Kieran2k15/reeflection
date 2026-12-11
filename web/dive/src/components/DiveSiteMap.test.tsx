// @vitest-environment jsdom
import { render } from '@testing-library/react'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { FitToPoints } from './DiveSiteMap'

// Just enough of a Google map for FitToPoints
const map = {
  setCenter: vi.fn(),
  setZoom: vi.fn(),
  fitBounds: vi.fn(),
  getZoom: vi.fn(() => 9),
  addListener: vi.fn(() => ({ remove: vi.fn() })),
}

vi.mock('@vis.gl/react-google-maps', () => ({ useMap: () => map }))

beforeEach(() => vi.clearAllMocks())

// Two dive sites far apart, and a third somewhere else
const COZUMEL = { lat: 20.42, lng: -86.92 }
const BONAIRE = { lat: 12.15, lng: -68.27 }
const SIPADAN = { lat: 4.11, lng: 118.63 }

describe('FitToPoints', () => {

  test('fits the map to the points', () => {
    render(<FitToPoints points={[COZUMEL, BONAIRE]} onFitted={vi.fn()} />)
    expect(map.fitBounds).toHaveBeenCalledWith({ north: 20.42, south: 12.15, east: -68.27, west: -86.92 }, 40)
  })

  // ex. a trip with one dive (entry and exit) gets a second dive: still two points, but different ones
  test('fits again when the points change, even if there are as many', () => {
    const { rerender } = render(<FitToPoints points={[COZUMEL, BONAIRE]} onFitted={vi.fn()} />)
    rerender(<FitToPoints points={[COZUMEL, SIPADAN]} onFitted={vi.fn()} />)
    expect(map.fitBounds).toHaveBeenCalledTimes(2)
    expect(map.fitBounds).toHaveBeenLastCalledWith({ north: 20.42, south: 4.11, east: 118.63, west: -86.92 }, 40)
  })

  // Re-renders that don't move the points mustn't undo the user's own zooming
  test('does not fit again for the same points', () => {
    const { rerender } = render(<FitToPoints points={[COZUMEL, BONAIRE]} onFitted={vi.fn()} />)
    rerender(<FitToPoints points={[{ ...COZUMEL }, { ...BONAIRE }]} onFitted={vi.fn()} />)
    expect(map.fitBounds).toHaveBeenCalledTimes(1)
  })
})
