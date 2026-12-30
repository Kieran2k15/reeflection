import { Children, Fragment, useState, type ReactElement, type ReactNode } from 'react'
import { Link, useLocation } from 'react-router'
import { type Dive, type DiveChanges, type DiveFlag } from '../api'
import { diveStart, formatDate, formatDepth, formatDiveTime, formatDuration, formatTemp, formatTime } from '../shared/format'
import InlineEdit from '../shared/InlineEdit'
import FlagIcon from './FlagIcon'
import { divePosition } from '../dive-site/DiveSiteMap'
import NotesButton from './NotesButton'
import SourceIcon from './SourceIcon'
import { highlightNote, FLAG_RANK, worstFlag } from './highlights'

// The columns the table can be sorted by
type SortKey = 'site' | 'date' | 'time' | 'depth' | 'duration' | 'temp' | 'flags'

// Ascending or descending direction
type SortDir = 'asc' | 'desc'

// For each sortable column: its header text, the value it sorts by, and which way the first click sorts.
// value returns null for "unknown" (e.g. no temperature in the file); those always go last
const SORT_COLUMNS: Record<SortKey, {
  label: string
  num?: boolean // right-aligned number column
  value: (d: Dive) => number | string | null
  firstDir: SortDir
}> = {
  // By location, then site name. Dives without a location go last
  site: { label: 'Location', value: (d) => d.location ? `${d.location} ${d.site_name ?? ''}`.toLowerCase() : null, firstDir: 'asc' },
  date: { label: 'Date', value: (d) => diveStart(d), firstDir: 'desc' },
  time: { label: 'Time', value: (d) => d.dive_time, firstDir: 'asc' },
  depth: { label: 'Max depth', num: true, value: (d) => d.max_depth_m, firstDir: 'desc' },
  duration: { label: 'Duration', num: true, value: (d) => d.duration_seconds, firstDir: 'desc' },
  temp: { label: 'Min temp', num: true, value: (d) => d.min_temp_c, firstDir: 'asc' },
  // Worst flag first, dives without any last
  flags: { label: 'Flags', value: (d) => { const worst = worstFlag(d.flags); return worst ? FLAG_RANK[worst.level] : null }, firstDir: 'desc' },
}

