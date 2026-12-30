// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { describe, expect, test } from 'vitest'
import TermsPage from './TermsPage'

describe('TermsPage', () => {

  test('the diving risk, the disclaimers, and a link to the privacy policy', () => {
    render(<MemoryRouter><TermsPage /></MemoryRouter>)
    for (const heading of ['Diving is dangerous', 'Google Maps', 'No warranties', 'Limits on our liability', 'Disputes']) {
      expect(screen.getByRole('heading', { name: heading })).toBeInTheDocument()
    }
    expect(screen.getByText(/Last updated/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'privacy policy' })).toHaveAttribute('href', '/privacy')
  })
})
