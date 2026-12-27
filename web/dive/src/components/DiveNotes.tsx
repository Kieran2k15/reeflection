import { useEffect, useRef, useState, type ReactElement } from 'react'

// Longest notes the API takes (maxDiveNotesLength in names.go)
const MAX_NOTES_LENGTH = 10000

// How long typing has to pause before the notes save
const SAVE_DELAY_MS = 1000

// The diver's own notes on a dive: a text box that saves itself, a second after typing stops or when you click away
export default function DiveNotes({ notes, readOnly, onSave }: {
  notes: string | null
  readOnly: boolean
  onSave: (notes: string) => Promise<void>
}): ReactElement | null {

  const [draft, setDraft] = useState(notes ?? '')
  const [status, setStatus] = useState('')

  // What the server has, so unchanged text isn't sent again
  const saved = useRef(notes ?? '')
  const timer = useRef<number | undefined>(undefined)

  // Typed text waiting for its save, null = nothing waiting
  const pending = useRef<string | null>(null)

  // Leaving the page before the save (ex. the Back button, which doesn't click away first): save on the way out
  useEffect(() => () => {
    window.clearTimeout(timer.current)
    if (pending.current !== null && pending.current.trim() !== saved.current.trim()) {
      onSave(pending.current).catch(() => {})
    }
  }, [])

  // Read-only: just the notes, if there are any
  if (readOnly) {
    if (!notes) return null
    return (
      <section className="panel">
        <h2>Notes</h2>
        <p className="notes-text">{notes}</p>
      </section>
    )
  }

  async function save(text: string) {

    window.clearTimeout(timer.current)
    pending.current = null

    // Typed and then undone: what's showing is already saved
    if (text.trim() === saved.current.trim()) {
      setStatus((s) => (s === 'Unsaved changes' ? 'Saved' : s))
      return
    }

    setStatus('Saving...')
    try {
      await onSave(text)
      saved.current = text
      setStatus('Saved')
    } catch (err) {
      // Still waiting to be saved, unless newer typing has taken its place
      pending.current ??= text
      setStatus(`Couldn't save: ${(err as Error).message}`)
    }
  }

  function change(text: string) {
    setDraft(text)
    pending.current = text
    setStatus('Unsaved changes')
    window.clearTimeout(timer.current)
    timer.current = window.setTimeout(() => save(text), SAVE_DELAY_MS)
  }

  return (
    <section className="panel">
      <div className="panel-head">
        <h2>Notes</h2>
        {status && <p className={status.startsWith("Couldn't") ? 'error notes-status' : 'muted notes-status'}>{status}</p>}
      </div>
      <textarea
        className="notes-input"
        rows={8}
        value={draft}
        onChange={(e) => change(e.target.value)}
        onBlur={() => save(draft)}
        placeholder="ex. Turtle at the end of the wall, mask kept fogging"
        maxLength={MAX_NOTES_LENGTH}
        aria-label="Dive notes"
      />
    </section>
  )
}
