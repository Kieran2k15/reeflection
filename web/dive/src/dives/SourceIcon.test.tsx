// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import { describe, expect, test } from 'vitest'
import SourceIcon from './SourceIcon'

describe('SourceIcon', () => {

  test.each([
    ['fit', 'Garmin FIT'],
    ['uddf', 'Shearwater UDDF'],
    ['manual', 'Entered manually'],
    ['logbook', 'Scanned logbook'],
  ])('a %s dive says %s', (format, label) => {
    render(<SourceIcon format={format} />)
    expect(screen.getByRole('img', { name: label })).toHaveAttribute('title', label)
  })
})
