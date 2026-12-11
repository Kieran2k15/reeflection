import { useEffect, useState, type ReactNode } from 'react'
import { Link } from 'react-router'
import { getSummary, type DiveRecord, type DiveSummary, type User } from '../api'
import { durationParts, formatDepth, formatDuration, formatHours, formatTemp } from '../format'
import StatIcon, { type StatIconName } from '../components/StatIcon'

// One tile: the number, what it is, its icon, and an optional line under it (ex. "38% of dives")
type Stat = {
  label: string
  icon: StatIconName
  value: ReactNode
  note?: string
}

// Totals and records across every dive, in sections. Dives excluded from stats don't count
export default function Stats({ user }: { user: User }) {

  // Worked out by the API. null = loading
  const [summary, setSummary] = useState<DiveSummary | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {

    // Set by the cleanup below when the page closes, so a slow answer doesn't update a page that's gone
    let ignore = false

    getSummary()
      .then((s) => { if (!ignore) setSummary(s) })
      .catch((err) => { if (!ignore) setError(err.message) })

    return () => { ignore = true }
  }, [])

  // CASE: Failed to fetch
  if (error) {
    return <p className="error">Couldn't load your stats: {error}</p>
  }

  // CASE: Still loading
  if (summary === null) {
    return <p className="muted">Loading stats...</p>
  }

  // CASE: No dives yet
  if (summary.total_dives === 0) {
    return (
      <div className="empty">
        <p>No dives yet</p>
        {!user.read_only && <Link className="button" to="/upload">Upload a dive log</Link>}
      </div>
    )
  }

  // "38%" of the total
  const percent = (count: number, total: number) => `${Math.round((count / total) * 100)}%`

  // "38% of dives"
  const share = (count: number) => `${percent(count, summary.total_dives)} of dives`

  // Add new stats here: each section lays out however many tiles it has
  const sections: { title: string; stats: Stat[] }[] = [
    {
      title: 'Totals',
      stats: [
        // Totals with a page of their own link to it, like the records link to their dives
        { label: 'dives', icon: 'logbook', value: <Link to="/dives">{summary.total_dives}</Link> },
        { label: 'in the last 12 months', icon: 'calendar', value: summary.total_year_dives },
        { label: 'time underwater', icon: 'clock', value: steppedDuration(summary.total_seconds) },
        { label: 'places', icon: 'globe', value: places(summary) },
        { label: summary.trips === 1 ? 'trip' : 'trips', icon: 'luggage', value: <Link to="/trips">{summary.trips}</Link> },
        { label: 'average max depth', icon: 'averageDepth', value: formatDepth(summary.average_max_depth_m) },
        { label: 'average dive duration', icon: 'clock', value: steppedDuration(summary.average_duration_s) },
      ],
    },
    {
      title: 'Safety',
      stats: [
        { label: 'clean dives, no warnings', icon: 'shield', value: summary.clean_dives, note: share(summary.clean_dives) },
        {
          label: 'safety stops', icon: 'safety_stop',
          value: summary.stop_needed_dives > 0
            ? (
                <span className="stat-rows">
                  <span>{percent(summary.missed_stop_dives, summary.stop_needed_dives)} <span className="stat-unit">missed</span></span>
                  <span>{percent(summary.short_stop_dives, summary.stop_needed_dives)} <span className="stat-unit">short</span></span>
                </span>
              )
            : 'None needed',
          note: summary.stop_needed_dives > 0 ? `of ${summary.stop_needed_dives} dives that needed one` : undefined,
        },
        { label: 'dives with fast ascents', icon: 'ascent', value: percent(summary.fast_ascent_dives, summary.total_dives), note: `${summary.fast_ascent_dives} ${summary.fast_ascent_dives === 1 ? 'dive' : 'dives'}` },
        { label: 'deco dives', icon: 'deco', value: summary.total_deco_dives, note: share(summary.total_deco_dives) },
      ],
    },
    {
      title: 'Kinds of dive',
      stats: [
        { label: 'longer than 20 minutes', icon: 'timer', value: summary.total_counted_dives, note: share(summary.total_counted_dives) },
        { label: 'deep dives (30 m or deeper)', icon: 'descent', value: summary.deep_dives_count, note: share(summary.deep_dives_count) },
        { label: 'water type', icon: 'water', value: waterSettings(summary) },
      ],
    },
    {
      title: 'Records',
      stats: [
        { label: 'deepest dive', icon: 'deepest', value: recordLink(summary.deepest, formatDepth) },
        { label: 'longest dive', icon: 'longest', value: recordLink(summary.longest, formatDuration) },
        { label: 'coldest and warmest dives', icon: 'thermometer', value: temperatureRange(summary) },
        { label: 'surface interval', icon: 'sun', value: surfaceIntervals(summary) },
      ],
    },
  ]

  return (
    <>
      <div className="page-head">
        <h1>Dive stats</h1>
      </div>

      <div className="stat-sections">
        {sections.map((section) => (
          <section key={section.title} className="stat-section">
            <h2>{section.title}</h2>
            <dl className="stat-grid">
              {section.stats.map((stat) => (
                <div key={stat.label} className="stat-tile">
                  <StatIcon name={stat.icon} />
                  <dt>{stat.label}</dt>
                  <dd>{stat.value}</dd>
                  {stat.note && <p className="stat-note">{stat.note}</p>}
                </div>
              ))}
            </dl>
          </section>
        ))}
      </div>
    </>
  )
}

