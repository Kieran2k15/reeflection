import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { deleteDive, listDives, type Dive } from '../api'
import ConfirmDialog from '../components/ConfirmDialog'
import { formatDate, formatDepth, formatDuration, formatSource, formatTemp, formatTime } from '../format'

// Home page: every dive in a table, newest first
export default function DiveList() {

  // Array of Dive type, stores retrieved dives
  // null = still loading
  const [dives, setDives] = useState<Dive[] | null>(null)

  const [error, setError] = useState('')
  const [deleteError, setDeleteError] = useState('')

  // The dive waiting for delete confirmation (null = dialog closed), and whether the delete is running
  const [toDelete, setToDelete] = useState<Dive | null>(null)
  const [deleting, setDeleting] = useState(false)

  useEffect(() => {
    listDives()
      .then(setDives)
      .catch((err) => setError(err.message))
  }, [])

  // Confirmed in the dialog: delete, then remove the row once the API has deleted the dive
  async function confirmDelete() {

    if (!toDelete) return

    // Temporary state while call is being made
    setDeleting(true)
    
    setDeleteError('')

    try {

      // API call to to delete the dive
      await deleteDive(toDelete.id)

      // Update the table
      setDives((diveList) => diveList?.filter((x) => x.id !== toDelete.id) ?? null)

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

  return (
    <>
      <div className="page-head">
        <h1>Dives</h1>
      </div>

      {deleteError && <p className="error">Couldn't delete the dive: {deleteError}</p>}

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
              <th aria-label="Delete">Delete</th>
            </tr>
          </thead>
          <tbody>
            {/* Dive content rows */}
            {dives.map((d) => (
              <tr key={d.id}>
                {/* Link to individual dive page */}
                <td>
                  <Link to={`/dives/${d.id}`}>{formatDate(d.start_time)}</Link>
                </td>
                <td>{formatTime(d.start_time)}</td>
                <td className="num">{formatDepth(d.max_depth_m)}</td>
                <td className="num">{formatDuration(d.duration_seconds)}</td>
                <td className="num">{formatTemp(d.min_temp_c)}</td>
                <td className="muted">{formatSource(d.format)}</td>
                <td className="row-action">
                  <button className="delete-button" onClick={() => setToDelete(d)} aria-label="Delete dive" title="Delete dive">×</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {/* Confirmation dialogue for the deletion button */}
      <ConfirmDialog
        open={toDelete !== null}
        title="Delete this dive?"
        confirmLabel="Delete"
        danger
        busy={deleting}
        onConfirm={confirmDelete}
        onCancel={() => setToDelete(null)}
      >
        {toDelete && (
          <p>
            {formatDate(toDelete.start_time)} · {formatTime(toDelete.start_time)} · {formatDepth(toDelete.max_depth_m)}
            <br />
            <span className="muted">This can't be undone.</span>
          </p>
        )}
      </ConfirmDialog>
    </>
  )
}
