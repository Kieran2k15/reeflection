import { describe, expect, test } from 'vitest'
import {
  newestFirst,
  durationParts,
  firstName,
  formatDateRange,
  formatDays,
  formatDensity,
  formatDepth,
  formatDuration,
  formatHours,
  formatMinSec,
  formatMonth,
  formatSource,
  formatTemp,
  formatWaterType,
  initials,
} from './format'

// formatDate and formatTime aren't here: they use the browser's locale and time zone

describe('formatDuration', () => {
  test.each([
    [0, '0 min'],
    [3420, '57 min'],
    [89, '1 min'],
    [90, '2 min'], // rounds half up
  ])('%s s → %s', (seconds, want) => {
    expect(formatDuration(seconds)).toBe(want)
  })
})

describe('formatMinSec', () => {
  test.each([
    [0, '0 min 0 s'],
    [190, '3 min 10 s'],
    [59.6, '1 min 0 s'], // rounds to whole seconds first
  ])('%s s → %s', (seconds, want) => {
    expect(formatMinSec(seconds)).toBe(want)
  })
})

describe('formatDepth', () => {
  test.each([
    [41.5, '41.5 m'],
    [18, '18.0 m'],
    [0.04, '0.0 m'],
  ])('%s → %s', (meters, want) => {
    expect(formatDepth(meters)).toBe(want)
  })
})

describe('formatTemp', () => {
  test.each([
    [27.6, '28 °C'],
    [0, '0 °C'], // 0 is a temperature, not missing
    [-1.4, '-1 °C'],
    [null, 'Unknown'],
    [undefined, 'Unknown'],
  ])('%s → %s', (celsius, want) => {
    expect(formatTemp(celsius)).toBe(want)
  })
})

describe('formatDensity', () => {
  test.each([
    [1025, '1025 kg/m³'],
    [1019.6, '1020 kg/m³'],
  ])('%s → %s', (density, want) => {
    expect(formatDensity(density)).toBe(want)
  })
})

describe('formatWaterType', () => {
  test.each([
    ['salt', null, 'Salt'],
    ['fresh', null, 'Fresh'],
    ['en13319', null, 'EN13319'],
    ['custom', 1010, '1010 kg/m³'],
    ['custom', null, 'Custom'],
    [null, null, 'Unknown'],
    ['something new', null, 'Unknown'],
  ])('%s, %s → %s', (waterType, density, want) => {
    expect(formatWaterType(waterType, density)).toBe(want)
  })

  test('density is optional', () => {
    expect(formatWaterType('custom')).toBe('Custom')
  })
})

describe('formatHours', () => {
  test.each([
    [0, '0 h 0 min'],
    [45600, '12 h 40 min'],
    [3570, '1 h 0 min'], // 59.5 min rounds up to the hour
  ])('%s s → %s', (seconds, want) => {
    expect(formatHours(seconds)).toBe(want)
  })
})

describe('durationParts', () => {
  test.each<[number, [number, string][]]>([
    [0, [[0, 'min']]],
    [29, [[0, 'min']]],
    [30, [[1, 'min']]],
    [2700, [[45, 'min']]],
    [3599, [[1, 'h'], [0, 'min']]], // rounds to 60 min, which is an hour
    [3600, [[1, 'h'], [0, 'min']]],
    [7800, [[2, 'h'], [10, 'min']]],
    [86400, [[1, 'd'], [0, 'h'], [0, 'min']]],
    [274320, [[3, 'd'], [4, 'h'], [12, 'min']]],
  ])('%s s', (seconds, want) => {
    expect(durationParts(seconds)).toEqual(want)
  })
})

describe('formatDays', () => {
  test.each<[number, number | undefined, string]>([
    [2700, undefined, '45 min'],
    [7800, undefined, '2 h 10 min'],
    [7800, 1, '2 h'],
    [274320, undefined, '3 d 4 h 12 min'],
    [274320, 2, '3 d 4 h'],
  ])('%s s, parts %s → %s', (seconds, parts, want) => {
    expect(formatDays(seconds, parts)).toBe(want)
  })
})

