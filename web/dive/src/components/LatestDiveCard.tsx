import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { Area, AreaChart, ReferenceArea, ResponsiveContainer, XAxis, YAxis } from 'recharts'
import { getLatestDive, type Dive } from '../api'
import DiveSiteMap, { divePosition } from './DiveSiteMap'
import { diveHighlights } from '../highlights'
import { formatDate, formatDepth, formatDuration, formatTemp, formatTime } from '../format'

// A small look at the latest dive for the top of the dives list: where and when, a mini profile, a mini map
export default function LatestDiveCard({ mapsKey }: { mapsKey: string }) {

  // undefined = loading, null = no dives
  const [dive, setDive] = useState<Dive | null | undefined>(undefined)
  const [error, setError] = useState('')

  useEffect(() => {

    let ignore = false

    getLatestDive()
      .then((d) => { if (!ignore) setDive(d) })
      .catch((err) => { if (!ignore) setError(err.message) })

    return () => { ignore = true }
  }, [])

  if (error) {
    return <p className="error">Couldn't load your latest dive: {error}</p>
  }

  // Same height as the loaded card, so the list doesn't jump
  if (dive === undefined) {
    return <section className="panel latest-card"><p className="muted">Loading latest dive...</p></section>
  }

  if (dive === null) {
    return null
  }

  const path = `/dives/${dive.id}`
  const samples = dive.samples ?? []
  const showMap = mapsKey !== '' && divePosition(dive) !== null

  return (
    <section className="panel latest-card">

      <div className="latest-card-info">
        <p className="latest-card-label">Latest dive</p>
        <Link to={path} className={dive.location ? 'latest-card-title' : 'latest-card-title unnamed'}>{dive.location ?? 'Unknown location'}</Link>
        <p className="muted">
          {dive.site_name && `${dive.site_name} · `}{formatDate(dive.start_time_local)} · {formatTime(dive.start_time_local)}
        </p>
        <p className="muted">
          {formatDepth(dive.max_depth_m)} · {formatDuration(dive.duration_seconds)}{dive.min_temp_c != null && ` · ${formatTemp(dive.min_temp_c)}`}
        </p>
        <Link to={path} className="button button-small latest-card-open">Open dive</Link>
      </div>

      {/* The whole mini chart opens the dive too. None for a dive with no depth data, ex. one entered by hand */}
      {samples.length > 1 && (
        <Link to={path} className="latest-card-chart" aria-label="Open the latest dive">
          <MiniProfile dive={dive} />
        </Link>
      )}

      {showMap && <DiveSiteMap dives={[dive]} mapsKey={mapsKey} className="dive-map-mini" />}
    </section>
  )
}

// The dive profile with its highlights, and nothing else: no axes, tooltip or extra lines
function MiniProfile({ dive }: { dive: Dive }) {

  const points = (dive.samples ?? []).map((s) => ({ min: s.t / 60, depth: s.depth_m }))

  return (
    <div className="dive-profile-chart">
      <ResponsiveContainer width="100%" height={120}>
        <AreaChart data={points} margin={{ top: 4, right: 0, bottom: 4, left: 0 }}>
          <XAxis dataKey="min" type="number" domain={[0, 'dataMax']} hide />
          <YAxis reversed domain={[0, 'dataMax']} hide />
          {diveHighlights(dive).map((highlight, index) => (
            <ReferenceArea key={index} x1={highlight.start / 60} x2={highlight.end / 60} className={`highlight ${highlight.kind} ${highlight.level}`} />
          ))}
          <Area type="monotone" dataKey="depth" strokeWidth={2} dot={false} isAnimationActive={false} />
        </AreaChart>
      </ResponsiveContainer>
    </div>
  )
}
