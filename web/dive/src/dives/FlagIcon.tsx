import type { ReactElement } from 'react'
import type { DiveFlag } from '../api'

// The glyph for each kind, in a 16x16 box, drawn in currentColor
export const GLYPHS: Record<DiveFlag['kind'], ReactElement> = {

  // Double chevron up
  ascent: <path d="M3 8.5 8 3.5l5 5M3 13 8 8l5 5" />,

  // Double chevron down
  descent: <path d="M3 3l5 5 5-5M3 7.5l5 5 5-5" />,

  // The safety stop hand signal: a flat palm, three fingers held up against it
  safety_stop: (
    <g fill="currentColor" stroke="none">
      <rect x="1.5" y="2" width="13" height="3.2" rx="1.6" />
      <rect x="3.6" y="6.4" width="2.4" height="8" rx="1.2" />
      <rect x="6.8" y="6" width="2.4" height="8.5" rx="1.2" />
      <rect x="10" y="6.4" width="2.4" height="8" rx="1.2" />
    </g>
  ),

  // An arrow pushing up through a hatched ceiling
  deco: (
    <>
      <path d="M2 2.5h12M8 14V6M5 9l3-3 3 3" />
      <path d="M4.5 2.5 3 5M8 2.5 6.5 5M11.5 2.5 10 5" strokeWidth={1.2} />
    </>
  ),
}

// A small badge for a flag. The glyph says what (fast ascent, safety stop...),
// the badge says how bad: outlined for minor, yellow for warn, red for critical.
// Used on the dives list, the alerts under the dive chart and its tooltip
export default function FlagIcon({ kind, level, title }: {
  kind: DiveFlag['kind']
  level: DiveFlag['level']
  title?: string
}): ReactElement {

  return (
    <span className={`flag-icon ${kind} ${level}`} title={title} role="img" aria-label={title}>
      <svg viewBox="0 0 16 16" aria-hidden="true">{GLYPHS[kind]}</svg>
    </span>
  )
}
