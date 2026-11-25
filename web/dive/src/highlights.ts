import type { Dive, DiveEvent, DiveHighlight, DiveIssue } from './api'

// A stretch of the dive to highlight out on the chart
export type Highlight = {
  kind: DiveHighlight['kind']
  level: DiveHighlight['level']
  note: string
  start: number // seconds
  end: number // seconds
}

// Set of highlights for a chart, from the ones the API worked out
export function diveHighlights(dive: Dive): Highlight[] {
  const highlights = dive.highlights ?? []
  return highlights.map((highlight) => ({
    kind: highlight.kind,
    level: highlight.level,
    note: highlightNote(highlight),
    start: highlight.start_s,
    end: highlight.end_s,
  }))
}

// Label for a highlight, e.g. "Short safety stop"
export function highlightNote(highlight: Pick<DiveHighlight, 'kind' | 'level'>): string {
  switch (highlight.kind) {
    case 'safety_stop':
      if (highlight.level === 'ok') return 'Safety stop zone'
      if (highlight.level === 'minor') return 'Short safety stop'
      return 'Missed safety stop'
    case 'ascent':
      if (highlight.level === 'critical') return 'Critical ascent rate'
      return highlight.level === 'minor' ? 'Slightly fast ascent' : 'Fast ascent'
    case 'descent':
      return highlight.level === 'critical' ? 'Critical descent rate' : 'Fast descent'
  }
}

export type ChartEvent = {
  note: string
  seconds: number
}

// Markers for the chart for events
export function diveEvents(dive: Dive): ChartEvent[] {
  const events = dive.events ?? []
  return events.map((event) => ({ note: eventNote(event), seconds: event.t }))
}

// Label for an event
function eventNote(event: DiveEvent): string {
  switch (event.kind) {
    case 'safety_stop_started':
      return 'Safety stop started'
    case 'safety_stop_paused':
      return 'Safety stop paused'
    case 'safety_stop_resumed':
      return 'Safety stop resumed'
    case 'safety_stop_complete':
      return 'Safety stop complete'
  }
}

// How bad each issue level is, for picking the worst one and sorting the dives list
export const ISSUE_RANK: Record<DiveIssue['level'], number> = { minor: 1, warn: 2, critical: 3 }

// The worst of a dive's issues, or undefined if it has none
export function worstIssue(issues: DiveIssue[] = []): DiveIssue | undefined {
  return issues.reduce<DiveIssue | undefined>((worst, issue) =>
    !worst || ISSUE_RANK[issue.level] > ISSUE_RANK[worst.level] ? issue : worst, undefined)
}
