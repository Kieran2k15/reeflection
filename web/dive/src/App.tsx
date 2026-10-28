import { useEffect, useState } from 'react'
import { API_URL, apiFetch } from './api'

// /auth/me contents
type User = {
  rktube_id: string
  email: string
  name: string
}

// GET /dive/dives content
type Dive = {
  id: string
  start_time: string // ISO 8601, UTC
  duration_seconds: number
  max_depth_m: number
  min_temp_c: number | null
  format: string
  filename: string
}

export default function App() {

  const [user, setUser] = useState<User | null | undefined>(undefined)
  const [dives, setDives] = useState<Dive[]>([])
  const [files, setFiles] = useState<File[]>([])

  // File upload response
  const [result, setResult] = useState('')

  // Dive load function, fetches from /dive/dives
  async function loadDives() {
    const res = await apiFetch('/dive/dives')
    if (res.ok) {
      setDives(await res.json())
    }
  }

  // On page load: check login status
  useEffect(() => {
    apiFetch('/auth/me')
      .then(async (res) => {
        if (res.ok) {

          // Load dives if logged in
          setUser(await res.json())
          loadDives()

        } else {
          setUser(null)
        }
      })
      .catch(() => setUser(null))
  }, [])

  // Upload dives to /dive/upload
  async function upload() {

    // curl -s -b "$COOKIE" https://api.rktube.io/dive/upload \
    // -F "files=@<filename>.fit" \
    // -F "files=@<filename>.uddf"

    // multipart/form-data request

    const form = new FormData()
    for (const f of files) {
      form.append('files', f)
    }

    setResult('Uploading...')

    try {
      const res = await apiFetch('/dive/upload', { method: 'POST', body: form })
      setResult(JSON.stringify(await res.json(), null, 2))
      loadDives()
    } catch (err) {
      setResult(`Upload failed: ${err}`)
    }
  }

  async function signOut() {
    await apiFetch('/auth/logout', { method: 'POST' })
    setUser(null)
    setDives([])
    setResult('')
  }

  if (user === undefined) {
    return <p>Loading...</p>
  }

  // Login button, kicks off Google auth flow
  if (user === null) {
    const login = `${API_URL}/auth/google/login?return_to=${encodeURIComponent(window.location.href)}`
    return <a href={login}>Sign in with Google</a>
  }

  return (
    <>
      <p>
        Signed in as {user.name} ({user.email}) <button onClick={signOut}>Sign out</button>
      </p>

      <h2>Upload</h2>

      <input
        type="file"
        multiple
        accept=".fit,.uddf"
        onChange={(e) => setFiles(Array.from(e.target.files ?? []))}
      />
      
      {/* File picker button to start upload */}
      <button onClick={upload} disabled={files.length === 0}>
        Upload
      </button>

      {result && <pre>{result}</pre>}

      <h2>Dives</h2>

      {dives.length === 0 && <p>No dives yet</p>}

      <ul>
        {dives.map((d) => (

          // Key is the dive ID
          <li key={d.id}>

            {/* The API's JSON for one dive, samples included, opened in a new tab */}
            <a href={`${API_URL}/dive/dives/${d.id}`} target="_blank">
              {new Date(d.start_time).toLocaleString()}
            </a>{' '}

            {/* Depth, duration (min), filename */}
            {d.max_depth_m} m, {Math.round(d.duration_seconds / 60)} min, {d.filename}
          </li>
        ))}
      </ul>
    </>
  )
}
