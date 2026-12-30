// Runs before every test file (setupFiles in vite.config.ts)
import '@testing-library/jest-dom/vitest'
import { cleanup } from '@testing-library/react'
import { afterEach } from 'vitest'

// Removes what a test rendered, so the next test starts with an empty page
afterEach(() => cleanup())

// jsdom has <dialog> but not its methods. Enough for ConfirmDialog: open and close
if (typeof HTMLDialogElement !== 'undefined') {
  HTMLDialogElement.prototype.showModal ??= function showModal(this: HTMLDialogElement): void {
    this.open = true
  }
  HTMLDialogElement.prototype.close ??= function close(this: HTMLDialogElement): void {
    this.open = false
  }
}

// jsdom logs "Not implemented" for scrolling. Pages that open at the top (useScrollToTop) call it
if (typeof window !== 'undefined') {
  window.scrollTo = () => {}
}
