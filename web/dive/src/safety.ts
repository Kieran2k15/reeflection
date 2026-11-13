import type { Sample } from './api'
import type { Highlight } from './highlights'

// Safety stop is traditionally 15 feet, but depends on circumstances, and depth
// in reality may fluctuate significantly. So for the purposes of this, definition of
// a rec safety stop is about 3 minutes at 1 to 7 m at the end of the dive. It is required
// if the dive exceeds a depth of 11 meters
const STOP_SHALLOWEST_M = 1
const STOP_DEEPEST_M = 7
const STOP_NEEDED_BELOW_M = 11
const STOP_TARGET_S = 180
const STOP_MIN_S = 60

export type SafetyStop = {
  start: number   // seconds into the dive, first time at stop depth
  end: number     // last time at stop depth
  seconds: number // total time at stop depth. (This may not be equivalent to end - start)
  averageDepth: number  // average depth during the stop
}

// Returns true if any sample breached STOP_NEEDED_BELOW_M
export function safetyStopRequired(samples: Sample[]): boolean {
  return samples.some((sample) => sample.depth_m > STOP_NEEDED_BELOW_M)
}

// Returns a SafetyStop object if a safety stop was required
export function findSafetyStop(samples: Sample[]): SafetyStop | null {

  let stop: SafetyStop | null = null
  let previousSample: Sample | undefined
  let stopRequired = false

  // Iterate over the sample set
  for (const sample of samples) {

    if (sample.depth_m > STOP_NEEDED_BELOW_M) {

      // Diver passed the threshold, so a safety stop is required for 
      // // this dive at some point before the end
      stopRequired = true

      // Resets the stop clock if the diver drops below the threshold
      stop = null
    }

    if (atStopDepth(sample) && stopRequired) {

      // Diver is at stop depth AND a safety stop is required, so start tracking
      if (!stop) stop = { start: sample.t, end: sample.t, seconds: 0, averageDepth: 0 }

      // Count the time since the previous sample, if that was at stop depth too
      if (previousSample && atStopDepth(previousSample)) stop.seconds += sample.t - previousSample.t

      stop.end = sample.t
    }

    previousSample = sample
  }

  if (!stop) return null

  // Average depth of the samples at stop depth
  stop.averageDepth = findSafetyStopAverageDepth(stop, samples)

  return stop
}

function findSafetyStopAverageDepth(stop: SafetyStop, samples: Sample[]): number {
  const atStop = samples.filter((sample) => sample.t >= stop.start && sample.t <= stop.end && atStopDepth(sample))
  return atStop.reduce((sum, sample) => sum + sample.depth_m, 0) / atStop.length
}

// Returns true if the sample is within the defined safety stop range
function atStopDepth(sample: Sample): boolean {
  return sample.depth_m >= STOP_SHALLOWEST_M && sample.depth_m <= STOP_DEEPEST_M
}

// How the dive did on its safety stop. Only short and done have a stop to show
export type SafetyStopCheck =
  | { status: 'not-required' }              // never deeper than 11 m
  | { status: 'missed' }                    // needed one, under a minute at stop depth
  | { status: 'short'; stop: SafetyStop }   // under 3 minutes
  | { status: 'done'; stop: SafetyStop }

// Checks the safety stop against the rules above. Used by the dive page stat (SafetyStopStat)
export function checkSafetyStop(samples: Sample[]): SafetyStopCheck {

  if (!safetyStopRequired(samples)) return { status: 'not-required' }

  const stop = findSafetyStop(samples)
  if (!stop || stop.seconds < STOP_MIN_S) return { status: 'missed' }
  if (stop.seconds < STOP_TARGET_S) return { status: 'short', stop }

  return { status: 'done', stop }
}

// Creates the safety stop highlights for the chart
export function safetyStopHighlights(samples: Sample[]): Highlight[] {

  if (!safetyStopRequired(samples)) return []

  const stop = findSafetyStop(samples)

  if (!stop || stop.seconds < STOP_MIN_S) {
    return [{ level: 'critical', note: 'Missed safety stop' }]
  }

  if (stop.seconds < STOP_TARGET_S) {
    return [{ level: 'warn', start: stop.start, end: stop.end, note: 'Short safety stop' }]
  }

  return [{ level: 'ok', start: stop.start, end: stop.end, note: 'Safety stop' }]
}
