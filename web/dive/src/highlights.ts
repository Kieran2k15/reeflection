import type { Sample } from './api'
import { safetyStopHighlights } from './safety'
import { ascentAlertHighlights } from './ascent'

// A stretch of the dive to highlight out on the chart
export type Highlight = {
  level: 'ok' | 'warn' | 'critical'
  note: string
  start?: number // seconds
  end?: number // seconds
}

// Set of highlights for a chart
export function diveHighlights(samples: Sample[]): Highlight[] {
  return [...safetyStopHighlights(samples), ...ascentAlertHighlights(samples)]
}
