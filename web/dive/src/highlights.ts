import type { Dive, DiveHighlight } from './api'

// A stretch of the dive to highlight out on the chart
export type Highlight = {
  level: DiveHighlight['level']
  note: string
  start: number // seconds
  end: number // seconds
}

// Set of highlights for a chart, from the ones the API worked out
export function diveHighlights(dive: Dive): Highlight[] {
  const highlights = dive.highlights ?? []
  return highlights.map((highlight) => ({
    level: highlight.level,
    note: highlightNote(highlight),
    start: highlight.start_s,
    end: highlight.end_s,
  }))
}

// Label for a highlight, e.g. "Short safety stop"
function highlightNote(highlight: DiveHighlight): string {
  switch (highlight.kind) {
    case 'safety_stop':
      if (highlight.level === 'ok') return 'Safety stop'
      if (highlight.level === 'minor') return 'Short safety stop'
      return 'Missed safety stop'
    case 'ascent':
      return highlight.level === 'critical' ? 'Critical ascent rate' : 'Fast ascent'
    case 'descent':
      return highlight.level === 'critical' ? 'Critical descent rate' : 'Fast descent'
  }
}
