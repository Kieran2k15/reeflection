import { useState } from 'react'
import {
  Area,
  CartesianGrid,
  ComposedChart,
  Line,
  ReferenceArea,
  ReferenceDot,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
  type TooltipContentProps,
} from 'recharts'

import type { Sample } from '../api'
import type { ChartEvent, Highlight } from '../highlights'
import DiveAlerts from './DiveAlerts'
import FlagIcon from './FlagIcon'


// One point on the chart. Recharts reads fields by name (dataKey="depth")
type Point = {
  // x axis
  seconds: number
  min: number
  // y axis
  depth: number
  temp?: number
  pressure?: number
  ppo2?: number
  ndl?: number
}

export type Metric = 'temp' | 'pressure' | 'ppo2' | 'ndl'

export const METRICS: Record<Metric, {
  label: string
  axisTitle: string
  value: (s: Sample) => number | undefined
  tick: (v: number) => string
  tooltip: (v: number) => string
}> = {
  temp: {
    label: 'Temperature',
    axisTitle: 'Temperature (°C)',
    value: (s) => s.temp_c,
    tick: (v) => `${v}`,
    tooltip: (v) => `${Math.round(v)} °C`,
  },
  pressure: {
    label: 'Tank pressure',
    axisTitle: 'Tank pressure (bar)',
    value: (s) => s.tank_pressures?.[0]?.pressure_bar,
    tick: (v) => `${v}`,
    tooltip: (v) => `${Math.round(v)} bar`,
  },
  ppo2: {
    label: 'PPO2',
    axisTitle: 'PPO2 (bar)',
    value: (s) => s.ppo2_bar,
    tick: (v) => `${Number(v.toFixed(2))}`, // 0.4, or 1.25 when the ticks are closer together
    tooltip: (v) => `${v.toFixed(2)} bar PPO2`,
  },
  ndl: {
    label: 'NDL',
    axisTitle: 'NDL (min)',
    value: (s) => (s.ndl_s != null ? s.ndl_s / 60 : undefined),
    tick: (v) => `${v}`,
    tooltip: (v) => `${Math.round(v)} min NDL`,
  },
}

// Which metrics this dive actually has data for, e.g. to only offer toggles that would draw something
export function metricsWithData(samples: Sample[]): Metric[] {
  return (Object.keys(METRICS) as Metric[]).filter((m) => samples.some((s) => METRICS[m].value(s) != null))
}

// Store user selection for desired metrics
const STORED_METRICS_KEY = 'reeflection.chart.metrics'

// Store metrics selection preferences in this browser (localStorage)
export function useStoredMetricsPreferences(defaults: Metric[]) {

  // A function passed to useState only runs on the first render, so storage is read once, not every render
  const [metrics, setMetricsPreferences] = useState<Metric[]>(() => readStoredMetricsPreferences() ?? defaults)

  // Same as setMetricsPreferences, but also saves the new choice
  function update(next: Metric[]) {

    setMetricsPreferences(next)
    
    try {
      localStorage.setItem(STORED_METRICS_KEY, JSON.stringify(next))
    } catch {
      // Nothing can be done for now
    }
  }

  return [metrics, update] as const
}

function readStoredMetricsPreferences(): Metric[] | null {

  try {

    const saved: unknown = JSON.parse(localStorage.getItem(STORED_METRICS_KEY) ?? 'null')

    if (!Array.isArray(saved)) return null

    // Keep only names that are still metrics, in case an older version of the app saved something else
    const known = Object.keys(METRICS)

    return saved.filter((m): m is Metric => known.includes(m))

  } catch {
    return null
  }
}

