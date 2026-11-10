import { useId, type ReactElement } from 'react'

// Sparkles marking AI-generated content (e.g. a dive reflection): a big four-pointed star and a small one,
// in a teal gradient that follows the light/dark theme (--ai-start, --ai-end in styles.css)
export default function AiIcon({ size = 18 }: { size?: number }): ReactElement {

  // Each icon needs its own gradient ID, or several icons on a page would share the first one's
  const gradientId = useId()

  return (
    <svg className="ai-icon" width={size} height={size} viewBox="0 0 24 24" role="img" aria-label="AI-generated">
      <defs>
        <linearGradient id={gradientId} x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="var(--ai-start)" />
          <stop offset="1" stopColor="var(--ai-end)" />
        </linearGradient>
      </defs>

      {/* Big star, bottom left */}
      <path
        fill={`url(#${gradientId})`}
        d="M9.5 4c.5 4.2 2.3 6 6.5 6.5-4.2.5-6 2.3-6.5 6.5-.5-4.2-2.3-6-6.5-6.5 4.2-.5 6-2.3 6.5-6.5z"
        transform="translate(0 3)"
      />

      {/* Small star, top right */}
      <path
        fill={`url(#${gradientId})`}
        d="M18 2c.25 2.1 1.15 3 3.25 3.25-2.1.25-3 1.15-3.25 3.25-.25-2.1-1.15-3-3.25-3.25 2.1-.25 3-1.15 3.25-3.25z"
      />
    </svg>
  )
}
