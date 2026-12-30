// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { describe, expect, test } from 'vitest'
import type { Photo } from '../api'
import { makeDive, makeTrip } from '../test/fixtures'
import PhotoSections, { photoSections, type PhotoSection } from './PhotoSections'

const photo = (id: string, taken: string | null, place: { dive_id?: string, trip_id?: string } = {}): Photo =>
  ({ id, dive_id: place.dive_id ?? null, trip_id: place.trip_id ?? null, taken_at: taken && `${taken}T10:00:00`, width: null, height: null })

// Each section as its kind and what it's for, with its photos' IDs
const summary = (sections: PhotoSection[]) => sections.map((s) => [
  s.kind === 'trip' ? s.trip.id : s.kind === 'dive' ? s.dive.id : s.kind === 'day' ? s.date : 'added',
  s.photos.map((p) => p.id),
  ...('sameDay' in s && s.sameDay.length > 0 ? [s.sameDay.map((p) => p.id)] : []),
])

const raja = makeTrip({ id: 't1', name: 'Raja Ampat', first_dive: '2026-11-14', last_dive: '2026-11-20' })
const bonaire = makeTrip({ id: 't2', name: 'Bonaire', first_dive: '2026-09-02', last_dive: '2026-09-09' })
const DIVES = [
  makeDive({ id: 'd1', trip_id: 't1', dive_date: '2026-11-16' }),
  makeDive({ id: 'd2', trip_id: null, dive_date: '2026-10-05', site_name: 'Breakwater' }), // between the trips
  makeDive({ id: 'd3', trip_id: 't2', dive_date: '2026-09-04' }),
]

describe('photoSections', () => {

  test('trips, dives outside a trip, and days, newest first', () => {
    const sections = photoSections([
      photo('p1', '2026-12-02'), // on nothing, newer than everything
      photo('p2', '2026-11-16', { dive_id: 'd1' }),
      photo('p3', '2026-11-14', { trip_id: 't1' }),
      photo('p4', '2026-10-05', { dive_id: 'd2' }),
      photo('p5', '2026-09-04', { dive_id: 'd3' }),
      photo('p6', '2026-06-01'),
    ], [raja, bonaire], DIVES)

    expect(summary(sections)).toEqual([
      ['2026-12-02', ['p1']],
      ['t1', ['p2', 'p3']],
      ['d2', ['p4']], // the one-off dive sits between the trips
      ['t2', ['p5']],
      ['2026-06-01', ['p6']],
    ])
  })

  test("a photo on neither goes with a dive's photos from the same day (the dive's, or its trip's), apart", () => {
    const sections = photoSections([
      photo('p1', '2026-11-16', { dive_id: 'd1' }), // Raja Ampat
      photo('p2', '2026-11-16'),
      photo('p3', '2026-10-05', { dive_id: 'd2' }), // Breakwater, in no trip
      photo('p4', '2026-10-05'),
      photo('p5', '2026-10-06'), // no dive that day
    ], [raja], DIVES)

    expect(summary(sections)).toEqual([['t1', ['p1'], ['p2']], ['2026-10-06', ['p5']], ['d2', ['p3'], ['p4']]])
  })

  test("a dive with no photos doesn't pull in the day's photos", () => {
    expect(summary(photoSections([photo('p1', '2026-10-05')], [], DIVES))).toEqual([['2026-10-05', ['p1']]])
  })

  test("a trip's own photo after its last dive moves the trip up", () => {
    const sections = photoSections([photo('p1', '2026-12-01', { trip_id: 't1' }), photo('p2', '2026-11-25')], [raja], [])
    expect(summary(sections).map(([key]) => key)).toEqual(['t1', '2026-11-25'])
  })

  test('photos on nothing with no date go last; an unlisted trip or dive counts as nothing', () => {
    const sections = photoSections([photo('p1', null), photo('p2', '2026-01-01', { trip_id: 'gone' }), photo('p3', '2026-01-01', { dive_id: 'gone' })], [], [])
    expect(summary(sections)).toEqual([['2026-01-01', ['p2', 'p3']], [null, ['p1']]])
  })
})

describe('PhotoSections', () => {

  test('a heading for each: the trip and dive link to them', () => {
    render(
      <MemoryRouter>
        <PhotoSections
          sections={[
            { kind: 'trip', trip: raja, photos: [photo('p1', null)], sameDay: [] },
            { kind: 'dive', dive: DIVES[1], photos: [photo('p2', null)], sameDay: [photo('p5', null)] },
            { kind: 'day', date: '2026-06-01', photos: [photo('p3', null)] },
            { kind: 'day', date: null, photos: [photo('p4', null)] },
          ]}
          tile={(p, apart) => <span key={p.id}>{p.id}{apart && ` (${apart})`}</span>}
        />
      </MemoryRouter>,
    )
    expect(screen.getByRole('link', { name: 'Raja Ampat' })).toHaveAttribute('href', '/trips/t1')
    expect(screen.getByRole('link', { name: 'Breakwater' })).toHaveAttribute('href', '/dives/d2')
    expect(screen.getByText('p5 (Not on this dive)')).toBeInTheDocument() // with the dive's, marked
    expect(screen.getByText('p2')).toBeInTheDocument() // on it: no mark
    expect(screen.getAllByRole('heading').map((h) => h.textContent)).toEqual([
      expect.stringMatching(/^Raja AmpatNov 14/), expect.stringMatching(/^BreakwaterOct 5, 2026/), 'Jun 1, 2026', 'No date',
    ])
  })
})
