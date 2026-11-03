import type { Dive } from '../api'
import { formatDepth, formatDuration, formatTemp } from '../format'
import SafetyStopStat from './SafetyStopStat'

// Small block that displays basic dive information for a particular dive.
// Currently used by the dive page and the Summary page "Latest dive" panel

export default function DiveStats({ dive, showSafetyStop = false }: { dive: Dive; showSafetyStop?: boolean }) {

  const samples = dive.samples ?? []

  // Compute the average depth for this dive (sum of depths / number of samples)
  const avgDepth = samples.length > 0 ? samples.reduce((sum, s) => sum + s.depth_m, 0) / samples.length : null

  return (
    <dl className="stats">
      <div>
        <dt>Max depth</dt>
        <dd>{formatDepth(dive.max_depth_m)}</dd>
      </div>
      <div>
        <dt>Average depth</dt>
        <dd>{avgDepth === null ? 'Unknown' : formatDepth(avgDepth)}</dd>
      </div>
      <div>
        <dt>Duration</dt>
        <dd>{formatDuration(dive.duration_seconds)}</dd>
      </div>
      <div>
        <dt>Min temp</dt>
        <dd>{formatTemp(dive.min_temp_c)}</dd>
      </div>
      {showSafetyStop && samples.length > 1 && <SafetyStopStat samples={samples} />}
    </dl>
  )
}
