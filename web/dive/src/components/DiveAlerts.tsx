import type { ReactElement } from 'react'
import type { Highlight } from '../highlights'
import FlagIcon from './FlagIcon'

// Alerts under the dive chart: only the highlights that are a problem (minor, warnings and critical), each with its icon.
// Fine ones (e.g. a safety stop that was long enough) only show as a band on the chart and in its hover tooltip
export default function DiveAlerts({ highlights }: { highlights: Highlight[] }): ReactElement | null {

  // Each kind of alert once, even if it happened several times (the chart shows a band for each one)
  const alerts = highlights
    .flatMap((highlight) => (highlight.level === 'ok' ? [] : [{ ...highlight, level: highlight.level }]))
    .filter((highlight, index, all) => all.findIndex((other) => other.note === highlight.note) === index)
  if (alerts.length === 0) return null

  // Split the alerts into columns if necessary (at most this many, fewer when narrow: see .dive-alerts)
  const columns = alerts.length <= 2 ? 1 : alerts.length <= 4 ? 2 : 3

  return (
    <section className="dive-alerts-section" aria-labelledby="dive-alerts-label">
      <p id="dive-alerts-label" className="dive-alerts-label">Flags</p>
      <ul className={`dive-alerts cols-${columns}`}>
        {alerts.map((alert, index) => (
          <li key={index} className={`${alert.kind} ${alert.level}`}>
            <FlagIcon kind={alert.kind} level={alert.level} />
            {alert.note}
          </li>
        ))}
      </ul>
    </section>
  )
}