// On/off buttons for the extra lines, only for metrics this dive has data for.
// The dot is the line's colour, so the buttons double as the legend.
// The page keeps the list of metrics that are on (its own state), so each page can pick its default
export function MetricChips({ samples, metrics, onChange }: {
  samples: Sample[]
  metrics: Metric[]
  onChange: (metrics: Metric[]) => void
}) {

  // Nothing to toggle without a chart (it needs at least 2 samples to draw a line),
  // or when the dive has no extra metrics at all (depth only)
  const available = metricsWithData(samples)
  
  if (samples.length < 2 || available.length === 0) {
    return null
  }

  return (
    <div className="chips" role="group" aria-label="Lines on the chart">
      {available.map((m) => {
        const on = metrics.includes(m)
        return (
          <button
            key={m}
            className={`chip ${m}-chip`}
            aria-pressed={on}
            onClick={() => onChange(on ? metrics.filter((x) => x !== m) : [...metrics, m])}
          >
            {METRICS[m].label}
          </button>
        )
      })}
    </div>
  )
}

// Dive profile chart, drawn with Recharts (https://recharts.org).
// metrics: the extra lines to draw over the depth profile, toggled by MetricChips above.
// An empty list draws the depth profile only.
// highlights: highlighted areas on the graph, like safety stop, ascent rate warnings, etc
// events: moments the dive computer logged, drawn as markers on the profile
export default function DiveProfileChart({ samples, highlights, events = [], metrics = [] }: {
  samples: Sample[]
  highlights: Highlight[]
  events?: ChartEvent[]
  metrics?: Metric[]
}) {

  const points: Point[] = samples.map((s) => {
    const p: Point = { seconds: s.t, min: s.t / 60, depth: s.depth_m }
    // Only the metrics being drawn go into the points, so the tooltip only shows those too
    for (const m of metrics) p[m] = METRICS[m].value(s)
    return p
  })

  // Calculate the deepest point in the sample list
  const deepest = points.reduce((a, b) => (b.depth > a.depth ? b : a))

  // Y-axis scale ticks (depth)
  const depthTicks = roundTicks(deepest.depth, deepest.depth > 30 ? 10 : 5)

  // Y-axis scale ticks for each extra metric that has any values.
  // Temperature keeps its whole-degree ticks, a degree of space above and below.
  // The others get evenly spaced "nice" ticks over their range
  const shown = metrics.flatMap((m) => {
    const values = points.flatMap((p) => (p[m] != null ? [p[m]] : []))
    if (values.length === 0) return []
    const ticks = m === 'temp'
      ? rangeTicks(Math.min(...values) - 1, Math.max(...values) + 1)
      : niceTicks(Math.min(...values), Math.max(...values))
    return [{ metric: m, ticks }]
  })

  // Only show right axist labels when a single metric is selected
  const showRightAxis = shown.length === 1

  // X-axis scale ticks (time)
  // Avoid a gap when the dive doesn't end nicely on a tick
  const lastMin = points[points.length - 1].min
  const timeTicks = roundTicks(lastMin, lastMin > 40 ? 10 : 5).filter((t) => t <= lastMin)

  return (

    <div className="dive-profile-chart">

      <ResponsiveContainer width="100%" height={280}>

        {/* The chart. Takes array of Points. ComposedChart mixes series types (Area + Line) */}
        <ComposedChart data={points} margin={{ top: 12, right: showRightAxis ? 0 : 16, bottom: 4, left: 0 }}>

          {/* Vertical + hoizontal grid lines enabled */}
          {/* Horizontal lines follow the depth axis ticks */}
          <CartesianGrid yAxisId="depth" vertical={true} horizontal={true}/>

          {/* X-axis definition */}
          {/* uses the 'min' key in Points type to define x-axis */}
          <XAxis
            dataKey="min"
            type="number"
            domain={[0, lastMin]}
            ticks={timeTicks}
            tickLine={false}
            height={44} // room for the title under the ticks
            label={{ value: 'Time (min)', position: 'insideBottom', className: 'axis-title' }}
          />

          {/* Depth axis (left). See 'Area' below for the values */}
          <YAxis
            yAxisId="depth"
            reversed
            domain={[0, depthTicks[depthTicks.length - 1]]}
            ticks={depthTicks}
            interval={0}
            tickLine={false}
            axisLine={false}
            width={48}
            label={{ value: 'Depth (m)', angle: -90, position: 'insideLeft', textAnchor: 'middle', className: 'axis-title' }}
          />

          {/* Extra metric axes (right). One per metric that's on */}
          {/* Only drawn when there's just one selected (see showRightAxis) */}
          {/* Title and ticks are in the line's colour */}
          {shown.map(({ metric, ticks }) => (
            <YAxis
              key={metric}
              yAxisId={metric}
              orientation="right"
              hide={!showRightAxis}
              domain={[ticks[0], ticks[ticks.length - 1]]}
              ticks={ticks}
              interval={0}
              tick={{ className: `${metric}-tick` }}
              tickFormatter={METRICS[metric].tick}
              tickLine={false}
              axisLine={false}
              width={52}
              label={{ value: METRICS[metric].axisTitle, angle: 90, position: 'insideRight', textAnchor: 'middle', className: `axis-title ${metric}-tick` }}
            />
          ))}

          {/* Hover tooltip on the chart which displays dive profile information for a specific point */}
          <Tooltip content={(props) => <DiveTooltip {...props} metrics={metrics} highlights={highlights} events={events} diveSeconds={points[points.length - 1].seconds} deepestSeconds={deepest.seconds} />} />

          {/* Highlights on the graph */}
          {highlights.map((highlight, index) => (
            <ReferenceArea
              key={index}
              yAxisId="depth"
              x1={highlight.start / 60}
              x2={highlight.end / 60}
              zIndex={-50}
              className={`highlight ${highlight.kind} ${highlight.level}`}
            />
          ))}

          {/* The profile chart itself*/}
          <Area
            yAxisId="depth"
            type="monotone"
            dataKey="depth"
            strokeWidth={2}
            dot={false}
            activeDot={{ r: 6 }}
            isAnimationActive={true}
          />

          {/* Extra metric lines */}
          {shown.map(({ metric }) => (
            <Line
              key={metric}
              yAxisId={metric}
              type="monotone"
              dataKey={metric}
              strokeWidth={1.5}
              dot={false}
              activeDot={false}
              connectNulls
              className={`${metric}-line`}
            />
          ))}

          {/* Dive computer events */}
          {events.map((event, index) => {
            const point = pointAt(points, event.seconds)
            return (
              <ReferenceDot
                key={index}
                yAxisId="depth"
                x={point.min}
                y={point.depth}
                r={5}
                className="event-dot"
              />
            )
          })}

          {/* Deepest point dot. Following the depth line because that's the most relevant and will always be displayed */}
          <ReferenceDot
            yAxisId="depth"
            x={deepest.min}
            y={deepest.depth}
            r={4}
            className="depth-max"
            label={{ value: `${deepest.depth.toFixed(1)} m`, position: 'bottom', className: 'depth-max-label' }}
          />
        </ComposedChart>
      </ResponsiveContainer>

      {/* Warnings and critical alerts for this dive, under the chart */}
      <DiveAlerts highlights={highlights} />
    </div>
  )
}

