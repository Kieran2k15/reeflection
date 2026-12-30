import { useState } from 'react'
import type { DiveEvent, DiveHighlight, Sample } from '../api'
import { diveEvents, diveHighlights } from '../dives/highlights'
import { formatDepth, formatDuration } from '../shared/format'
import DiveProfileChart, { MetricChips, type Metric } from '../dives/DiveProfileChart'
import example from '../assets/landing-dive.json'

// A fake dive for the landing page
// No API call or sign-in since it's a saved file.
type Example = {
  site: string
  max_depth_m: number
  duration_seconds: number
  samples: Sample[]
  highlights: DiveHighlight[]
  events: DiveEvent[]
}

const dive = example as Example

export default function LandingDive() {

  // Only show tank pressure (and dive profile) to begin with, other charts are turned off
  const [metrics, setMetrics] = useState<Metric[]>(['pressure'])

  return (
    <figure className="panel landing-dive">
      <figcaption>
        <p className="latest-card-title">{dive.site}</p>
        <p className="muted">{formatDepth(dive.max_depth_m)} · {formatDuration(dive.duration_seconds)}</p>
      </figcaption>
      <MetricChips samples={dive.samples} metrics={metrics} onChange={setMetrics} />
      <DiveProfileChart samples={dive.samples} highlights={diveHighlights(dive)} events={diveEvents(dive)} metrics={metrics} />
    </figure>
  )
}
