// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'
import { describe, expect, test, vi } from 'vitest'
import AddDive from './AddDive'

vi.mock('../api', () => ({ uploadFiles: vi.fn(), createDive: vi.fn() }))

describe('AddDive', () => {

  test('starts on uploading files, and switches to entering a dive by hand', async () => {
    render(<MemoryRouter initialEntries={['/add']}><AddDive mapsKey="" /></MemoryRouter>)
    expect(screen.getByText('Drop dive logs here')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Upload files' })).toHaveAttribute('aria-pressed', 'true')

    await userEvent.setup().click(screen.getByRole('button', { name: 'Enter manually' }))
    expect(screen.queryByText('Drop dive logs here')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Enter manually' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByLabelText('Max depth (m)')).toBeInTheDocument()
  })

  test('opens on the tab in the address', () => {
    render(<MemoryRouter initialEntries={['/add?tab=manual']}><AddDive mapsKey="" /></MemoryRouter>)
    expect(screen.getByRole('button', { name: 'Enter manually' })).toHaveAttribute('aria-pressed', 'true')
  })
})
