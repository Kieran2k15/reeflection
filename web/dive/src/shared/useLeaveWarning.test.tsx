// @vitest-environment jsdom
import { act, render, screen } from '@testing-library/react'
import { createMemoryRouter, RouterProvider } from 'react-router'
import { afterEach, describe, expect, test, vi } from 'vitest'
import { useLeaveWarning } from './useLeaveWarning'

// A page using the hook, and another page to move to
function Page({ active }: { active: boolean }) {
  useLeaveWarning(active)
  return <p>The page</p>
}

function renderPage(active: boolean) {
  const router = createMemoryRouter([
    { path: '/page', element: <Page active={active} /> },
    { path: '/elsewhere', element: <p>Elsewhere</p> },
  ], { initialEntries: ['/page'] })
  render(<RouterProvider router={router} />)
  return router
}

// Closing the tab: true if the page asked first
function closeTab(): boolean {
  const event = new Event('beforeunload', { cancelable: true })
  window.dispatchEvent(event)
  return event.defaultPrevented
}

afterEach(() => vi.restoreAllMocks())

describe('useLeaveWarning', () => {

  test('while active, closing the tab asks first', () => {
    renderPage(true)
    expect(closeTab()).toBe(true)
  })

  test('while active, moving away inside the app asks first: no stays, yes goes', async () => {
    const router = renderPage(true)
    const confirm = vi.spyOn(window, 'confirm').mockReturnValueOnce(false).mockReturnValueOnce(true)

    await act(() => router.navigate('/elsewhere'))
    expect(confirm).toHaveBeenCalledTimes(1)
    expect(screen.getByText('The page')).toBeInTheDocument()

    await act(() => router.navigate('/elsewhere'))
    expect(await screen.findByText('Elsewhere')).toBeInTheDocument()
  })

  test('not active: leaves without asking', async () => {
    const router = renderPage(false)
    const confirm = vi.spyOn(window, 'confirm')
    expect(closeTab()).toBe(false)

    await act(() => router.navigate('/elsewhere'))
    expect(await screen.findByText('Elsewhere')).toBeInTheDocument()
    expect(confirm).not.toHaveBeenCalled()
  })
})
