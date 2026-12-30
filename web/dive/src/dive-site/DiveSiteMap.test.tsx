// @vitest-environment jsdom
import { render } from '@testing-library/react'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { makeDive } from '../test/fixtures'
import { divePosition, FitToPoints, positionSetByDiver } from './DiveSiteMap'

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

describe('divePosition', () => {

  // The diver's position wins over the file's GPS, which is kept
  test("the diver's position, then the start, then the end", () => {
    const both = makeDive({ id: 'd1', start_latitude: 1, start_longitude: 2, end_latitude: 3, end_longitude: 4 })
    expect(divePosition(both)).toEqual({ lat: 1, lng: 2 })
    expect(divePosition({ ...both, start_latitude: null, start_longitude: null })).toEqual({ lat: 3, lng: 4 })
    expect(divePosition({ ...both, position: { latitude: 5, longitude: 6 } })).toEqual({ lat: 5, lng: 6 })
    expect(divePosition(makeDive({ id: 'd2' }))).toBeNull()
  })

  test('knows when the position was set by the diver', () => {
    expect(positionSetByDiver(makeDive({ id: 'd1', start_latitude: 1, start_longitude: 2 }))).toBe(false)
    expect(positionSetByDiver(makeDive({ id: 'd1', position: { latitude: 5, longitude: 6 } }))).toBe(true)
  })
})
