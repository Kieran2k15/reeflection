import {
  Area,
  CartesianGrid,
  ComposedChart,
  Line,
  ReferenceDot,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
  type TooltipContentProps,
} from 'recharts'
import type { Sample } from '../api'


// One point on the chart. Recharts reads fields by name (dataKey="depth")
type Point = {
  seconds: number
  min: number // x axis
  depth: number // y axis
  temp?: number // second y axis (right)
}

// Dive profile chart, drawn with Recharts (https://recharts.org).
export default function DiveProfileChart({ samples }: { samples: Sample[] }) {

  const points: Point[] = samples.map((s) => ({
    seconds: s.t,
    min: s.t / 60,
    depth: s.depth_m,
    temp: s.temp_c,
  }))

  // Calculate the deepest point in the sample list
  const deepest = points.reduce((a, b) => (b.depth > a.depth ? b : a))

  // Y-axis scale ticks (depth)
  const depthTicks = roundTicks(deepest.depth, deepest.depth > 30 ? 10 : 5)

  // Y-axis scale ticks (temp)
  const temps = points.flatMap((p) => (p.temp != null ? [p.temp] : []))
  const hasTemp = temps.length > 0
  const tempTicks = hasTemp ? rangeTicks(Math.min(...temps) - 1, Math.max(...temps) + 1) : []

  // X-axis scale ticks (time)
  const timeTicks = roundTicks(points[points.length - 1].min, points[points.length - 1].min > 40 ? 10 : 5)

  return (
    
    <div className="dive-profile-chart">

      <ResponsiveContainer width="100%" height={280}>

        {/* The chart. Takes array of Points. ComposedChart mixes series types (Area + Line) */}
        <ComposedChart data={points} margin={{ top: 12, right: hasTemp ? 0 : 16, bottom: 0, left: 0 }}>

          {/* Vertical + hoizontal grid lines enabled */}
          {/* Horizontal lines follow the depth axis ticks */}
          <CartesianGrid yAxisId="depth" vertical={true} horizontal={true}/>

          {/* X-axis definition */}
          {/* uses the 'min' key in Points type to define x-axis */}
          <XAxis
            dataKey="min"
            type="number"
            domain={[0, timeTicks[timeTicks.length - 1]]}
            ticks={timeTicks}
            tickFormatter={(m: number, i: number) => (i === timeTicks.length - 1 ? `${m} min` : `${m}`)}
            tickLine={false}
          />

          {/* Depth axis (left). See 'Area' below for the values */}
          <YAxis
            yAxisId="depth"
            reversed
            domain={[0, depthTicks[depthTicks.length - 1]]}
            ticks={depthTicks}
            interval={0}
            tickFormatter={(d: number) => `${d} m`}
            tickLine={false}
            axisLine={false}
            width={48}
          />

          {/* Temperature axis (right) */}
          {hasTemp && (
            <YAxis
              yAxisId="temp"
              orientation="right"
              domain={[tempTicks[0], tempTicks[tempTicks.length - 1]]}
              ticks={tempTicks}
              interval={0}
              tick={{ className: 'temp-tick' }}
              tickFormatter={(t: number) => `${t}°`}
              tickLine={false}
              axisLine={false}
              width={40}
            />
          )}

          {/* Hover tooltip on the chart which displays dive profile information for a specific point */}
          <Tooltip content={(props) => <DiveTooltip {...props} />} />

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

          {/* Temperature line. Thinner than the profile, so depth stays the main thing */}
          {hasTemp && (
            <Line
              yAxisId="temp"
              type="monotone"
              dataKey="temp"
              strokeWidth={1.5}
              dot={false}
              activeDot={false}
              connectNulls // skip samples with no temperature instead of breaking the line
              className="temp-line"
            />
          )}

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
    </div>
  )
}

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

// Hover tooltip for dive profile data at a specific point
function DiveTooltip({ active, payload }: TooltipContentProps) {

  if (!active || !payload?.length) return null

  const p = payload[0].payload as Point

  const min = Math.floor(p.seconds / 60)
  const sec = p.seconds % 60
  const depth = p.depth.toFixed(1)
  const temp = p.temp != null ? Math.round(p.temp) : null

  const clockString = `${min}:${String(sec).padStart(2, '0')}`

  return (
    <div className="chart-tooltip">
      <div className="muted">{clockString}</div>
      <div className="chart-tooltip-value">{depth} m</div>
      {temp != null && <div className="muted">{temp} °C</div>}
    </div>
  )
}
