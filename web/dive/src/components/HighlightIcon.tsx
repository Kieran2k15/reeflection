import type { ReactElement } from 'react'
import type { Highlight } from '../highlights'

// Alert icon for a highlight's note under the chart: an outlined yellow triangle for minor, a yellow triangle for
// warnings, a red circle for critical. Nothing for ok highlights (e.g. a safety stop that was long enough)
export default function HighlightIcon({ level }: { level: Highlight['level'] }): ReactElement | null {

  if (level === 'minor' || level === 'warn') {
    return (
      <svg className={`highlight-icon ${level}`} viewBox="0 0 16 16" role="img" aria-label={level === 'minor' ? 'Minor' : 'Warning'}>
        <path className="highlight-icon-shape" d="M8 1.5 15 14H1z" />
        <path className="highlight-icon-mark" d="M7.25 6h1.5v4h-1.5zM7.25 11h1.5v1.5h-1.5z" />
      </svg>
    )
  }

  if (level === 'critical') {
    return (
      <svg className="highlight-icon danger" viewBox="0 0 16 16" role="img" aria-label="Critical">
        <circle className="highlight-icon-shape" cx="8" cy="8" r="7" />
        <path className="highlight-icon-mark" d="M7.25 3.75h1.5v5.5h-1.5zM7.25 10.5h1.5V12h-1.5z" />
      </svg>
    )
  }

  return null
}
