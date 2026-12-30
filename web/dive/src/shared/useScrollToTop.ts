import { useEffect } from 'react'

// Opens a page at its top. The app doesn't reset scroll between pages, so a page reached from a link low on another
// (the footer, a long legal page) would otherwise open part way down
export function useScrollToTop(): void {
  useEffect(() => {
    window.scrollTo(0, 0)
  }, [])
}
