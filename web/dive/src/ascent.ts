import type { Sample } from './api'
import type { Highlight } from './highlights'

// Recommended safe ascent rates are 9m/min maximum under normal circumstances,
// anything over 18m/min is considered critical.
const ASCENT_RATE_LOW_THRESHOLD_M = 9
const ASCENT_RATE_HIGH_THRESHOLD_M = 18

// Ascent rate is calculated over the last 15 seconds
const ASCENT_WINDOW_S = 15

// Anti-jitter threshold for ascent rate
const ASCENT_MIN_SPAN_S = 10

export type AscentAlert = {
  start: number   // start time of the alert
  end: number     // end time of the alert
  max: number     // maximum recorded ascent rate in meters per minute
}

// Finds any ascent alerts from the same list
export function findAscentAlerts(samples: Sample[]): AscentAlert[] | null {

  const alerts: AscentAlert[] = []

  // The alert being built while the ascent is too fast. null when it isn't
  let currentAlert: AscentAlert | null = null

  // Dequeue. Samples in the last 15 seconds.
  const recentSamples: Sample[] = []

  // Iterate over the sample set, track depth changes over time, flag safety issues
  for (const currentSample of samples) {

    // Drop samples that can never be the deepest again
    while (recentSamples.length > 0 && recentSamples[recentSamples.length - 1].depth_m <= currentSample.depth_m) {
      recentSamples.pop()
    }

    // Push the current sample
    recentSamples.push(currentSample)

    // Drop samples older than the window
    while (currentSample.t - recentSamples[0].t > ASCENT_WINDOW_S) {
      recentSamples.shift()
    }

    // Calculate the ascent rate over the time window
    const deepestSample = recentSamples[0]
    const rise = deepestSample.depth_m - currentSample.depth_m
    const seconds = Math.max(currentSample.t - deepestSample.t, ASCENT_MIN_SPAN_S)

    // Measured in meters per minute
    const ascentRate = Math.round(rise / (seconds / 60) * 10) / 10

    if (ascentRate > ASCENT_RATE_LOW_THRESHOLD_M) {

      // Detected a too fast ascent: start an alert from where this climb began, or carry on the current one
      const previousAlert = alerts[alerts.length - 1]

      if (!currentAlert && previousAlert && deepestSample.t <= previousAlert.end) currentAlert = previousAlert

      if (!currentAlert) {
        currentAlert = { start: deepestSample.t, end: currentSample.t, max: ascentRate }
        alerts.push(currentAlert)
      }

      currentAlert.end = currentSample.t
      currentAlert.max = Math.max(currentAlert.max, ascentRate)

    } else {
      
      // Back to normal
      currentAlert = null
    }
  }

  if (alerts.length === 0) return null

  return alerts
}

// Creates the ascent rate alert highlights for the chart
export function ascentAlertHighlights(samples: Sample[]): Highlight[] {

  const highlights: Highlight[] = []

  const alerts = findAscentAlerts(samples)

  if (!alerts) { return [] }

  for (const alert of alerts) {

    const level = alert.max > ASCENT_RATE_HIGH_THRESHOLD_M ? 'critical' : 'warn'

    const note = level === 'critical' ? 'Critical ascent rate' : 'Fast ascent'
    
    highlights.push({ level: level, start: alert.start, end: alert.end, note: note })
  }

  return highlights
}
