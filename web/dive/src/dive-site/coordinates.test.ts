import { describe, expect, test } from 'vitest'
import { formatCoordinates, nearbyDiveWithPosition, parseCoordinates } from './coordinates'
import { makeDive } from '../test/fixtures'

describe('coordinates', () => {

  test('reads coordinates typed or pasted in', () => {
    expect(parseCoordinates('8.6533, 97.6452')).toEqual({ lat: 8.6533, lng: 97.6452 })
    expect(parseCoordinates(' 8.6533 97.6452 ')).toEqual({ lat: 8.6533, lng: 97.6452 })
    expect(parseCoordinates('-20.5,-86.9')).toEqual({ lat: -20.5, lng: -86.9 })
  })

  test("refuses what isn't two numbers on the map", () => {
    for (const text of ['', '8.65', '8.6533,', ',97.6452', '8.65, 97.64, 3', 'north, east', '91, 0', '0, -181']) {
      expect(parseCoordinates(text)).toBeNull()
    }
  })

  test('shows four decimal places', () => {
    expect(formatCoordinates({ lat: 8.653312, lng: 97.6 })).toBe('8.6533, 97.6000')
  })

  // ex. three dives from the same boat, where the computer missed the GPS on one of them
  test('finds the closest dive in time that has a position, within 12 hours', () => {
    const lost = makeDive({ id: 'lost', dive_date: '2026-12-11', dive_time: '13:00:00' })
    const morning = makeDive({ id: 'morning', dive_date: '2026-12-11', dive_time: '09:00:00', start_latitude: 8.65, start_longitude: 97.64 })
    const noon = makeDive({ id: 'noon', dive_date: '2026-12-11', dive_time: '11:30:00', start_latitude: 8.66, start_longitude: 97.65 })
    const noGPS = makeDive({ id: 'no-gps', dive_date: '2026-12-11', dive_time: '12:45:00' })
    const tomorrow = makeDive({ id: 'tomorrow', dive_date: '2026-12-12', dive_time: '09:00:00', start_latitude: 8.7, start_longitude: 97.7 })

    expect(nearbyDiveWithPosition(lost, [tomorrow, lost, noGPS, noon, morning])?.id).toBe('noon')
    expect(nearbyDiveWithPosition(lost, [lost, tomorrow])).toBeNull()
  })
})
