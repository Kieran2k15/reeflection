import { useState } from 'react'
import { Link } from 'react-router'
import { uploadFiles, type UploadResult } from '../api'
import { formatSource } from '../format'

export default function Upload() {

  const [files, setFiles] = useState<File[]>([])
  const [results, setResults] = useState<UploadResult[] | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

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
      {/* Page Header */}
      <div className="page-head">
        <h1>Upload</h1>
        <p className="muted">
          Garmin <code>.fit</code> logs and Shearwater <code>.uddf</code> files are currently supported.
        </p>
      </div>

      {/* Upload Pane */}
      <form className="panel upload-form" onSubmit={handleSubmit}>
        <input
          id="files"
          type="file"
          multiple
          accept=".fit,.uddf"
          onChange={(e) => setFiles(Array.from(e.target.files ?? []))}
        />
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
