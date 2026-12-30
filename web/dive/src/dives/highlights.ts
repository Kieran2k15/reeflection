import type { Dive, DiveEvent, DiveHighlight, DiveFlag } from '../api'

// A stretch of the dive to highlight out on the chart
export type Highlight = {
  kind: DiveHighlight['kind']
  level: DiveHighlight['level']
  note: string
  start: number // seconds
  end: number // seconds
}

// Set of highlights for a chart, from the ones the API worked out
export function diveHighlights(dive: Pick<Dive, 'highlights'>): Highlight[] {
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
    case 'deco':
      return highlight.level === 'critical' ? 'Surfaced in deco' : 'In deco'
  }
}

export type ChartEvent = {
  note: string
  seconds: number
}

// Markers for the chart for events
export function diveEvents(dive: Pick<Dive, 'events'>): ChartEvent[] {
  const events = dive.events ?? []
  return events.map((event) => ({ note: eventNote(event), seconds: event.t }))
}

// Label for each kind of event. A Record, so TypeScript complains if a kind is missing
const EVENT_NOTES: Record<DiveEvent['kind'], string> = {
  safety_stop_started: 'Safety stop started',
  safety_stop_paused: 'Safety stop paused',
  safety_stop_resumed: 'Safety stop resumed',
  safety_stop_complete: 'Safety stop complete',
  approaching_ndl: 'Approaching no-deco limit',
  ndl_reached: 'No-deco limit reached, in deco',
  approaching_first_deco_stop: 'Approaching first deco stop',
  deco_ceiling_broken: 'Deco ceiling broken',
  deco_stop_cleared: 'Deco stop cleared',
  deco_complete: 'Deco complete',
  ascent_critical: 'Critical ascent rate',
  po2_warning: 'High PPO2',
  po2_critical_high: 'Critically high PPO2',
  po2_critical_low: 'Critically low PPO2',
  cns_warning: 'CNS oxygen exposure warning',
  cns_critical: 'Critical CNS oxygen exposure',
  otu_warning: 'OTU oxygen exposure warning',
  otu_critical: 'Critical OTU oxygen exposure',
  gas_switch_prompted: 'Gas switch prompted',
  time_alarm: 'Dive time alarm',
  depth_alarm: 'Depth alarm',
  setpoint_auto_low: 'Setpoint switched to low (auto)',
  setpoint_auto_high: 'Setpoint switched to high (auto)',
  setpoint_manual_low: 'Setpoint switched to low',
  setpoint_manual_high: 'Setpoint switched to high',
  setpoint_auto_switch_ignored: 'Automatic setpoint switch ignored',
  switched_to_open_circuit: 'Switched to open circuit',
  switched_to_closed_circuit: 'Switched to closed circuit',
  diluent_po2_low: 'Low diluent PPO2',
}

// Label for an event
function eventNote(event: DiveEvent): string {
  return EVENT_NOTES[event.kind]
}

// How bad each flag level is, for picking the worst one and sorting the dives list
export const FLAG_RANK: Record<DiveFlag['level'], number> = { minor: 1, warn: 2, critical: 3 }

// The worst of a dive's flags, or undefined if it has none
export function worstFlag(flags: DiveFlag[] = []): DiveFlag | undefined {
  return flags.reduce<DiveFlag | undefined>((worst, flag) =>
    !worst || FLAG_RANK[flag.level] > FLAG_RANK[worst.level] ? flag : worst, undefined)
}
