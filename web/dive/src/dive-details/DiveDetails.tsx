import type { ReactElement } from 'react'
import type { Dive } from '../api'
import DiveDetailsEditor from './DiveDetailsEditor'
import DivePositionEditor from '../dive-site/DivePositionEditor'

// The Details tab on a dive's page: things to add or correct by hand, that the dive computer didn't record.
// The details (computer, boat, visibility, weight, suit, ...), with the position beside them
export default function DiveDetails({ dive, mapsKey, nearby, onChange }: {
  dive: Dive
  mapsKey: string
  nearby: Dive | null // a dive close in time with a position, for "Same spot as"
  onChange: (dive: Dive) => void
}): ReactElement {
  return (
    <div className="dive-details">
      <section className="panel dive-details-main">
        <h2>Dive details</h2>
        <DiveDetailsEditor key={dive.id} dive={dive} onChange={onChange} />
      </section>

      {/* Beside the details, or under them on a phone */}
      <section className="panel dive-details-position">
        <h2>Dive site position</h2>
        <DivePositionEditor key={dive.id} dive={dive} mapsKey={mapsKey} nearby={nearby} onChange={onChange} />
      </section>
    </div>
  )
}
