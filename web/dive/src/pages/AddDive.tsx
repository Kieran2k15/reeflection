import type { ReactElement } from 'react'
import { useSearchParams } from 'react-router'
import ManualDiveForm from '../components/ManualDiveForm'
import UploadForm from '../components/UploadForm'

// The ways to add a dive, one tab each
const TABS = [
  { name: 'upload', label: 'Upload files' },
  { name: 'manual', label: 'Enter manually' },
] as const

type TabName = typeof TABS[number]['name']

// The Add dives page: upload files from a dive computer, or enter a dive by hand
export default function AddDive({ mapsKey }: { mapsKey: string }): ReactElement {

  // Which tab shows, in the address (?tab=manual) so a link or reload keeps it. Upload by default
  const [searchParams, setSearchParams] = useSearchParams()
  const tab: TabName = searchParams.get('tab') === 'manual' ? 'manual' : 'upload'

  return (
    <>
      <div className="page-head">
        <h1>Add dives</h1>
      </div>

      <div className="tabs" role="group" aria-label="Ways to add a dive">
        {TABS.map(({ name, label }) => (
          <button
            key={name}
            aria-pressed={tab === name}
            className={tab === name ? 'tab active' : 'tab'}
            onClick={() => setSearchParams(name === 'upload' ? {} : { tab: name }, { replace: true })}
          >
            {label}
          </button>
        ))}
      </div>

      {tab === 'upload' && <UploadForm />}

      {tab === 'manual' && <ManualDiveForm mapsKey={mapsKey} />}
    </>
  )
}
