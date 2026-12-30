// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { getMe } from './api'
import App from './App'

vi.mock('./api', async (importOriginal) => ({ ...await importOriginal<typeof import('./api')>(), getMe: vi.fn() }))

beforeEach(() => {
  vi.mocked(getMe).mockReset().mockResolvedValue(null) // signed out
})

function renderAt(path: string) {
  render(<MemoryRouter initialEntries={[path]}><App /></MemoryRouter>)
}

describe('App, signed out', () => {

  // About, the privacy policy and the terms must be public: Google sign-in and app stores link to them
  test('anyone can read /about, with a way to sign in', async () => {
    renderAt('/about')
    expect(await screen.findByRole('heading', { name: 'About REEFlection' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Sign in' })).toHaveAttribute('href', '/')
  })

  test('anyone can read /privacy', async () => {
    renderAt('/privacy')
    expect(await screen.findByRole('heading', { name: 'Privacy policy' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Sign in' })).toHaveAttribute('href', '/')
  })

  test('anyone can read /terms', async () => {
    renderAt('/terms')
    expect(await screen.findByRole('heading', { name: 'Terms of use' })).toBeInTheDocument()
  })

  test('any other page is the sign-in page, with About in the footer', async () => {
    renderAt('/dives/d1')
    expect(await screen.findByRole('link', { name: 'About' })).toHaveAttribute('href', '/about')
    expect(screen.getByRole('link', { name: 'Privacy' })).toHaveAttribute('href', '/privacy')
    expect(screen.getByRole('link', { name: 'Terms' })).toHaveAttribute('href', '/terms')
    expect(screen.getByRole('link', { name: 'Terms of use' })).toHaveAttribute('href', '/terms') // agreeing at sign-in
    expect(screen.queryByRole('heading', { name: 'About REEFlection' })).toBeNull()
  })
})
