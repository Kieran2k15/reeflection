// Display formatting for various purposes

// "Sep 24, 2026"
export function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' })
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

// "12 h 40 min"
export function formatHours(seconds: number) {
  const minutes = Math.round(seconds / 60)
  return `${Math.floor(minutes / 60)} h ${minutes % 60} min`
}

// The parts of a length of time, biggest first, ex. [[3, 'd'], [4, 'h'], [12, 'm']].
// Starts at the first part that isn't 0: [[2, 'h'], [10, 'm']], or [[45, 'm']]
export function durationParts(seconds: number): [number, string][] {

  // Round to the nearest minute
  const minutes = Math.round(seconds / 60)

  const days = Math.floor(minutes / (60 * 24))
  const remainderHours = Math.floor((minutes % (60 * 24)) / 60)
  const remainderMinutes = minutes % 60

  if (days > 0) {
    return [[days, 'd'], [remainderHours, 'h'], [remainderMinutes, 'm']]
  } else if (remainderHours > 0) {
    return [[remainderHours, 'h'], [remainderMinutes, 'm']]
  } else {
    return [[remainderMinutes, 'm']]
  }
}

// "45 m", "2 h 10 m", "3 d 4 h 12 m"
export function formatDays(seconds: number) {
  return durationParts(seconds).map(([count, unit]) => `${count} ${unit}`).join(' ')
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
    default:
      return format.toUpperCase()
  }
}
