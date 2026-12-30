// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import { describe, expect, test } from 'vitest'
import PrivacyPage from './PrivacyPage'

describe('PrivacyPage', () => {

  test('what is kept, who else handles it, and how to delete it', () => {
    render(<PrivacyPage />)
    for (const heading of ['What we collect', 'What we do with it', 'Who else sees it', 'Deleting your stuff']) {
      expect(screen.getByRole('heading', { name: heading })).toBeInTheDocument()
    }
    expect(screen.getByText(/Last updated/)).toBeInTheDocument()
    expect(screen.getAllByRole('link', { name: 'support@reeflection.ai' })[0]).toHaveAttribute('href', 'mailto:support@reeflection.ai')
  })
})
