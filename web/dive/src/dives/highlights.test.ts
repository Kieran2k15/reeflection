import { describe, expect, test } from 'vitest'
import type { DiveEvent, DiveFlag, DiveHighlight } from '../api'
import { diveEvents, diveHighlights, highlightNote, worstFlag } from './highlights'

describe('highlightNote', () => {

  test.each<[DiveHighlight['kind'], DiveHighlight['level'], string]>([
    ['safety_stop', 'ok', 'Safety stop zone'],
    ['safety_stop', 'minor', 'Short safety stop'],
    ['safety_stop', 'warn', 'Missed safety stop'],
    ['ascent', 'minor', 'Slightly fast ascent'],
    ['ascent', 'warn', 'Fast ascent'],
    ['ascent', 'critical', 'Critical ascent rate'],
    ['descent', 'warn', 'Fast descent'],
    ['descent', 'critical', 'Critical descent rate'],
    ['deco', 'warn', 'In deco'],
    ['deco', 'critical', 'Surfaced in deco'],
  ])('%s at %s is "%s"', (kind, level, note) => {
    expect(highlightNote({ kind, level })).toBe(note)
  })
})

describe('diveHighlights', () => {

  test('each highlight from the API, with its label and times', () => {
    const highlight: DiveHighlight = { kind: 'ascent', level: 'warn', start_s: 2400, end_s: 2460, start_depth_m: 12, end_depth_m: 3, max_rate_m_min: 14 }
    expect(diveHighlights({ highlights: [highlight] })).toEqual([{ kind: 'ascent', level: 'warn', note: 'Fast ascent', start: 2400, end: 2460 }])
  })

  test('none when the dive has none', () => {
    expect(diveHighlights({})).toEqual([])
  })
})

describe('diveEvents', () => {

  test("each event's label and time", () => {
    const events: DiveEvent[] = [{ kind: 'safety_stop_started', t: 2500 }, { kind: 'po2_critical_high', t: 900 }]
    expect(diveEvents({ events })).toEqual([
      { note: 'Safety stop started', seconds: 2500 },
      { note: 'Critically high PPO2', seconds: 900 },
    ])
  })

  test('none when the dive has none', () => {
    expect(diveEvents({})).toEqual([])
  })
})

describe('worstFlag', () => {

  const flag = (level: DiveFlag['level'], start_s = 0): DiveFlag => ({ kind: 'ascent', level, start_s })

  test('the most serious flag', () => {
    expect(worstFlag([flag('minor'), flag('critical'), flag('warn')])).toEqual(flag('critical'))
  })

  test('the first of equally serious flags', () => {
    expect(worstFlag([flag('warn', 10), flag('warn', 20)])).toEqual(flag('warn', 10))
  })

  test('undefined for a dive with no flags', () => {
    expect(worstFlag([])).toBeUndefined()
    expect(worstFlag()).toBeUndefined()
  })
})
