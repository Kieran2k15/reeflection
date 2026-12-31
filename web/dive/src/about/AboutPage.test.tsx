// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { describe, expect, test } from 'vitest'
import AboutPage from './AboutPage'

describe('AboutPage', () => {

  test('support, safety, privacy and terms, the code, and credits', () => {
    render(<MemoryRouter><AboutPage /></MemoryRouter>)
    expect(screen.getByRole('link', { name: 'support@reeflection.ai' })).toHaveAttribute('href', 'mailto:support@reeflection.ai')
    for (const heading of ['Support', 'Safety', 'Privacy and terms', 'Source code', 'Credits']) {
      expect(screen.getByRole('heading', { name: heading })).toBeInTheDocument()
    }
    expect(screen.getByRole('link', { name: 'privacy policy' })).toHaveAttribute('href', '/privacy')
    expect(screen.getByRole('link', { name: 'support form' })).toHaveAttribute('href', '/support')
    expect(screen.getByRole('link', { name: 'terms of use' })).toHaveAttribute('href', '/terms')
    expect(screen.getByText(/not open source/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'GeoNames' })).toHaveAttribute('href', 'https://www.geonames.org')
  })
})
