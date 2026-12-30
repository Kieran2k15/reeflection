import { useEffect, useRef, useState, type ChangeEvent, type ReactElement } from 'react'
import { Link } from 'react-router'
import { createDive, scanLogbook } from '../api'
import { fieldsFromScan, newDiveFromFields, type ManualDiveFields } from '../dive-details/manualDive'
import { shrinkPhoto } from './photo'
import { useLeaveWarning } from '../shared/useLeaveWarning'
import ManualDiveForm from './ManualDiveForm'

// One scanned dive in the list
type ScannedRow = {
  scanKey: string
  scanUrl: string // the page's photo in memory, for the previews
  index: number // its place on the page, from 0
  fields: ManualDiveFields // as read, with any corrections made in its form
  savedId: string | null
}

// A dive in the list: which page, and where on it
type RowRef = { scanKey: string, index: number }

// Scan logbook tab: photos of pages, read by Claude, into one list of dives to check and save
export default function ScanLogbook({ mapsKey }: { mapsKey: string }): ReactElement {

  // Hidden file input, opened by the button
  const photoInput = useRef<HTMLInputElement>(null)

  // Reading the photos chosen: which one, of how many. null when not reading
  const [reading, setReading] = useState<{ page: number, of: number } | null>(null)

  // Errors from the last photos chosen
  const [errors, setErrors] = useState<string[]>([])

  // Pages with no dives on them
  const [emptyPages, setEmptyPages] = useState<string[]>([])

  // Every dive from the pages scanned so far, page by page
  const [rows, setRows] = useState<ScannedRow[]>([])

  // The dive being checked. null shows the list to pick from
  const [chosen, setChosen] = useState<RowRef | null>(null)

  // Adding every dive not saved yet: which one, of how many. null when not adding
  const [adding, setAdding] = useState<{ dive: number, of: number } | null>(null)

  // The dive being saved with its Save button
  const [savingOne, setSavingOne] = useState<RowRef | null>(null)

  // Unsaved dives: ask before leaving
  useLeaveWarning(rows.some((row) => !row.savedId), "Some scanned dives aren't saved yet. Leave anyway?")

  // Each page's photo in memory, by its key. Freed when leaving
  const scanUrls = useRef(new Map<string, string>())
  useEffect(() => {
    const urls = scanUrls.current
    return () => {
      urls.forEach((url) => URL.revokeObjectURL(url))
      urls.clear()
    }
  }, [])

  // Still showing: late answers are dropped after leaving
  const showing = useRef(true)
  useEffect(() => {
    showing.current = true
    return () => { showing.current = false }
  }, [])

  // Reads the photos one after another. One that fails is reported and the rest carry on
  async function handlePhotos(event: ChangeEvent<HTMLInputElement>): Promise<void> {

    const files = Array.from(event.target.files ?? [])
    event.target.value = '' // so the same photos can be chosen again after an error
    if (files.length === 0) return

    setErrors([])
    setEmptyPages([])

    // A first page with one dive opens it straight away
    const openIfOne = files.length === 1 && rows.length === 0

    for (const [position, file] of files.entries()) {
      setReading({ page: position + 1, of: files.length })

      // Which page, when there are several: its file name
      const which = files.length > 1 ? file.name : 'this page'
      try {
        if (!await addPage(file, openIfOne)) {
          setEmptyPages((current) => [...current, `No dives found on ${which}.`])
        }
      } catch (err) {
        setErrors((current) => [...current, `Couldn't read ${which}: ${(err as Error).message}`])
      }
      if (!showing.current) return
    }

    setReading(null)
  }

  // Shrinks, reads and lists one photo. false if it had no dives
  async function addPage(file: File, openIfOne: boolean): Promise<boolean> {

    const photo = await shrinkPhoto(file)
    const result = await scanLogbook(photo)
    if (!showing.current || result.dives.length === 0) return result.dives.length > 0

    // The same page scanned again keeps its photo
    let scanUrl = scanUrls.current.get(result.logbook_scan_key)
    if (!scanUrl) {
      scanUrl = URL.createObjectURL(photo)
      scanUrls.current.set(result.logbook_scan_key, scanUrl)
    }

    // Marked saved if saved from this photo before
    const pageRows: ScannedRow[] = result.dives.map((dive, index) => ({
      scanKey: result.logbook_scan_key, scanUrl, index, fields: fieldsFromScan(dive), savedId: result.saved_dive_ids[index] ?? null,
    }))

    // A page scanned again replaces its dives
    setRows((current) => [...current.filter((row) => row.scanKey !== result.logbook_scan_key), ...pageRows])

    if (openIfOne && pageRows.length === 1 && !pageRows[0].savedId) {
      setChosen({ scanKey: result.logbook_scan_key, index: 0 })
    }

    return true
  }

  // A dive saved: back to the list, where it's marked saved with a link to it
  function handleSaved(saved: RowRef, id: string): void {
    setRows((current) => current.map((row) => (isRow(row, saved) ? { ...row, savedId: id } : row)))
    setChosen(null)
  }

  // Corrections made in a dive's form, kept for when it's opened again or saved from the list
  function handleFieldsChange(changed: RowRef, fields: ManualDiveFields): void {
    setRows((current) => current.map((row) => (isRow(row, changed) ? { ...row, fields } : row)))
  }

  // Saves a dive as read, with any corrections. Problems go in the errors
  async function saveAsRead(row: ScannedRow): Promise<void> {
    const name = scannedDiveName(row.fields, rows.indexOf(row))

    const dive = newDiveFromFields(row.fields)
    if (typeof dive === 'string') {
      setErrors((current) => [...current, `${name} wasn't added: ${dive}, then save it.`])
      return
    }

    try {
      const id = await createDive({ ...dive, logbook_scan_key: row.scanKey, logbook_scan_index: row.index })
      setRows((current) => current.map((other) => (isRow(other, row) ? { ...other, savedId: id } : other)))
    } catch (err) {
      setErrors((current) => [...current, `Couldn't add ${name}: ${(err as Error).message}`])
    }
  }

  // The Save button on one dive: saved as read, staying on the list
  async function saveOne(row: ScannedRow): Promise<void> {
    setErrors([])
    setEmptyPages([])
    setSavingOne({ scanKey: row.scanKey, index: row.index })
    await saveAsRead(row)
    if (showing.current) setSavingOne(null)
  }

  // Add all: saves every unsaved dive as read, one after another
  async function addAll(): Promise<void> {

    const unsaved = rows.filter((row) => !row.savedId)
    setErrors([])
    setEmptyPages([])

    for (const [position, row] of unsaved.entries()) {
      setAdding({ dive: position + 1, of: unsaved.length })
      await saveAsRead(row)
      if (!showing.current) return
    }

    setAdding(null)
  }

  const unsavedCount = rows.filter((row) => !row.savedId).length
  const busy = reading !== null || adding !== null || savingOne !== null

  // Checking one dive
  const chosenRow = chosen && rows.find((row) => isRow(row, chosen))
  if (chosen && chosenRow) {
    return (
      <>
        {rows.length > 1 && (
          <button className="link-button back scan-back" onClick={() => setChosen(null)}>← Scanned dives</button>
        )}
        <ScanPreview url={chosenRow.scanUrl} />
        <ManualDiveForm
          key={`${chosen.scanKey}-${chosen.index}`}
          mapsKey={mapsKey}
          initial={chosenRow.fields}
          logbookScan={{ key: chosen.scanKey, index: chosen.index }}
          details
          onFieldsChange={(fields) => handleFieldsChange(chosen, fields)}
          onSaved={(id) => handleSaved(chosen, id)}
        />
      </>
    )
  }

  return (
    <section className="panel scan-logbook">

      {/* The dives from every page scanned, to check one at a time */}
      {rows.length > 0 && (
        <ul className="scan-dives">
          {rows.map((row, position) => {
            const name = scannedDiveName(row.fields, position)
            const problem = row.savedId ? null : saveProblem(row.fields)
            return (
              <li key={`${row.scanKey}-${row.index}`}>

                {/* Page thumbnail, then the name */}
                <span className="scan-dive-name">
                  <a href={row.scanUrl} target="_blank" rel="noreferrer" className="scan-thumb"
                    aria-label={`The logbook page ${name} is on (opens full size)`}>
                    <img src={row.scanUrl} alt="" />
                  </a>
                  <span>
                    {name}
                    {!row.savedId && <span className="scan-new">New</span>}
                  </span>
                </span>

                {/* Saved: a link to it (a new tab when there are others). Not yet: Edit details, and Save when nothing's missing */}
                {row.savedId
                  ? (
                    <span className="scan-status">
                      ✓ Saved ·{' '}
                      {rows.length > 1
                        ? <Link to={`/dives/${row.savedId}`} target="_blank" rel="noreferrer" aria-label={`Open ${name} in a new tab`}>Open ↗</Link>
                        : <Link to={`/dives/${row.savedId}`}>Open</Link>}
                    </span>
                  )
                  : (
                    <span className="scan-status">
                      {/* Missing something, ex. the date: reason on hover */}
                      {problem && (
                        <span className="scan-problem" role="img" aria-label={`Needs changes before saving: ${problem}`} title={problem}>
                          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                            <path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3M12 9v4M12 17h.01" />
                          </svg>
                        </span>
                      )}

                      <button className={problem ? 'button button-small' : 'button button-secondary button-small'}
                        onClick={() => setChosen({ scanKey: row.scanKey, index: row.index })}
                        aria-label={`Edit details of ${name}`} disabled={busy}>
                        Edit details
                      </button>
                      {!problem && (
                        <button className="button button-small" onClick={() => saveOne(row)} aria-label={`Save ${name}`} disabled={busy}>
                          {savingOne && isRow(row, savingOne) ? 'Saving...' : 'Save'}
                        </button>
                      )}
                    </span>
                  )}
              </li>
            )
          })}
        </ul>
      )}

      {emptyPages.map((message, position) => <p key={position} className="muted">{message}</p>)}

      {/* One or more photos. On a phone, image/* offers the camera */}
      <input ref={photoInput} type="file" accept="image/*" multiple onChange={handlePhotos} hidden />
      <div className="scan-actions">
        {unsavedCount > 0 && (
          <button className="button" onClick={addAll} disabled={busy}>
            {adding ? `Adding dive ${adding.dive} of ${adding.of}...` : `Add all ${unsavedCount}`}
          </button>
        )}
        <button className={unsavedCount > 0 ? 'button button-secondary' : 'button'} onClick={() => photoInput.current?.click()} disabled={busy}>
          {readingLabel(reading) ?? (rows.length > 0 || emptyPages.length > 0 ? 'Scan more pages' : 'Choose photos of pages')}
        </button>
      </div>

      {errors.length > 0 && (
        <div className="error" role="alert">
          {errors.map((message, position) => <p key={position}>{message}</p>)}
        </div>
      )}
    </section>
  )
}

