// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { createMemoryRouter, MemoryRouter, RouterProvider } from 'react-router'
import { describe, expect, test, vi } from 'vitest'
import AddDive from './AddDive'

vi.mock('../api', () => ({ uploadFiles: vi.fn(), createDive: vi.fn(), scanLogbook: vi.fn() }))

describe('AddDive', () => {

  test('starts on uploading files, and switches to entering a dive by hand', async () => {
    render(<MemoryRouter initialEntries={['/add']}><AddDive mapsKey="" /></MemoryRouter>)
    expect(screen.getByText('Drop dive logs here')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Upload files' })).toHaveAttribute('aria-pressed', 'true')

    await userEvent.setup().click(screen.getByRole('button', { name: 'Enter manually' }))
    expect(screen.queryByText('Drop dive logs here')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Enter manually' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByLabelText('Max depth (m)')).toBeInTheDocument()

    // The details on their own tab, like a scanned dive's
    expect(screen.getByRole('button', { name: 'Overview' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: 'Details' })).toBeInTheDocument()
  })

  test('has a Scan logbook tab', async () => {
    // A data router, as in the app: the Scan tab asks before leaving with dives not saved
    const router = createMemoryRouter([{ path: '/add', element: <AddDive mapsKey="" /> }], { initialEntries: ['/add?tab=scan'] })
    render(<RouterProvider router={router} />)
    expect(screen.getByRole('button', { name: 'Scan logbook' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: 'Choose photos of pages' })).toBeInTheDocument()
  })

  test('opens on the tab in the address', () => {
    render(<MemoryRouter initialEntries={['/add?tab=manual']}><AddDive mapsKey="" /></MemoryRouter>)
    expect(screen.getByRole('button', { name: 'Enter manually' })).toHaveAttribute('aria-pressed', 'true')
  })
})
