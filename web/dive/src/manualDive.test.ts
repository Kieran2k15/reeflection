import { describe, expect, test } from 'vitest'
import { EMPTY_FIELDS, newDiveFromFields } from './manualDive'

const FILLED = { ...EMPTY_FIELDS, date: '2026-12-11', time: '11:49', depth: '24.7', duration: '56' }

describe('newDiveFromFields', () => {

  test('the required fields, as the API wants them', () => {
    expect(newDiveFromFields(FILLED)).toEqual({ start_time_local: '2026-12-11T11:49:00', duration_seconds: 3360, max_depth_m: 24.7, water_type: 'salt' })
  })

  test('optional fields only when filled in, trimmed', () => {
    const dive = newDiveFromFields({
      ...FILLED, temperature: '28', waterType: 'fresh', site: ' Koh Bon ', coordinates: '8.6533, 97.6452', notes: ' Mantas ',
    })
    expect(dive).toEqual({
      start_time_local: '2026-12-11T11:49:00', duration_seconds: 3360, max_depth_m: 24.7, water_type: 'fresh', min_temp_c: 28,
      site_name: 'Koh Bon', position: { latitude: 8.6533, longitude: 97.6452 }, dive_notes: 'Mantas',
    })
  })

  test('0 °C is a temperature, not a missing one, and so is below 0', () => {
    expect(newDiveFromFields({ ...FILLED, temperature: '0' })).toMatchObject({ min_temp_c: 0 })
    expect(newDiveFromFields({ ...FILLED, temperature: '-1.5' })).toMatchObject({ min_temp_c: -1.5 })
  })

  test('a decimal comma reads like a decimal point', () => {
    expect(newDiveFromFields({ ...FILLED, depth: '24,7', duration: '56,5', temperature: '-1,5' }))
      .toMatchObject({ max_depth_m: 24.7, duration_seconds: 3390, min_temp_c: -1.5 })
  })

  test("says what's missing or can't be read", () => {
    expect(newDiveFromFields({ ...FILLED, time: '' })).toBe('Enter the date and time of the dive')
    expect(newDiveFromFields({ ...FILLED, depth: '' })).toBe('Enter the max depth in metres')
    expect(newDiveFromFields({ ...FILLED, depth: 'deep' })).toBe('Enter the max depth in metres')
    expect(newDiveFromFields({ ...FILLED, duration: ' ' })).toBe('Enter the dive time in minutes')
    expect(newDiveFromFields({ ...FILLED, temperature: 'warm' })).toBe('Enter the water temperature as a number')
  })
})
