// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { beforeEach, describe, expect, test, vi } from 'vitest'
import { getDiveConfig, getMe } from './api'
import App from './App'

vi.mock('./api', async (importOriginal) => ({
  ...await importOriginal<typeof import('./api')>(), getMe: vi.fn(), getDiveConfig: vi.fn(),
}))

beforeEach(() => {
  vi.mocked(getMe).mockReset().mockResolvedValue(null) // signed out
  vi.mocked(getDiveConfig).mockReset().mockResolvedValue({ google_maps_javascript_api_key: '' })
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

  test('anyone can reach /support', async () => {
    renderAt('/support')
    expect(await screen.findByRole('heading', { name: 'Support' })).toBeInTheDocument()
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
    expect(screen.getByRole('link', { name: 'Support' })).toHaveAttribute('href', '/support')
    expect(screen.getByRole('link', { name: 'Terms of use' })).toHaveAttribute('href', '/terms') // agreeing at sign-in
    expect(screen.queryByRole('heading', { name: 'About REEFlection' })).toBeNull()
  })
})

describe('App, signed in', () => {

  // The same pages, inside the app's own header, with no Sign in button
  test.each([
    ['/about', 'About REEFlection'],
    ['/privacy', 'Privacy policy'],
    ['/terms', 'Terms of use'],
  ])('%s opens in the app', async (path, heading) => {
    vi.mocked(getMe).mockResolvedValue({ rktube_id: 'u1', email: 'diver@example.com', name: 'Diver' })
    renderAt(path)
    expect(await screen.findByRole('heading', { name: heading })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Summary' })).toBeInTheDocument()
    expect(screen.queryByRole('link', { name: 'Sign in' })).toBeNull()
  })
})