// A record's value, linking to the dive that holds it. "Unknown" when no dive qualifies
function recordLink(record: DiveRecord | null, text: (value: number) => string): ReactNode {
  return record ? <Link to={`/dives/${record.dive_id}`}>{text(record.value)}</Link> : 'Unknown'
}

// A length of time with each part smaller than the one before, so "7 days" leads and "27 min" doesn't crowd the tile
function steppedDuration(seconds: number): ReactNode {
  return (
    <span className="stat-steps">
      {durationParts(seconds).map(([count, unit], i) => (
        <span key={unit} className={`stat-step-${i}`}>{count} <span className="stat-unit">{unit}</span></span>
      ))}
    </span>
  )
}

// "6 countries  11 regions". "Unknown" when no dive has a location
function places(summary: DiveSummary): ReactNode {

  if (summary.countries === 0) {
    return 'Unknown'
  }

  return (
    <span className="stat-parts">
      <span>{summary.countries} <span className="stat-unit">{summary.countries === 1 ? 'country' : 'countries'}</span></span>
      <span>{summary.regions} <span className="stat-unit">{summary.regions === 1 ? 'region' : 'regions'}</span></span>
    </span>
  )
}

// "12 salt  3 fresh", plus EN13319 only when some dives use it. "Unknown" when no dive has a setting (ex. Shearwater)
function waterSettings(summary: DiveSummary): ReactNode {

  const counts: [number, string][] = [[summary.salt_water_dives, 'salt'], [summary.fresh_water_dives, 'fresh']]
  if (summary.en13319_water_dives > 0) {
    counts.push([summary.en13319_water_dives, 'EN13319'])
  }

  if (counts.every(([count]) => count === 0)) {
    return 'Unknown'
  }

  return (
    <span className="stat-parts">
      {counts.map(([count, name]) => (
        <span key={name}>{count} <span className="stat-unit">{name}</span></span>
      ))}
    </span>
  )
}

// "45 min" under an hour, "2 h 10 min" under two days, "87 days" after
function formatInterval(seconds: number): string {
  if (seconds < 3600) return formatDuration(seconds)
  if (seconds < 2 * 24 * 3600) return formatHours(seconds)
  return `${Math.round(seconds / (24 * 3600))} days`
}

// Shortest and longest on their own lines, each linking to the dive after it.
// Both are there or neither is (no dive has an interval)
function surfaceIntervals(summary: DiveSummary): ReactNode {

  if (!summary.shortest_surface_interval || !summary.longest_surface_interval) {
    return 'Unknown'
  }

  return (
    <span className="stat-rows">
      <span>{recordLink(summary.shortest_surface_interval, formatInterval)} <span className="stat-unit">shortest</span></span>
      <span>{recordLink(summary.longest_surface_interval, formatInterval)} <span className="stat-unit">longest</span></span>
    </span>
  )
}

// Coldest in blue to warmest in red. Warmest is by each dive's coldest reading, which the sun can't heat up.
// Both are there or neither is (no dive has a temperature)
function temperatureRange(summary: DiveSummary): ReactNode {

  if (!summary.coldest || !summary.warmest) {
    return 'Unknown'
  }

  return (
    <>
      <Link className="temp-cold" to={`/dives/${summary.coldest.dive_id}`}>{formatTemp(summary.coldest.value)}</Link>
      {' to '}
      <Link className="temp-warm" to={`/dives/${summary.warmest.dive_id}`}>{formatTemp(summary.warmest.value)}</Link>
    </>
  )
}