// The point closest in time, to put an event's marker on the profile
function pointAt(points: Point[], seconds: number): Point {
  return points.reduce((a, b) => (Math.abs(b.seconds - seconds) < Math.abs(a.seconds - seconds) ? b : a))
}

// How close the hovered point has to be for the tooltip to show an event
const EVENT_TOOLTIP_SHARE = 0.015
const EVENT_TOOLTIP_MIN_S = 3

// Returns an array of the tick values for an axis
function roundTicks(max: number, step: number) {

  // Inputs:
  // max is the max expected value in the char
  // step is the size of the step between each tick

  // Calculate the end tick, which encompases max cleanly
  const end = Math.max(step, Math.ceil(max / step) * step)

  // Push zero through end to the array, iterating by the size of the step
  const ticks: number[] = []
  for (let v = 0; v <= end; v += step) ticks.push(v)

  return ticks
}

// Ticks for an axis that doesn't start at 0 (temperature): whole numbers from just below min
// to just above max, spaced so there are about 3-5 of them
function rangeTicks(min: number, max: number) {
  const span = max - min
  const step = span <= 4 ? 1 : span <= 10 ? 2 : 5
  const start = Math.floor(min / step) * step
  const end = Math.ceil(max / step) * step
  const ticks: number[] = []
  for (let v = start; v <= end; v += step) ticks.push(v)
  return ticks
}

