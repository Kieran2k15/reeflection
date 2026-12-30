import { useEffect, type RefObject } from 'react'

// Closes a dropdown on a click anywhere outside it, or on Escape
// ref: the dropdown and the button that opens it, so clicks on either don't count as outside
export function useDismiss(ref: RefObject<HTMLElement | null>, open: boolean, close: () => void) {

  useEffect(() => {
    if (!open) return

    // Close the menu when clicking elsewhere
    function handleClick(event: MouseEvent) {
      const clickedInside = ref.current?.contains(event.target as Node)
      if (!clickedInside) close()
    }

    // Close the menu with 'esc' key
    function handleKey(event: KeyboardEvent) {
      if (event.key === 'Escape') close()
    }

    document.addEventListener('mousedown', handleClick)
    document.addEventListener('keydown', handleKey)

    // Remove the listeners when the menu closes
    return () => {
      document.removeEventListener('mousedown', handleClick)
      document.removeEventListener('keydown', handleKey)
    }
  }, [open])
}
