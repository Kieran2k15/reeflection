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
