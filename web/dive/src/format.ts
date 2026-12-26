// Display formatting for various purposes

// A date like "2026-09-24" as midnight in the browser's time zone. new Date() would read it as UTC
function localDate(date: string): Date {
  const [year, month, day] = date.split('-').map(Number)
  return new Date(year, month - 1, day)
}

// "Sep 24, 2026", from "2026-09-24"
export function formatDate(date: string) {
  return localDate(date).toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' })
}

// A trip's dates, as short as the browser's language allows, ex. in English:
// "Sep 24, 2026" (one day), "Sep 24 – 25, 2026", "Sep 29 – Oct 2, 2026", "Dec 28, 2025 – Jan 3, 2026".
// locale: for tests, which can't rely on the machine's language
export function formatDateRange(first: string, last: string, locale?: string): string {
  const dates = new Intl.DateTimeFormat(locale, { year: 'numeric', month: 'short', day: 'numeric' })
  return dates.formatRange(localDate(first), localDate(last))
}

// "10:28 AM", from "10:28:00"
export function formatTime(time: string) {
  const [hours, minutes] = time.split(':').map(Number)
  return new Date(2000, 0, 1, hours, minutes).toLocaleTimeString(undefined, { hour: 'numeric', minute: '2-digit' })
}

// A dive's time, ex. "10:28 AM", or "—" when none was logged (ex. a logbook page with only a date)
export function formatDiveTime(dive: { dive_time: string | null }): string {
  return dive.dive_time === null ? '—' : formatTime(dive.dive_time)
}

// A dive's date, then its time if it has one: "Dec 11, 2026 · 10:28 AM" or "Dec 11, 2026"
export function formatDiveWhen(dive: { dive_date: string, dive_time: string | null }): string {
  return dive.dive_time === null ? formatDate(dive.dive_date) : `${formatDate(dive.dive_date)} · ${formatTime(dive.dive_time)}`
}

// Newest first, like the API: by date, then time, a dive with no time last on its day
export function newestFirst(a: { dive_date: string, dive_time: string | null }, b: { dive_date: string, dive_time: string | null }): number {
  if (a.dive_date !== b.dive_date) return a.dive_date < b.dive_date ? 1 : -1
  if (a.dive_time === b.dive_time) return 0
  if (a.dive_time === null) return 1
  if (b.dive_time === null) return -1
  return a.dive_time < b.dive_time ? 1 : -1
}

// A dive's local start, ex. "2026-12-11T11:49:00", midnight when no time was logged. For sorting and time between dives
export function diveStart(dive: { dive_date: string, dive_time: string | null }): string {
  return `${dive.dive_date}T${dive.dive_time ?? '00:00:00'}`
}

// "57 min"
export function formatDuration(seconds: number) {
  return `${Math.round(seconds / 60)} min`
}

// "3 min 10 s"
export function formatMinSec(seconds: number): string {
  const s = Math.round(seconds)
  return `${Math.floor(s / 60)} min ${s % 60} s`
}

// "41.5 m"
export function formatDepth(meters: number) {
  return `${meters.toFixed(1)} m`
}

// "28 °C"
export function formatTemp(celsius: number | null | undefined) {
  return celsius == null ? 'Unknown' : `${Math.round(celsius)} °C`
}

// "1025 kg/m³"
export function formatDensity(kgPerCubicMetre: number) {
  return `${Math.round(kgPerCubicMetre)} kg/m³`
}

// The dive computer's water setting: "Salt", "Fresh", "EN13319" (the EU standard's in-between density),
// or the density itself for a custom setting ("Custom" if it's missing). "Unknown" when the log doesn't say
export function formatWaterType(waterType: string | null, density: number | null = null) {
  switch (waterType) {
    case 'salt':
      return 'Salt'
    case 'fresh':
      return 'Fresh'
    case 'en13319':
      return 'EN13319'
    case 'custom':
      return density === null ? 'Custom' : formatDensity(density)
    default:
      return 'Unknown'
  }
}

// "12 h 40 min"
export function formatHours(seconds: number) {
  const minutes = Math.round(seconds / 60)
  return `${Math.floor(minutes / 60)} h ${minutes % 60} min`
}

// The parts of a length of time, biggest first, ex. [[3, 'd'], [4, 'h'], [12, 'min']].
// Starts at the first part that isn't 0: [[2, 'h'], [10, 'min']], or [[45, 'min']].
// Minutes are 'min', since 'm' is metres everywhere else
export function durationParts(seconds: number): [number, string][] {

  // Round to the nearest minute
  const minutes = Math.round(seconds / 60)

  const days = Math.floor(minutes / (60 * 24))
  const remainderHours = Math.floor((minutes % (60 * 24)) / 60)
  const remainderMinutes = minutes % 60

  if (days > 0) {
    return [[days, 'd'], [remainderHours, 'h'], [remainderMinutes, 'min']]
  } else if (remainderHours > 0) {
    return [[remainderHours, 'h'], [remainderMinutes, 'min']]
  } else {
    return [[remainderMinutes, 'min']]
  }
}

// "45 min", "2 h 10 min", "3 d 4 h 12 min". parts keeps only the biggest ones, ex. 2 gives "3 d 4 h"
export function formatDays(seconds: number, parts = 3) {
  return durationParts(seconds).slice(0, parts).map(([count, unit]) => `${count} ${unit}`).join(' ')
}

// Split the username and return the first word
export function firstName(name: string) {
  return name.trim().split(/\s+/)[0] || name
}

export function initials(name: string): string {
  const words = name.trim().split(/\s+/).filter((word) => word.length > 0)
  return words.slice(0, 2).map((word) => word[0].toUpperCase()).join('') || '?'
}

// File format to something readable
export function formatSource(format: string) {
  switch (format) {
    case 'fit':
      return 'Garmin FIT'
    case 'uddf':
      return 'Shearwater UDDF'
    case 'manual':
      return 'Entered manually'
    case 'logbook':
      return 'Scanned logbook'
    default:
      return format.toUpperCase()
  }
}

const MONTH_NAMES = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']

// "2026-03" to "Mar", or "Mar 2026" with the year. Anything else comes back as it was
export function formatMonth(month: string, withYear = false) {
  const [year, number] = month.split('-')
  const name = MONTH_NAMES[Number(number) - 1]
  if (!name) return month
  return withYear ? `${name} ${year}` : name
}
