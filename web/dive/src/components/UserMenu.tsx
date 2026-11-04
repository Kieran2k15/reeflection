import { useEffect, useRef, useState, type ReactElement } from 'react'
import { reprocessDives, type User } from '../api'
import { initials } from '../format'

// The account menu in top right toolbar
export default function UserMenu({ user, readOnly, onSignOut }: {
  user: User
  readOnly: boolean
  onSignOut: () => void
}): ReactElement {

  const [open, setOpen] = useState(false)

  const [reprocessStatus, setReprocessStatus] = useState('')
  const [reprocessing, setReprocessing] = useState(false)

  // The menu and its button, to tell clicks inside it from clicks elsewhere
  const menuRef = useRef<HTMLDivElement>(null)

  // Close on a click anywhere outside the menu, or on Escape
  useEffect(() => {
    if (!open) return

    // Close the menu when clicking elsewhere
    function handleClick(event: MouseEvent) {
      const clickedInside = menuRef.current?.contains(event.target as Node)
      if (!clickedInside) setOpen(false)
    }

    // Close the menu with 'esc' key
    function handleKey(event: KeyboardEvent) {
      if (event.key === 'Escape') setOpen(false)
    }

    document.addEventListener('mousedown', handleClick)
    document.addEventListener('keydown', handleKey)

    // Remove the listeners when the menu closes
    return () => {
      document.removeEventListener('mousedown', handleClick)
      document.removeEventListener('keydown', handleKey)
    }
  }, [open])

  // Kicks off reprocessing of dive files
  async function handleReprocess() {

    setReprocessing(true)
    setReprocessStatus('Re-processing...')

    try {

      // Start reprocessing
      const result = await reprocessDives()

      const failed = result.failed > 0 ? `, ${result.failed} files failed` : ''

      // Update status
      setReprocessStatus(`Updated ${result.dives} dives${failed}.`)
      
      // Reload the page
      window.location.reload()

    } catch (error) {
      setReprocessStatus(`Couldn't re-process: ${(error as Error).message}`)
    } finally {
      setReprocessing(false)
    }
  }

  return (

    <div className="user-menu" ref={menuRef}>

      {/* The round button with initials */}
      <button
        className="avatar"
        onClick={() => setOpen(!open)}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-label={`Account menu for ${user.name}`}
      >
        {/* Initials generated from username */}
        {initials(user.name)}
      </button>

      {open && (
        <div className="menu" role="menu">

          {/* User name and email line */}
          <div className="menu-header">
            <div className="menu-name">{user.name}</div>
            {user.email && <div className="menu-email">{user.email}</div>}
          </div>

          {/* Reprocess data button */}
          {!readOnly && (
            <button className="menu-item" role="menuitem" onClick={handleReprocess} disabled={reprocessing}>
              Re-process dives
            </button>
          )}

          {/* Reprocess status */}
          {reprocessStatus && <div className="menu-status">{reprocessStatus}</div>}

          {/* Sign-out button */}
          <button className="menu-item" role="menuitem" onClick={onSignOut}>
            {readOnly ? 'Exit' : 'Sign out'}
          </button>
        </div>
      )}
    </div>
  )
}
