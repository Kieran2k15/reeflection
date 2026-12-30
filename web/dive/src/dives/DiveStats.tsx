import type { Dive } from '../api'
import { formatDays, formatDensity, formatDepth, formatDuration, formatTemp, formatWaterType } from '../shared/format'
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
        <dt>Surface interval</dt>
        <dd>{dive.surface_interval_s === null ? 'Unknown' : formatDays(dive.surface_interval_s, 2)}</dd>
      </div>
      <div>
        <dt>Min temp</dt>
        <dd>{formatTemp(dive.min_temp_c)}</dd>
      </div>
      {showSafetyStop && samples.length > 1 && <SafetyStopStat dive={dive} />}
      <div>
        <dt>Water type</dt>
        {/* Hovering shows the density behind the setting, ex. Garmin's salt is 1025, Shearwater's 1030 */}
        <dd title={dive.water_density === null ? undefined : formatDensity(dive.water_density)}>
          {formatWaterType(dive.water_type, dive.water_density)}
        </dd>
      </div>
    </dl>
  )
}
