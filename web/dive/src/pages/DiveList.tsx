import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { deleteDives, listDives, type Dive } from '../api'
import ConfirmDialog from '../components/ConfirmDialog'
import LatestDivePanel from '../components/LatestDivePanel'
import { formatDate, formatDepth, formatDuration, formatSource, formatTemp, formatTime } from '../format'

// Home page: every dive in a table, newest first
export default function DiveList() {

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
        <Link className="button" to="/upload">Upload a dive log</Link>
      </div>
    )
  }

  const allSelected = selected.size === dives.length
  const someSelected = selected.size > 0 && !allSelected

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
              <th>Date</th>
              <th>Time</th>
              <th className="num">Max depth</th>
              <th className="num">Duration</th>
              <th className="num">Min temp</th>
              <th>Computer</th>
              {/* Dive selection column */}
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
            </tr>
          </thead>
          <tbody>
            {/* Dive content rows */}
            {dives.map((d) => (
              <tr key={d.id} className={selected.has(d.id) ? 'selected' : undefined}>
                {/* Link to individual dive page */}
                <td>
                  <Link to={`/dives/${d.id}`}>{formatDate(d.start_time)}</Link>
                </td>
                <td>{formatTime(d.start_time)}</td>
                <td className="num">{formatDepth(d.max_depth_m)}</td>
                <td className="num">{formatDuration(d.duration_seconds)}</td>
                <td className="num">{formatTemp(d.min_temp_c)}</td>
                <td className="muted">{formatSource(d.format)}</td>
                <td className="row-select">
                  <input
                    type="checkbox"
                    aria-label={`Select dive on ${formatDate(d.start_time)} at ${formatTime(d.start_time)}`}
                    checked={selected.has(d.id)}
                    onChange={() => toggleOne(d.id)}
                  />
                </td>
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
                {formatDate(toDelete[0].start_time)} · {formatTime(toDelete[0].start_time)} · {formatDepth(toDelete[0].max_depth_m)}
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