// The dives table, shared by the Dives page and a trip's page: sortable columns, names editable in place,
// and a checkbox per row (the page decides what to do with the checked dives)
export default function DiveTable({ dives, selected, readOnly, onToggleOne, onToggleAll, onSaveName, tripNames }: {
  dives: Dive[]
  selected: Set<string>
  readOnly: boolean
  onToggleOne: (id: string) => void
  onToggleAll: () => void
  onSaveName: (dive: Dive, changes: DiveChanges) => Promise<void>
  tripNames?: Map<string, string> // By trip ID, to link each dive's trip under its site. Left out on a trip's own page
}): ReactElement {

  // The page the table is on, passed to each dive's page so its back link returns here (ex. a trip)
  const { pathname } = useLocation()

  // Which column the table is sorted by. Newest first to start with, the order the API sends
  const [sort, setSort] = useState<{ key: SortKey; dir: SortDir }>({ key: 'date', dir: 'desc' })

  // Handle header click: sort/reorder based on key
  function sortBy(key: SortKey): void {
    setSort((current) => current.key === key
      // Same key, just flip the direction
      ? { key, dir: current.dir === 'asc' ? 'desc' : 'asc' }
      // Different key, update what we're sorting with
      : { key, dir: SORT_COLUMNS[key].firstDir })
  }

  const allSelected = selected.size === dives.length
  const someSelected = selected.size > 0 && !allSelected

  // The rows in the chosen order
  const sortedDives = sortDives(dives, sort.key, sort.dir)

  return (
    <div className="table-wrap">
      <table className="table">
        <thead>
          <tr>
            {/* Dive column headers, and the icons column after Location */}
            {(Object.keys(SORT_COLUMNS) as SortKey[]).map((key) => {
              const active = sort.key === key
              return (
                <Fragment key={key}>
                  <th
                    className={SORT_COLUMNS[key].num ? 'num' : undefined}
                    // Tells screen readers which column is sorted, and which way
                    aria-sort={active ? (sort.dir === 'asc' ? 'ascending' : 'descending') : undefined}
                  >
                    <button className="sort-button" onClick={() => sortBy(key)}>
                      {SORT_COLUMNS[key].label}
                      {/* Always there (empty when not sorted), so the header text doesn't shift when it appears */}
                      <span className="sort-arrow" aria-hidden="true">{active ? (sort.dir === 'asc' ? '↑' : '↓') : ''}</span>
                    </button>
                  </th>
                  {key === 'site' && <th className="info-cell"><span className="sr-only">Source, position, photos and notes</span></th>}
                </Fragment>
              )
            })}
            {/* Dive selection column, for deleting or adding to a trip. Hidden for read-only sessions */}
            {!readOnly && (
              <th className="row-select">
                <input
                  type="checkbox"
                  aria-label="Select all dives"
                  title="Select all"
                  checked={allSelected}
                  ref={(el) => { if (el) el.indeterminate = someSelected }}
                  onChange={onToggleAll}
                />
              </th>
            )}
          </tr>
        </thead>
        <tbody>
          {/* Dive content rows */}
          {sortedDives.map((d) => (
            <tr key={d.id} className={selected.has(d.id) ? 'selected' : undefined}>
              {/* Link to individual dive page: where it was, with the site's name under it. Both editable in place */}
              <td className="site-cell">
                <InlineEdit value={d.location} label="Edit location" placeholder="ex. Cozumel, Mexico" readOnly={readOnly}
                  onSave={(value) => onSaveName(d, { location: value })}>
                  <Link to={`/dives/${d.id}`} state={{ from: pathname }} className={d.location ? undefined : 'unnamed'}>{d.location ?? 'Unknown location'}</Link>
                </InlineEdit>
                {(d.site_name || !readOnly) && (
                  <div className="cell-sub">
                    <InlineEdit value={d.site_name} label="Edit site" placeholder="ex. Palancar Reef" readOnly={readOnly}
                      onSave={(value) => onSaveName(d, { site_name: value })}>
                      {d.site_name ?? <span className="unnamed">Add site name</span>}
                    </InlineEdit>
                  </div>
                )}
                {d.trip_id && tripNames?.has(d.trip_id) && (
                  <div className="cell-sub">
                    <Link to={`/trips/${d.trip_id}`}>{tripNames.get(d.trip_id)}</Link>
                  </div>
                )}
              </td>

              {/* Where it came from, then whether it has a position, photos and notes */}
              <td className="info-cell">
                <InfoIcons>
                  <SourceIcon format={d.format} />
                  {divePosition(d) && <GpsIcon />}
                  {d.photo_count ? <PhotosIcon count={d.photo_count} /> : null}
                  {d.dive_notes && <NotesButton notes={d.dive_notes} />}
                </InfoIcons>
              </td>

              <td>{formatDate(d.dive_date)}</td>
              <td>{formatDiveTime(d)}</td>
              <td className="num">{formatDepth(d.max_depth_m)}</td>
              <td className="num">{formatDuration(d.duration_seconds)}</td>
              <td className="num">{formatTemp(d.min_temp_c)}</td>
              <FlagsCell flags={d.flags} />
              {!readOnly && (
                <td className="row-select">
                  <input
                    type="checkbox"
                    aria-label={`Select dive on ${formatDate(d.dive_date)}${d.dive_time === null ? '' : ` at ${formatTime(d.dive_time)}`}`}
                    checked={selected.has(d.id)}
                    onChange={() => onToggleOne(d.id)}
                  />
                </td>
              )}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

// A sorted copy of dives
function sortDives(dives: Dive[], key: SortKey, dir: SortDir): Dive[] {

  const value = SORT_COLUMNS[key].value

  return [...dives].sort((a, b) => {

    const va = value(a)
    const vb = value(b)

    if (va === null || vb === null) {
      return va === vb ? 0 : va === null ? 1 : -1
    }

    const order = va < vb ? -1 : va > vb ? 1 : 0
    
    return dir === 'asc' ? order : -order
  })
}

// One badge per kind of flag, at that kind's worst level, worst first (ex. a red ascent, then a short stop).
// Hovering a badge gives its label
function FlagsCell({ flags = [] }: { flags?: DiveFlag[] }): ReactElement {

  const worstByKind = new Map<DiveFlag['kind'], DiveFlag>()
  for (const flag of flags) {
    const seen = worstByKind.get(flag.kind)
    if (!seen || FLAG_RANK[flag.level] > FLAG_RANK[seen.level]) worstByKind.set(flag.kind, flag)
  }
  const badges = [...worstByKind.values()].sort((a, b) => FLAG_RANK[b.level] - FLAG_RANK[a.level])

  return (
    <td className="flags-cell">
      {badges.map((flag) => (
        <FlagIcon key={flag.kind} kind={flag.kind} level={flag.level} title={highlightNote(flag)} />
      ))}
    </td>
  )
}

// A dive's icons in a row, or two rows of two when there are more than three, so the column stays narrow
function InfoIcons({ children }: { children: ReactNode }): ReactElement {
  const shown = Children.toArray(children).length // the ones left out (false) don't count
  return <span className={shown > 3 ? 'info-icons info-icons-stacked' : 'info-icons'}>{children}</span>
}

// A small camera for a dive with photos, saying how many
function PhotosIcon({ count }: { count: number }): ReactElement {
  const label = count === 1 ? '1 photo' : `${count} photos`
  return (
    <span className="gps-icon" role="img" aria-label={label} title={label}>
      {/* Camera, from Lucide's camera icon (ISC licence) */}
      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d="M14.5 4h-5L7 7H4a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2V9a2 2 0 0 0-2-2h-3l-2.5-3z" />
        <circle cx="12" cy="13" r="3" />
      </svg>
    </span>
  )
}

// A small pin for a dive with a position: the dive computer's GPS, or one set by the diver
function GpsIcon(): ReactElement {
  return (
    <span className="gps-icon" role="img" aria-label="Has a position" title="Has a position">
      {/* Map pin, from Lucide's map-pin icon (ISC licence) */}
      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d="M20 10c0 4.993-5.539 10.193-7.399 11.799a1 1 0 0 1-1.202 0C9.539 20.193 4 14.993 4 10a8 8 0 0 1 16 0" />
        <circle cx="12" cy="10" r="3" />
      </svg>
    </span>
  )
}
