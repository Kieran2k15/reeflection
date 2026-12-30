import { useState } from 'react'
import { Link } from 'react-router'
import { uploadFiles, type UploadResult } from '../api'
import { formatSource } from '../shared/format'

// The Upload files tab of the Upload dives page: drop or pick dive computer files, then what happened to each
export default function UploadForm() {

  const [files, setFiles] = useState<File[]>([])
  const [results, setResults] = useState<UploadResult[] | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  // A file is being dragged over the drop zone
  const [dragging, setDragging] = useState(false)

  async function handleSubmit(e: React.FormEvent) {

    // Stops the browser doing a normal form submit (page reload)
    e.preventDefault()

    setBusy(true)
    setError('')

    try {
      setResults(await uploadFiles(files))
    } catch (err) {
      setError((err as Error).message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <p className="muted upload-note">
        Garmin <code>.fit</code> logs and Shearwater <code>.uddf</code> files are currently supported.
      </p>

      {/* Upload Pane */}
      <form className="panel upload-form" onSubmit={handleSubmit}>
        {/* Drag and drop file picker */}
        <label
          className={dragging ? 'drop-zone dragging' : 'drop-zone'}
          onDragOver={(e) => {
            e.preventDefault() // without this the browser opens the file instead
            setDragging(true)
          }}
          onDragLeave={() => setDragging(false)}
          onDrop={(e) => {
            e.preventDefault()
            setDragging(false)
            setFiles(Array.from(e.dataTransfer.files))
          }}
        >
          <input
            id="files"
            type="file"
            multiple
            accept=".fit,.uddf"
            onChange={(e) => setFiles(Array.from(e.target.files ?? []))}
          />
          <strong>Drop dive logs here</strong>
          <span className="muted">or click to choose files</span>
          {files.length > 0 && <span className="drop-zone-files">{fileSummary(files)}</span>}
        </label>

        {/* Upload button */}
        <button className="button" type="submit" disabled={files.length === 0 || busy}>
          {busy ? 'Uploading...' : 'Upload'}
        </button>
      </form>

      {error && <p className="error">Upload failed: {error}</p>}

      {/* Results table, is displayed after upload attempt */}
      {results && (
        <>
          <div className="table-wrap">
            <table className="table">
              {/* Column headers */}
              <thead>
                <tr>
                  <th>File</th>
                  <th>Computer</th>
                  <th>Result</th>
                  <th className="num">Dives</th>
                </tr>
              </thead>
              {/* Results table */}
              <tbody>
                {results.map((r, i) => (
                  <tr key={i}>
                    <td>{r.filename}</td>
                    <td className="muted">{r.format === 'unknown' ? 'Unknown' : formatSource(r.format)}</td>
                    <td>
                      {/* Possible results: status-stored / status-duplicate / status-rejected */}
                      <span className={`status status-${r.status}`}>{r.status}</span>
                      {r.error && <span className="muted"> {r.error}</span>}
                    </td>
                    <td className="num">{r.dives}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {/* Link back to main page */}
          <p className="footnote"><Link to="/dives">View your dives</Link></p>
        </>
      )}
    </>
  )
}

function fileSummary(files: File[]): string {
  const names = files.slice(0, 3).map((f) => f.name).join(', ')
  return files.length > 3 ? `${names} and ${files.length - 3} more` : names
}
