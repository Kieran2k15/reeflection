import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { deleteDives, listDives, updateDive, type Dive, type DiveChanges, type DiveIssue } from '../api'
import ConfirmDialog from '../components/ConfirmDialog'
import LatestDivePanel from '../components/LatestDivePanel'
import { formatDate, formatDepth, formatDuration, formatSource, formatTemp, formatTime } from '../format'
import InlineEdit from '../components/InlineEdit'
import IssueIcon from '../components/IssueIcon'
import { highlightNote, ISSUE_RANK, worstIssue } from '../highlights'

// The columns the table can be sorted by
type SortKey = 'site' | 'date' | 'time' | 'depth' | 'duration' | 'temp' | 'computer' | 'issues'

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
  date: { label: 'Date', value: (d) => d.start_time_local, firstDir: 'desc' },
  time: { label: 'Time', value: (d) => minutesPastMidnight(d.start_time_local), firstDir: 'asc' },
  depth: { label: 'Max depth', num: true, value: (d) => d.max_depth_m, firstDir: 'desc' },
  duration: { label: 'Duration', num: true, value: (d) => d.duration_seconds, firstDir: 'desc' },
  temp: { label: 'Min temp', num: true, value: (d) => d.min_temp_c, firstDir: 'asc' },
  computer: { label: 'Computer', value: (d) => formatSource(d.format), firstDir: 'asc' },
  // Worst issue first, dives without any last
  issues: { label: 'Issues', value: (d) => { const worst = worstIssue(d.issues); return worst ? ISSUE_RANK[worst.level] : null }, firstDir: 'desc' },
}

