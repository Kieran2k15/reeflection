import { Bar, BarChart, LabelList, ResponsiveContainer, Tooltip, XAxis, type TooltipContentProps } from 'recharts'
import type { MonthCount } from '../api'
import { formatMonth } from '../shared/format'

// Small bar chart of dives per month, from the API's summary (last 12 months, oldest first).
// Each bar has its count on top, so there's no y axis. Months are one letter ("M") to fit a narrow column; the tooltip has the full name
export default function DivesByMonthChart({ months }: { months: MonthCount[] }) {
  return (
    <div className="dives-by-month-chart">
      <ResponsiveContainer width="100%" height={100}>
        <BarChart data={months} margin={{ top: 16, right: 0, bottom: 0, left: 0 }}>
          <XAxis dataKey="month" tickFormatter={(month: string) => formatMonth(month)[0]} tickLine={false} interval={0} />
          <Tooltip content={MonthTooltip} />
          <Bar dataKey="dive_count" radius={[2, 2, 0, 0]} maxBarSize={24}>
            <LabelList dataKey="dive_count" position="top" formatter={(count) => (count ? count : '')} />
          </Bar>
        </BarChart>
      </ResponsiveContainer>
    </div>
  )
}

// "Mar 2026" and "4 dives"
function MonthTooltip({ active, payload }: TooltipContentProps) {

  if (!active || !payload?.length) {
    return null
  }

  const { month, dive_count } = payload[0].payload as MonthCount

  return (
    <div className="chart-tooltip">
      <div className="muted">{formatMonth(month, true)}</div>
      <div className="chart-tooltip-value">{dive_count} {dive_count === 1 ? 'dive' : 'dives'}</div>
    </div>
  )
}
