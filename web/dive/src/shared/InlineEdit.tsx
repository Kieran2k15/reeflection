import { useState, type ReactElement, type ReactNode } from 'react'

// Text you can edit in place. Shows children (ex. a link), with a pencil that appears on hover.
// Clicking the pencil swaps in a text field: Enter or clicking away saves, Escape cancels.
// value: what the field starts with (null = nothing yet). onSave gets the typed text, "" clears it
export default function InlineEdit({ value, label, placeholder, readOnly = false, onSave, children }: {
  value: string | null
  label: string // what the pencil does, for its tooltip and screen readers, ex. "Edit site"
  placeholder?: string
  readOnly?: boolean // no pencil, ex. the demo
  onSave: (value: string) => Promise<void>
  children: ReactNode
}): ReactElement {

  const [editing, setEditing] = useState(false)
  const [draft, setDraft] = useState('')
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  function start() {
    setDraft(value ?? '')
    setError('')
    setEditing(true)
  }

  // Saves, unless nothing changed. Stays open with the error if the save fails
  async function finish() {

    if (saving) return

    if (draft.trim() === (value ?? '')) {
      setEditing(false)
      return
    }

    setSaving(true)
    setError('')

    try {
      await onSave(draft)
      setEditing(false)
    } catch (err) {
      setError(`Couldn't save: ${(err as Error).message}`)
    } finally {
      setSaving(false)
    }
  }

  if (editing) {
    return (
      <span className="inline-edit editing">
        <input
          autoFocus
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter') {
              e.preventDefault()
              finish()
            }
            if (e.key === 'Escape') setEditing(false)
          }}
          onBlur={finish}
          placeholder={placeholder}
          maxLength={100}
          disabled={saving}
          aria-label={label}
        />
        {error && <span className="inline-edit-error">{error}</span>}
      </span>
    )
  }

  return (
    <span className="inline-edit">
      {children}
      {!readOnly && (
        <button type="button" className="inline-edit-button" onClick={start} aria-label={label} title={label}>
          <PencilIcon />
        </button>
      )}
    </span>
  )
}

// Pencil outline, from Lucide's pencil icon (ISC licence). Also used by TripPicker
export function PencilIcon(): ReactElement {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M21.174 6.812a1 1 0 0 0-3.986-3.987L3.842 16.174a2 2 0 0 0-.5.83l-1.321 4.352a.5.5 0 0 0 .623.622l4.353-1.32a2 2 0 0 0 .83-.497z" />
      <path d="m15 5 4 4" />
    </svg>
  )
}