// Home page: every dive in a table, newest first
export default function DiveList({ readOnly = false }: { readOnly?: boolean }) {

  // Array of Dive type, stores retrieved dives
  // null = still loading
  const [dives, setDives] = useState<Dive[] | null>(null)

  const [error, setError] = useState('')
  const [deleteError, setDeleteError] = useState('')

  // The dive(s) waiting for delete confirmation (null = dialog closed), and whether the delete is running
  // Every checked dive, from the Delete button next to the heading
  const [toDelete, setToDelete] = useState<Dive[] | null>(null)
  const [deleting, setDeleting] = useState(false)

  // IDs of the checked dives. A Set, so checking/unchecking and "is this one checked" are quick
  // React only re-renders when state is a new object, so every change makes a new Set
  const [selected, setSelected] = useState<Set<string>>(new Set())

  // Which column the table is sorted by. Newest first to start with, the order the API sends
  const [sort, setSort] = useState<{ key: SortKey; dir: SortDir }>({ key: 'date', dir: 'desc' })

  useEffect(() => {
    listDives()
      .then(setDives)
      .catch((err) => setError(err.message))
  }, [])

  // Checkbox per row in table
  function toggleOne(id: string) {
    setSelected((current) => {
      const next = new Set(current)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }

  // Select all checkbox: check every dive, or uncheck them all if they're all checked already
  function toggleAll() {
    if (!dives) return
    setSelected(selected.size === dives.length ? new Set() : new Set(dives.map((d) => d.id)))
  }

  // Handle header click: sort/reorder based on key
  function sortBy(key: SortKey) {
    setSort((current) => current.key === key
      // Same key, just flip the direction
      ? { key, dir: current.dir === 'asc' ? 'desc' : 'asc' }
      // Different key, update what we're sorting with
      : { key, dir: SORT_COLUMNS[key].firstDir })
  }

  // Saves a site name or location typed into the table, then shows it in the row
  async function saveName(dive: Dive, changes: DiveChanges) {
    await updateDive(dive.id, changes)
    const trimmed = (value: string | undefined, before: string | null) => (value === undefined ? before : value.trim() || null)
    setDives((list) => list?.map((d) => d.id !== dive.id ? d : {
      ...d,
      site_name: trimmed(changes.site_name, d.site_name),
      location: trimmed(changes.location, d.location),
    }) ?? null)
  }

  // Confirmed in the dialog: delete, then remove the row(s) once the API has deleted the dive(s)
  async function confirmDelete() {

    if (!toDelete) return

    // Temporary state while call is being made
    setDeleting(true)

    setDeleteError('')

    const ids = toDelete.map((d) => d.id)

    try {

      // API call to to delete the dive(s). Same endpoint for one dive or many
      await deleteDives(ids)

      // Update the table
      setDives((diveList) => diveList?.filter((x) => !ids.includes(x.id)) ?? null)

      // Deleted dives can't stay checked
      setSelected((current) => {
        const next = new Set(current)
        ids.forEach((id) => next.delete(id))
        return next
      })

    } catch (err) {
      setDeleteError((err as Error).message)
    } finally {
      setDeleting(false)
      setToDelete(null)
    }
  }

  // CASE: Error loading
  if (error) {
    return <p className="error">Couldn't load dives: {error}</p>
  }

  // CASE: Loading dives, dives not set yet
  if (dives === null) {
    return <p className="muted">Loading dives...</p>
  }

  // CASE: Loaded but no dives available
  if (dives.length === 0) {
    return (
      <div className="empty">
        <p>No dives yet</p>
        {!readOnly && <Link className="button" to="/upload">Upload a dive log</Link>}
      </div>
    )
  }

  const allSelected = selected.size === dives.length
  const someSelected = selected.size > 0 && !allSelected

  // The rows in the chosen order
  const sortedDives = sortDives(dives, sort.key, sort.dir)

  return (
    <>
      { /* Page header */ }
      <div className="page-head page-head-row">
        
        { /* Page title */ }
        <h1>Dives</h1>

        {/* Deletion button to the right of the header, only appears when at least one dive is selected */}
        {selected.size > 0 && (
          <button
            className="button button-danger button-small"
            onClick={() => setToDelete(dives.filter((d) => selected.has(d.id)))}
          >
            Delete {selected.size}
          </button>
        )}
      </div>

      {deleteError && <p className="error">Couldn't delete: {deleteError}</p>}

      {/* Chart showing latest dive */}
      {/* If dives[0] changes, chart will reload */}
      <LatestDivePanel key={dives[0].id} />

      {/* Dive Table */}
      <div className="table-wrap">
        <table className="table">
          <thead>
            <tr>
              {/* Dive column headers */}
              {(Object.keys(SORT_COLUMNS) as SortKey[]).map((key) => {
                const active = sort.key === key
                return (
                  <th
                    key={key}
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
                )
              })}
              {/* Dive selection column, for deleting. Hidden for read-only sessions */}
              {!readOnly && (
                <th className="row-select">
                  <input
                    type="checkbox"
                    aria-label="Select all dives"
                    title="Select all"
                    checked={allSelected}
                    ref={(el) => { if (el) el.indeterminate = someSelected }}
                    onChange={toggleAll}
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
                    onSave={(value) => saveName(d, { location: value })}>
                    <Link to={`/dives/${d.id}`} className={d.location ? undefined : 'unnamed'}>{d.location ?? 'Unknown location'}</Link>
                  </InlineEdit>
                  {(d.site_name || !readOnly) && (
                    <div className="cell-sub">
                      <InlineEdit value={d.site_name} label="Edit site" placeholder="ex. Palancar Reef" readOnly={readOnly}
                        onSave={(value) => saveName(d, { site_name: value })}>
                        {d.site_name ?? <span className="unnamed">Add site name</span>}
                      </InlineEdit>
                    </div>
                  )}
                </td>
                <td>{formatDate(d.start_time_local)}</td>
                <td>{formatTime(d.start_time_local)}</td>
                <td className="num">{formatDepth(d.max_depth_m)}</td>
                <td className="num">{formatDuration(d.duration_seconds)}</td>
                <td className="num">{formatTemp(d.min_temp_c)}</td>
                <td className="muted">{formatSource(d.format)}</td>
                <IssuesCell issues={d.issues} />
                {!readOnly && (
                  <td className="row-select">
                    <input
                      type="checkbox"
                      aria-label={`Select dive on ${formatDate(d.start_time_local)} at ${formatTime(d.start_time_local)}`}
                      checked={selected.has(d.id)}
                      onChange={() => toggleOne(d.id)}
                    />
                  </td>
                )}
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {/* Confirmation dialogue for the deletion button */}
      <ConfirmDialog
        open={toDelete !== null}
        title={toDelete && toDelete.length > 1 ? `Delete ${toDelete.length} dives?` : 'Delete this dive?'}
        confirmLabel="Delete"
        danger
        busy={deleting}
        onConfirm={confirmDelete}
        onCancel={() => setToDelete(null)}
      >
        {toDelete && (
          <p>
            {/* One dive: its date, time and depth. Several: just the count is in the title */}
            {toDelete.length === 1 && (
              <>
                {formatDate(toDelete[0].start_time_local)} · {formatTime(toDelete[0].start_time_local)} · {formatDepth(toDelete[0].max_depth_m)}
                <br />
              </>
            )}
            <span className="muted">This can't be undone.</span>
          </p>
        )}
      </ConfirmDialog>
    </>
  )
}

// Minutes since midnight in the browser's time zone, e.g. 10:28 AM = 628. For sorting by time of day
function minutesPastMidnight(iso: string) {
  const t = new Date(iso)
  return t.getHours() * 60 + t.getMinutes()
}

// A sorted copy of dives
function sortDives(dives: Dive[], key: SortKey, dir: SortDir) {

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

// One badge per kind of issue, at that kind's worst level, worst first (ex. a red ascent, then a short stop).
// Hovering a badge gives its label
function IssuesCell({ issues = [] }: { issues?: DiveIssue[] }) {

  const worstByKind = new Map<DiveIssue['kind'], DiveIssue>()
  for (const issue of issues) {
    const seen = worstByKind.get(issue.kind)
    if (!seen || ISSUE_RANK[issue.level] > ISSUE_RANK[seen.level]) worstByKind.set(issue.kind, issue)
  }
  const badges = [...worstByKind.values()].sort((a, b) => ISSUE_RANK[b.level] - ISSUE_RANK[a.level])

  return (
    <td className="issues-cell">
      {badges.map((issue) => (
        <IssueIcon key={issue.kind} kind={issue.kind} level={issue.level} title={highlightNote(issue)} />
      ))}
    </td>
  )
}