// Ticks for any range, at a "nice" step (1, 2 or 5 times a power of ten) aiming for 4 gaps
// Tank pressure range 60-200 bar, then step 50 (50, 100, 150, 200) 
// PPO2 range is 0.21-1.1, then step 0.2 (0.2 ... 1.2)
function niceTicks(min: number, max: number) {

  const span = Math.max(max - min, 1e-6) // a flat line still gets one step
  const rough = span / 4
  const power = 10 ** Math.floor(Math.log10(rough))
  const step = [1, 2, 5, 10].map((m) => m * power).find((s) => s >= rough)!
  const start = Math.floor(min / step) * step
  const end = Math.ceil(max / step) * step
  const ticks: number[] = []
  
  for (let i = 0; start + i * step <= end + step / 2; i++) {
    ticks.push(Number((start + i * step).toFixed(6)))
  }

  return ticks
}

// Hover tooltip for dive profile data at a specific point
function DiveTooltip({ active, payload, metrics, highlights, events, diveSeconds, deepestSeconds }: TooltipContentProps & {
  metrics: Metric[]
  highlights: Highlight[]
  events: ChartEvent[]
  diveSeconds: number
  deepestSeconds: number
}) {

  if (!active || !payload?.length) return null

  const point = payload[0].payload as Point

  const minutes = Math.floor(point.seconds / 60)
  const seconds = point.seconds % 60
  const depth = point.depth.toFixed(1)

  const clockString = `${minutes}:${String(seconds).padStart(2, '0')}`

  // Highlights for this point
  const highlightsHere = highlights.filter((highlight) => point.seconds >= highlight.start && point.seconds <= highlight.end)

  // Dive computer events near this point
  const nearS = Math.max(EVENT_TOOLTIP_MIN_S, diveSeconds * EVENT_TOOLTIP_SHARE)
  const eventsHere = events.filter((event) => Math.abs(event.seconds - point.seconds) <= nearS)

  // Near the deepest point hover
  const nearDeepest = Math.abs(deepestSeconds - point.seconds) <= nearS

  return (
    <div className="chart-tooltip">
      <div className="muted">{clockString}</div>
      <div className="chart-tooltip-value">{depth} m</div>
      {/* Show all visible metrics int ooltip, colour coded to that particular metric*/}
      {metrics.map((metric) => {
        const value = point[metric]
        return value != null && <div key={metric} className={`${metric}-text`}>{METRICS[metric].tooltip(value)}</div>
      })}

      {/* Highlights for this point, and the max depth */}
      {(highlightsHere.length > 0 || nearDeepest) && (
        <div className="tooltip-highlights">
          {nearDeepest && (
            <div className="tooltip-highlight info">
              <MaxDepthIcon />
              Max depth reached
            </div>
          )}
          {highlightsHere.map((highlight, index) => (
            <div key={index} className={`tooltip-highlight ${highlight.kind} ${highlight.level}`}>
              {highlight.level !== 'ok' && <FlagIcon kind={highlight.kind} level={highlight.level} />}
              {highlight.note}
            </div>
          ))}
        </div>
      )}

      {/* What the dive computer logged */}
      {eventsHere.length > 0 && (
        <div className="tooltip-events">
          {eventsHere.map((event, index) => (
            <div key={index} className="tooltip-event">Dive computer: {event.note}</div>
          ))}
        </div>
      )}
    </div>
  )
}

// The max depth icon
function MaxDepthIcon() {
  return (
    <span className="flag-icon info" aria-hidden="true">
      <svg viewBox="0 0 24 24" style={{ strokeWidth: 2.6 }}><path d="M12 17V3" /><path d="m6 11 6 6 6-6" /><path d="M19 21H5" /></svg>
    </span>
  )
}
