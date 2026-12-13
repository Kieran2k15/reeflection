// Display formatting for various purposes

// "Sep 24, 2026"
export function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' })
}

// A trip's dates, as short as the browser's language allows, ex. in English:
// "Sep 24, 2026" (one day), "Sep 24 – 25, 2026", "Sep 29 – Oct 2, 2026", "Dec 28, 2025 – Jan 3, 2026".
// locale: for tests, which can't rely on the machine's language
export function formatDateRange(first: string, last: string, locale?: string): string {
  const dates = new Intl.DateTimeFormat(locale, { year: 'numeric', month: 'short', day: 'numeric' })
  return dates.formatRange(new Date(first), new Date(last))
}

// "10:28 AM"
export function formatTime(iso: string) {
  return new Date(iso).toLocaleTimeString(undefined, { hour: 'numeric', minute: '2-digit' })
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