// The photo button while reading, ex. "Reading page 2 of 5...". null when not reading
function readingLabel(reading: { page: number, of: number } | null): string | null {
  if (!reading) return null
  return reading.of > 1 ? `Reading page ${reading.page} of ${reading.of}...` : 'Reading the page...'
}

// Why a dive can't be saved as it is, or null
function saveProblem(fields: ManualDiveFields): string | null {
  const checked = newDiveFromFields(fields)
  return typeof checked === 'string' ? checked : null
}

// The same dive: same page, same place on it
function isRow(row: ScannedRow, ref: RowRef): boolean {
  return row.scanKey === ref.scanKey && row.index === ref.index
}

// The page, to check values against. Opens full size
function ScanPreview({ url }: { url: string }): ReactElement {
  return (
    <a href={url} target="_blank" rel="noreferrer" className="scan-preview">
      <img src={url} alt="The logbook page read (opens full size)" />
    </a>
  )
}

// ex. "Dive 2 · 2026-12-11 · Koh Bon". The date stays a string: through Date it can shift a day
function scannedDiveName(fields: ManualDiveFields, position: number): string {
  const parts = [`Dive ${position + 1}`]
  if (fields.date) parts.push(fields.date)
  if (fields.site.trim()) parts.push(fields.site.trim())
  return parts.join(' · ')
}
