import type { ReactElement } from 'react'
import type { Dive } from '../api'
import DivePositionEditor from './DivePositionEditor'

// The Details tab on a dive's page: things to add or correct by hand, that the dive computer didn't record.
// One section each. More to come, ex. tanks, weights and wetsuit
export default function DiveDetails({ dive, mapsKey, nearby, onChange }: {
  dive: Dive
  mapsKey: string
  nearby: Dive | null // a dive close in time with a position, for "Same spot as"
  onChange: (dive: Dive) => void
}): ReactElement {
  return (
    <div className="dive-details">
      <section className="panel">
        <h2>Dive site position</h2>
        <DivePositionEditor key={dive.id} dive={dive} mapsKey={mapsKey} nearby={nearby} onChange={onChange} />
      </section>
    </div>
  )
}
