import { useEffect, useRef, type MouseEvent, type ReactNode } from 'react'

// Confirmation dialog, instead of using browser default
export default function ConfirmDialog({
  open,
  title,
  children,
  confirmLabel = 'OK',
  danger = false,
  busy = false,
  confirmDisabled = false,
  closeOnClickAway = false,
  onConfirm,
  onCancel,
}: {
  open: boolean
  title: string
  children?: ReactNode // details shown under the title, set by caller
  confirmLabel?: string
  danger?: boolean // Toggles button style
  busy?: boolean // busy/in progress state
  confirmDisabled?: boolean
  closeOnClickAway?: boolean
  onConfirm: () => void
  onCancel: () => void
}) {

  const ref = useRef<HTMLDialogElement>(null)

  // Whether the last mouse press was outside the dialog
  const pressedOutside = useRef(false)

  function isOutside(event: MouseEvent<HTMLDialogElement>): boolean {
    const box = event.currentTarget.getBoundingClientRect()
    const inside = event.clientX >= box.left && event.clientX <= box.right && event.clientY >= box.top && event.clientY <= box.bottom
    return event.target === event.currentTarget && !inside
  }

  // <dialog> is opened and closed by calling its methods, so keep it in step with `open`
  useEffect(() => {
    const dialog = ref.current
    if (!dialog) return
    if (open && !dialog.open) dialog.showModal()
    if (!open && dialog.open) dialog.close()
  }, [open])

  return (
    <dialog
      ref={ref}
      className="dialog"
      // Esc: the browser fires "cancel". Stop it closing the dialog itself, the parent decides
      onCancel={(e) => { e.preventDefault(); if (!busy) onCancel() }}
      onMouseDown={(e) => { pressedOutside.current = isOutside(e) }}
      onClick={(e) => {
        if (closeOnClickAway && !busy && pressedOutside.current && isOutside(e)) onCancel()
      }}
    >
      <h2>{title}</h2>

      {/* Body of the dialog, set by caller */}
      {children && <div className="dialog-body">{children}</div>}

      <div className="dialog-actions">

        {/* Cancel button, calls onCancel */}
        <button className="button button-secondary" onClick={onCancel} disabled={busy}>Cancel</button>

        {/* Cancel button, calls onConfirm. Shows as red if danger is set */}
        <button className={danger ? 'button button-danger' : 'button'} onClick={onConfirm} disabled={busy || confirmDisabled} autoFocus>
          {busy ? 'Working...' : confirmLabel}
        </button>
        
      </div>
    </dialog>
  )
}
