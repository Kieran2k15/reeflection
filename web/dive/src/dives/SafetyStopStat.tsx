import type { ReactElement } from 'react'
import type { Dive } from '../api'

// Safety stop line in the dive stats, from the API's safety stop highlight
export default function SafetyStopStat({ dive }: { dive: Dive }): ReactElement {

  // No highlight: the dive didn't need a stop
  const stop = dive.highlights?.find((highlight) => highlight.kind === 'safety_stop')

  let value = 'Not needed'
  let colour: string | undefined

  // Coloured like the alerts under the chart: green when done, grey when short, amber when missed
  if (stop?.level === 'ok') { value = 'Done'; colour = 'ok-text' }
  if (stop?.level === 'minor') { value = 'Short'; colour = 'muted' }
  if (stop?.level === 'warn') { value = 'Missed'; colour = 'warn-text' }

  return (
    <div>
      <dt>Safety stop</dt>
      <dd className={colour}>{value}</dd>
    </div>
  )
}
