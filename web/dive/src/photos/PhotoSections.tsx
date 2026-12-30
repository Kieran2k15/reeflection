import type { ReactElement, ReactNode } from 'react'
import { Link } from 'react-router'
import type { Dive, Photo, Trip } from '../api'
import { formatDate, formatDateRange } from '../shared/format'

// The Photos page's photos, under headings: a trip (its own photos and its dives'), a dive outside a trip, a day's
// photos on no dive or trip (date null: photos that don't say when they were taken), or the photos just added. A trip
// or dive also has sameDay: photos on no dive or trip taken the day of one of its dives, shown with its photos but
// marked as not on it
export type PhotoSection =
  | { kind: 'added', photos: Photo[] }
  | { kind: 'trip', trip: Trip, photos: Photo[], sameDay: Photo[] }
  | { kind: 'dive', dive: Dive, photos: Photo[], sameDay: Photo[] }
  | { kind: 'day', date: string | null, photos: Photo[] }

// All of a section's photos, in the order they show
export function sectionPhotos(section: PhotoSection): Photo[] {
  return 'sameDay' in section ? [...section.photos, ...section.sameDay] : section.photos
}

// The photos in sections, newest first: a trip by its last dive or newest photo (whichever is later), a dive by when it
// was, a day by its date. Photos keep their order within a section. A dive's photo has no trip_id of its own, so dives
// says which trip each dive is in. A trip or dive that isn't listed (ex. just deleted) counts as neither. A photo on
// neither, taken the day of a dive that has photos, goes with that dive's (in its trip's, if it's in one), apart
export function photoSections(photos: Photo[], trips: Trip[], dives: Dive[]): PhotoSection[] {

  const tripById = new Map(trips.map((trip) => [trip.id, trip]))
  const diveById = new Map(dives.map((dive) => [dive.id, dive]))

  // Where each photo goes: its trip, its dive, or (on neither) the day it was taken
  const placed = photos.map((photo) => {
    const dive = photo.dive_id ? diveById.get(photo.dive_id) : undefined
    const trip = tripById.get(photo.trip_id ?? dive?.trip_id ?? '')
    return { photo, dive, trip }
  })

  // The days of the dives with photos, and where those photos went (the first, if two dives share a day)
  const diveDays = new Map<string, { dive: Dive, trip: Trip | undefined }>()
  for (const { dive, trip } of placed) {
    if (dive && !diveDays.has(dive.dive_date)) diveDays.set(dive.dive_date, { dive, trip })
  }

  // In the order first seen, each with the date it sorts by
  const sections = new Map<string, { section: PhotoSection, when: string }>()

  for (const place of placed) {
    const { photo } = place
    const day = photo.taken_at?.slice(0, 10) ?? null

    // On neither: with the day's dive, if there is one
    const sameDay = !place.dive && !place.trip && day ? diveDays.get(day) : undefined
    const dive = place.dive ?? sameDay?.dive
    const trip = place.trip ?? sameDay?.trip

    const [key, make, when] = trip ? [`trip:${trip.id}`, (): PhotoSection => ({ kind: 'trip', trip, photos: [], sameDay: [] }), trip.last_dive ?? '']
      : dive ? [`dive:${dive.id}`, (): PhotoSection => ({ kind: 'dive', dive, photos: [], sameDay: [] }), `${dive.dive_date}T${dive.dive_time ?? ''}`]
      : [`day:${day}`, (): PhotoSection => ({ kind: 'day', date: day, photos: [] }), day ?? '']

    const entry = sections.get(key) ?? { section: make(), when }
    if (sameDay && 'sameDay' in entry.section) entry.section.sameDay.push(photo)
    else entry.section.photos.push(photo)

    // A trip's own photos can be after its last dive (ex. a day on land at the end). Not its dives' photos: a camera's
    // clock is often off, and the dive's date is the one to trust
    if (trip && photo.trip_id && day && day > entry.when) entry.when = day

    sections.set(key, entry)
  }

  // Newest first. Nothing to go by (ex. photos with no date) goes last
  return [...sections.values()]
    .sort((a, b) => (a.when === b.when ? 0 : a.when === '' ? 1 : b.when === '' ? -1 : a.when < b.when ? 1 : -1))
    .map(({ section }) => section)
}

// The sections, each a heading over a grid of its photos: a trip's name (linking to it) and dates, a dive's site
// (linking to it) and date, or a day. A trip's or dive's same-day photos come last in its grid. tile draws one photo;
// apart says why a same-day photo is marked (ex. "Not on this dive")
export default function PhotoSections({ sections, tile }: {
  sections: PhotoSection[]
  tile: (photo: Photo, apart?: string) => ReactNode
}): ReactElement {
  return (
    <div className="photo-sections">
      {sections.map((section) => (
        <section key={sectionKey(section)} className="photo-section">
          <h2 className="photo-section-head">{heading(section)}</h2>
          <div className="photo-grid photo-grid-large">
            {section.photos.map((photo) => tile(photo))}
            {'sameDay' in section && section.sameDay.map((photo) => tile(photo, section.kind === 'dive' ? 'Not on this dive' : 'Not in this trip'))}
          </div>
        </section>
      ))}
    </div>
  )
}

function sectionKey(section: PhotoSection): string {
  if (section.kind === 'added') return 'added'
  if (section.kind === 'trip') return `trip:${section.trip.id}`
  if (section.kind === 'dive') return `dive:${section.dive.id}`
  return `day:${section.date}`
}

function heading(section: PhotoSection): ReactNode {
  if (section.kind === 'added') return 'Just added'
  if (section.kind === 'trip') {
    const { trip } = section
    return (
      <>
        <Link to={`/trips/${trip.id}`}>{trip.name}</Link>
        {trip.first_dive && trip.last_dive && <span className="muted">{formatDateRange(trip.first_dive, trip.last_dive)}</span>}
      </>
    )
  }
  if (section.kind === 'dive') {
    const { dive } = section
    return (
      <>
        <Link to={`/dives/${dive.id}`}>{dive.site_name || dive.location || 'Untitled dive'}</Link>
        <span className="muted">{formatDate(dive.dive_date)}</span>
      </>
    )
  }
  return section.date ? formatDate(section.date) : 'No date'
}