describe('firstName', () => {
  test.each([
    ['Kieran Crawford', 'Kieran'],
    ['  Barry   Cuda ', 'Barry'],
    ['Cher', 'Cher'],
    ['', ''],
  ])('%j → %j', (name, want) => {
    expect(firstName(name)).toBe(want)
  })
})

describe('initials', () => {
  test.each([
    ['Kieran Crawford', 'KC'],
    ['barry cuda', 'BC'],
    ['Cher', 'C'],
    ['Anne Marie Smith', 'AM'], // two at most
    ['', '?'],
    ['   ', '?'],
  ])('%j → %s', (name, want) => {
    expect(initials(name)).toBe(want)
  })
})

describe('formatSource', () => {
  test.each([
    ['fit', 'Garmin FIT'],
    ['uddf', 'Shearwater UDDF'],
    ['manual', 'Entered manually'],
    ['logbook', 'Scanned logbook'],
    ['xml', 'XML'],
  ])('%s → %s', (format, want) => {
    expect(formatSource(format)).toBe(want)
  })
})

describe('formatMonth', () => {
  test.each<[string, boolean, string]>([
    ['2026-03', false, 'Mar'],
    ['2026-03', true, 'Mar 2026'],
    ['2025-12', false, 'Dec'],
    ['2026-01', true, 'Jan 2026'],
    ['2026-13', false, '2026-13'], // not a month
    ['', true, ''],
  ])('%j, year %s → %j', (month, withYear, want) => {
    expect(formatMonth(month, withYear)).toBe(want)
  })
})

// In English, so the result doesn't depend on the machine running the tests.
// Intl puts thin spaces around the dash, so spaces are compared loosely
describe('formatDateRange', () => {
  const spaced = (text: string) => text.replace(/\s/g, ' ')

  test('one day', () => {
    expect(spaced(formatDateRange('2026-09-24', '2026-09-24', 'en-US'))).toBe('Sep 24, 2026')
  })
  test('the same month says the month and year once', () => {
    expect(spaced(formatDateRange('2026-09-24', '2026-09-25', 'en-US'))).toBe('Sep 24 – 25, 2026')
  })
  test('across months', () => {
    expect(spaced(formatDateRange('2026-09-29', '2026-10-02', 'en-US'))).toBe('Sep 29 – Oct 2, 2026')
  })
  test('across years', () => {
    expect(spaced(formatDateRange('2025-12-28', '2026-01-03', 'en-US'))).toBe('Dec 28, 2025 – Jan 3, 2026')
  })
})

describe('newestFirst', () => {
  test('by date, then time, a dive with no time last on its day', () => {
    const dives = [
      { id: 'a', dive_date: '2026-12-10', dive_time: '09:00:00' },
      { id: 'b', dive_date: '2026-12-11', dive_time: null },
      { id: 'c', dive_date: '2026-12-11', dive_time: '14:30:00' },
      { id: 'd', dive_date: '2026-12-11', dive_time: '11:49:00' },
      { id: 'e', dive_date: '2026-12-12', dive_time: '08:00:00' },
    ]
    expect(dives.sort(newestFirst).map((d) => d.id)).toEqual(['e', 'c', 'd', 'b', 'a'])
  })

  test('each way round', () => {
    const timed = { dive_date: '2026-12-11', dive_time: '11:49:00' }
    const untimed = { dive_date: '2026-12-11', dive_time: null }
    expect(newestFirst(timed, untimed)).toBe(-1)
    expect(newestFirst(untimed, timed)).toBe(1)
    expect(newestFirst(untimed, { ...untimed })).toBe(0)
    expect(newestFirst(timed, { ...timed })).toBe(0)
  })
})
