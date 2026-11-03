import type { ReactElement } from 'react'
import type { Sample } from '../api'
import { formatMinSec } from '../format'
import { checkSafetyStop } from '../safety'

export default function SafetyStopStat({ samples }: { samples: Sample[] }): ReactElement {

  const check = checkSafetyStop(samples)

  let value: string
  switch (check.status) {
    case 'not-required': value = 'Not required'; break
    case 'missed': value = 'Missed'; break
    case 'short': value = `Short, ${formatMinSec(check.stop.seconds)}`; break
    case 'done': value = formatMinSec(check.stop.seconds); break
  }

  const isWarning = check.status === 'missed' || check.status === 'short'

  return (
    <div>
      <dt>Safety stop</dt>
      <dd className={isWarning ? 'warn-text' : undefined}>{value}</dd>
    </div>
  )
}
