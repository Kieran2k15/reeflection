import { describe, expect, test } from 'vitest'
import type { ScannedDive } from '../api'
import { EMPTY_DETAILS, EMPTY_FIELDS, fieldsFromScan, newDiveFromFields, type DetailFields } from './manualDive'

const FILLED = { ...EMPTY_FIELDS, date: '2026-12-11', time: '11:49', depth: '24.7', duration: '56' }

describe('newDiveFromFields', () => {

  test('the required fields, as the API wants them', () => {
    expect(newDiveFromFields(FILLED)).toEqual({ dive_date: '2026-12-11', dive_time: '11:49:00', duration_seconds: 3360, max_depth_m: 24.7, water_type: 'salt' })
  })

  test('optional fields only when filled in, trimmed', () => {
    const dive = newDiveFromFields({
      ...FILLED, temperature: '28', waterType: 'fresh', site: ' Koh Bon ', coordinates: '8.6533, 97.6452', notes: ' Mantas ',
    })
    expect(dive).toEqual({
      dive_date: '2026-12-11', dive_time: '11:49:00', duration_seconds: 3360, max_depth_m: 24.7, water_type: 'fresh', min_temp_c: 28,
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

  // Logbooks often have only the date
  test('the time is optional', () => {
    expect(newDiveFromFields({ ...FILLED, time: '' })).toMatchObject({ dive_date: '2026-12-11', dive_time: null })
    expect(newDiveFromFields(FILLED)).toMatchObject({ dive_date: '2026-12-11', dive_time: '11:49:00' })
  })

  test("says what's missing or can't be read", () => {
    expect(newDiveFromFields({ ...FILLED, date: '' })).toBe('Enter the date of the dive')
    expect(newDiveFromFields({ ...FILLED, depth: '' })).toBe('Enter the max depth in metres')
    expect(newDiveFromFields({ ...FILLED, depth: 'deep' })).toBe('Enter the max depth in metres')
    expect(newDiveFromFields({ ...FILLED, duration: ' ' })).toBe('Enter the dive time in minutes')
    expect(newDiveFromFields({ ...FILLED, temperature: 'warm' })).toBe('Enter the bottom temperature as a number')
  })
})

describe('details', () => {

  const withDetails = (details: Partial<DetailFields>) => ({ ...FILLED, details: { ...EMPTY_DETAILS, ...details } })

  test('filled-in, picked and ticked details are sent, the rest left out', () => {
    expect(newDiveFromFields(withDetails({ boat: ' Spectre ', entry: 'boat', visibility_m: '24,4', suit: 'dry_suit', hood: true, vest: true, gas: 'nitrox', oxygen_percent: '32', dive_types: ['wreck', 'night'] })))
      .toMatchObject({ boat: 'Spectre', entry: 'boat', visibility_m: 24.4, suit: 'dry_suit', hood: true, vest: true, gas: 'nitrox', oxygen_percent: 32, dive_types: ['wreck', 'night'] })
    const plain = newDiveFromFields(FILLED)
    expect(plain).not.toHaveProperty('boat')
    expect(plain).not.toHaveProperty('hood')
    expect(plain).not.toHaveProperty('entry')
    expect(plain).not.toHaveProperty('dive_types')
  })

  test('a cylinder size is in litres unless cubic feet was picked, and a unit alone is left out', () => {
    expect(newDiveFromFields(withDetails({ cylinder_size: '12' }))).toMatchObject({ cylinder_size: 12, cylinder_size_unit: 'l' })
    expect(newDiveFromFields(withDetails({ cylinder_size: '80', cylinder_size_unit: 'cuft' }))).toMatchObject({ cylinder_size: 80, cylinder_size_unit: 'cuft' })
    expect(newDiveFromFields(withDetails({ cylinder_size_unit: 'cuft' }))).not.toHaveProperty('cylinder_size_unit')
  })

  test('a detail that is not a number says which', () => {
    expect(newDiveFromFields(withDetails({ visibility_m: '80+ ft' }))).toBe('Enter the visibility in metres as a number')
    expect(newDiveFromFields(withDetails({ start_pressure_bar: 'full' }))).toBe('Enter the start pressure in bar as a number')
  })

  test('details read from a page fill the form, numbers to one decimal place', () => {
    const fields = fieldsFromScan({
      date: null, time_in: null, max_depth_m: null, dive_time_minutes: null, min_temp_c: null, water_type: null,
      site_name: null, notes: null, latitude: null, longitude: null,
      boat: 'Spectre', entry: 'boat', visibility_m: 24.384, weight_kg: 17.236, start_pressure_bar: 227.527, suit: 'dry_suit', hood: true, vest: true, dive_types: ['kelp'],
    })
    expect(fields.details).toMatchObject({ boat: 'Spectre', entry: 'boat', visibility_m: '24.4', weight_kg: '17.2', start_pressure_bar: '227.5', suit: 'dry_suit', hood: true, gloves: false, vest: true, computer: '', air_temp_c: '', dive_types: ['kelp'] })
  })
})

describe('fieldsFromScan', () => {

  test("what was read fills the form, what wasn't stays blank", () => {
    expect(fieldsFromScan({
      date: '2026-12-11', time_in: '11:49', max_depth_m: 24.7, dive_time_minutes: 56, min_temp_c: null,
      water_type: null, site_name: 'Koh Bon', notes: null, latitude: null, longitude: null,
    })).toEqual({ ...EMPTY_FIELDS, date: '2026-12-11', time: '11:49', depth: '24.7', duration: '56', site: 'Koh Bon' })
  })

  test('numbers converted from feet and °F show to one decimal place, the dive time to the second', () => {
    expect(fieldsFromScan({
      date: null, time_in: null, max_depth_m: 9.25068, dive_time_minutes: 22.333, min_temp_c: 22.7778,
      water_type: null, site_name: null, notes: null, latitude: null, longitude: null,
    })).toMatchObject({ depth: '9.3', duration: '22.33', temperature: '22.8' })
  })

  test('the dive time read as minutes saves to the second', () => {
    const fields = fieldsFromScan({
      date: '2019-10-27', time_in: null, max_depth_m: 9.3, dive_time_minutes: 22 + 20 / 60, min_temp_c: null,
      water_type: null, site_name: null, notes: null, latitude: null, longitude: null,
    })
    expect(newDiveFromFields(fields)).toMatchObject({ duration_seconds: 1340 })
  })

  test("a position guessed from the site's name goes on the map", () => {
    expect(fieldsFromScan({
      date: null, time_in: null, max_depth_m: null, dive_time_minutes: null, min_temp_c: null,
      water_type: null, site_name: 'Richelieu Rock', notes: null, latitude: 9.36418, longitude: 98.02372,
    }).coordinates).toBe('9.3642, 98.0237')
  })

  test('no position from an API that sends none: no pin, no crash', () => {
    const fromOlderApi = {
      date: null, time_in: null, max_depth_m: null, dive_time_minutes: null, min_temp_c: null,
      water_type: null, site_name: 'Koh Bon', notes: null,
    } as unknown as ScannedDive
    expect(fieldsFromScan(fromOlderApi).coordinates).toBe('')
  })

  test('0 °C and fresh water come through', () => {
    expect(fieldsFromScan({
      date: null, time_in: null, max_depth_m: null, dive_time_minutes: null, min_temp_c: 0,
      water_type: 'fresh', site_name: null, notes: null, latitude: null, longitude: null,
    })).toMatchObject({ temperature: '0', waterType: 'fresh' })
  })
})
