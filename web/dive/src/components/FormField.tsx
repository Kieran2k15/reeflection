import type { ReactElement } from 'react'

// A label above its input. Required ones get a * from the CSS
export default function Field({ label, required = false, children }: { label: string, required?: boolean, children: ReactElement }): ReactElement {
  return (
    <label className="form-field">
      <span className={required ? 'required' : undefined}>{label}</span>
      {children}
    </label>
  )
}
