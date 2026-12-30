// @vitest-environment jsdom
import { fireEvent, render, screen } from '@testing-library/react'
import { useRef } from 'react'
import { describe, expect, test, vi } from 'vitest'
import { useDismiss } from './useDismiss'

// A dropdown: the menu and its button inside the ref, and something else on the page
function Dropdown({ open, close }: { open: boolean, close: () => void }) {
  const ref = useRef<HTMLDivElement>(null)
  useDismiss(ref, open, close)
  return (
    <>
      <div ref={ref}>
        <button>Menu</button>
        {open && <p>Menu item</p>}
      </div>
      <p>Elsewhere</p>
    </>
  )
}

describe('useDismiss', () => {

  test('a click outside closes it', () => {
    const close = vi.fn()
    render(<Dropdown open close={close} />)
    fireEvent.mouseDown(screen.getByText('Elsewhere'))
    expect(close).toHaveBeenCalledOnce()
  })

  test('a click on the menu or its button does not', () => {
    const close = vi.fn()
    render(<Dropdown open close={close} />)
    fireEvent.mouseDown(screen.getByText('Menu item'))
    fireEvent.mouseDown(screen.getByRole('button', { name: 'Menu' }))
    expect(close).not.toHaveBeenCalled()
  })

  test('Escape closes it, other keys do not', () => {
    const close = vi.fn()
    render(<Dropdown open close={close} />)
    fireEvent.keyDown(document, { key: 'Enter' })
    expect(close).not.toHaveBeenCalled()
    fireEvent.keyDown(document, { key: 'Escape' })
    expect(close).toHaveBeenCalledOnce()
  })

  test('nothing is listened for while closed', () => {
    const close = vi.fn()
    render(<Dropdown open={false} close={close} />)
    fireEvent.mouseDown(screen.getByText('Elsewhere'))
    fireEvent.keyDown(document, { key: 'Escape' })
    expect(close).not.toHaveBeenCalled()
  })

  test('stops listening once closed', () => {
    const close = vi.fn()
    const { rerender } = render(<Dropdown open close={close} />)
    rerender(<Dropdown open={false} close={close} />)
    fireEvent.mouseDown(screen.getByText('Elsewhere'))
    expect(close).not.toHaveBeenCalled()
  })

  test('stops listening when it goes away', () => {
    const close = vi.fn()
    const { unmount } = render(<Dropdown open close={close} />)
    unmount()
    fireEvent.keyDown(document, { key: 'Escape' })
    expect(close).not.toHaveBeenCalled()
  })
})
