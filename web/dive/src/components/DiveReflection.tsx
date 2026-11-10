import { useEffect, useState, type ReactElement } from 'react'
import { createReflection, getReflection, type Reflection } from '../api'
import AiIcon from './AiIcon'

// Claude's short write-up of a dive (api/internal/dive/reflection.go).
// Shows the saved one, or a button to ask for one. Read-only sessions (the demo) only see saved ones
export default function DiveReflection({ diveId, readOnly }: { diveId: string, readOnly: boolean }): ReactElement | null {

  // undefined = loading, null = none saved yet
  const [reflection, setReflection] = useState<Reflection | null | undefined>(undefined)
  const [generating, setGenerating] = useState(false)
  const [error, setError] = useState('')

  // Load the saved reflection whenever the dive changes
  useEffect(() => {
    setReflection(undefined)
    setError('')

    // Stops a slow answer for an old dive from overwriting the newer one
    let ignore = false

    getReflection(diveId)
      .then((saved) => { if (!ignore) setReflection(saved) })
      .catch((err) => { if (!ignore) { setReflection(null); setError(err.message) } })

    return () => { ignore = true }
  }, [diveId])

  // Asks Claude, takes a few seconds
  async function handleGenerate() {

    setGenerating(true)
    setError('')

    try {
      setReflection(await createReflection(diveId))
    } catch (err) {
      setError((err as Error).message)
    } finally {
      setGenerating(false)
    }
  }

  // Still loading: show nothing rather than a button that might disappear
  if (reflection === undefined) return null

  // The demo can't make reflections, so there's nothing to show without a saved one
  if (reflection === null && readOnly) return null

  return (
    <section className="panel reflection-panel">
      <div className="panel-head">
        <h2 className="reflection-title"><AiIcon /> Reflection</h2>

        {/* Re-generate the reflection */}
        {reflection && !readOnly && (
          <button className="link-button reflection-again" onClick={handleGenerate} disabled={generating}>
            {generating ? 'Reflecting...' : 'Reflect again'}
          </button>
        )}
      </div>

      {/* The reflection block */}
      {reflection
        ? <p className={generating ? 'reflection-text reflection-updating' : 'reflection-text'}>{reflection.text}</p>
        : (
          <div>
            <p className="muted reflection-intro">A short write-up of this dive by Claude.</p>
            <button className="button" onClick={handleGenerate} disabled={generating}>
              {generating ? 'Reflecting...' : 'Reflect on this dive'}
            </button>
          </div>
        )}

      {error && <p className="error">Couldn't get a reflection: {error}</p>}
    </section>
  )
}
