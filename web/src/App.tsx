import { DoorOpen, Search, X } from 'lucide-react'
import { useEffect, useMemo, useRef, useState, type KeyboardEvent as ReactKeyboardEvent } from 'react'
import { fetchLinks, type Page } from './api.ts'
import { show, type Shown, type ShownHost, type ShownSection } from './links.ts'

type State = { status: 'loading' } | { status: 'ready'; page: Page } | { status: 'failed'; error: string }

export default function App() {
  const [state, setState] = useState<State>({ status: 'loading' })
  const [query, setQuery] = useState('')
  const input = useRef<HTMLInputElement>(null)

  useEffect(() => {
    const ctrl = new AbortController()
    fetchLinks(ctrl.signal).then(
      (page) => setState({ status: 'ready', page }),
      (err: unknown) => {
        if (!ctrl.signal.aborted) {
          setState({ status: 'failed', error: err instanceof Error ? err.message : String(err) })
        }
      },
    )
    return () => ctrl.abort()
  }, [])

  const title = (state.status === 'ready' && state.page.title) || 'Lobby'
  useEffect(() => {
    document.title = title
  }, [title])

  const hosts = useMemo(
    () => (state.status === 'ready' ? show(state.page.hosts, query, window.location) : []),
    [state, query],
  )
  // What Enter opens.
  const first = query.trim() ? hosts[0]?.sections[0]?.links[0] : undefined

  useEffect(() => {
    // On a phone, focusing it would cover half the page with the keyboard.
    if (window.matchMedia('(hover: hover) and (pointer: fine)').matches) {
      input.current?.focus()
    }
    // "/" focuses the filter from anywhere on the page, as on many sites.
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== '/' || e.metaKey || e.ctrlKey || e.altKey || document.activeElement === input.current) {
        return
      }
      e.preventDefault()
      input.current?.focus()
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [])

  function onKeyDown(e: ReactKeyboardEvent<HTMLInputElement>) {
    if (e.key === 'Escape') {
      if (query) {
        setQuery('')
      } else {
        e.currentTarget.blur()
      }
    } else if (e.key === 'Enter' && first) {
      if (e.metaKey || e.ctrlKey) {
        window.open(first.href, '_blank', 'noopener')
      } else {
        window.location.assign(first.href)
      }
    }
  }

  return (
    <div className="app">
      <header className="topbar">
        <div className="brand">
          <DoorOpen size={20} aria-hidden />
          <h1>{title}</h1>
        </div>
        <div className="filter">
          <Search size={16} aria-hidden />
          <input
            ref={input}
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={onKeyDown}
            placeholder="Filter"
            aria-label="Filter the links"
            autoComplete="off"
            autoCapitalize="off"
            spellCheck={false}
            enterKeyHint="go"
          />
          {query ? (
            <button
              type="button"
              className="clear"
              aria-label="Clear the filter"
              onClick={() => {
                setQuery('')
                input.current?.focus()
              }}
            >
              <X size={15} />
            </button>
          ) : (
            <kbd className="hint" title="Press / to filter">
              /
            </kbd>
          )}
        </div>
      </header>

      <main>
        {state.status === 'failed' && (
          <div className="notice" role="alert">
            <strong>The links can't be shown</strong>
            <pre>{state.error}</pre>
          </div>
        )}
        {state.status === 'ready' && hosts.length === 0 && (
          <p className="empty">
            {query.trim() ? <>Nothing matches “{query.trim()}”.</> : 'No links yet: add them to the links file.'}
          </p>
        )}
        {hosts.map((host, i) =>
          host.name ? (
            <HostPanel key={host.name} host={host} first={first} />
          ) : (
            // A file of sections alone: no panel around them.
            <Sections key={i} sections={host.sections} first={first} />
          ),
        )}
      </main>
    </div>
  )
}

function HostPanel({ host, first }: { host: ShownHost; first?: Shown }) {
  return (
    <section className="host" aria-label={host.name}>
      <header className="host-header">
        <h2>{host.name}</h2>
        <span className="host-address">{host.address}</span>
      </header>
      <Sections sections={host.sections} first={first} />
    </section>
  )
}

function Sections({ sections, first }: { sections: ShownSection[]; first?: Shown }) {
  return (
    <div className="sections">
      {sections.map((section, i) => (
        <section key={section.name ?? i} className="section" aria-label={section.name}>
          {section.name && <h3>{section.name}</h3>}
          <ul className="links">
            {section.links.map((link) => (
              <li key={link.name}>
                <LinkCard link={link} first={link === first} />
              </li>
            ))}
          </ul>
        </section>
      ))}
    </div>
  )
}

function LinkCard({ link, first }: { link: Shown; first: boolean }) {
  return (
    <a className={first ? 'link first' : 'link'} href={link.href} title={link.description}>
      <LinkIcon key={link.icons.join(' ')} name={link.name} icons={link.icons} />
      <span className="link-text">
        <span className="link-name">{link.name}</span>
        {link.description && <span className="link-description">{link.description}</span>}
      </span>
      {first ? (
        <kbd className="hint" title="Enter opens it">
          ↵
        </kbd>
      ) : (
        <span className="link-address">{link.address}</span>
      )}
    </a>
  )
}

/** The service's own icon, fetched by the browser straight from it, or else
 *  the initial of its name: until one loads, and when none does, e.g. while
 *  the service is down. */
function LinkIcon({ name, icons }: { name: string; icons: string[] }) {
  const [index, setIndex] = useState(0)
  const [loaded, setLoaded] = useState(false)
  const src = icons[index]
  return (
    <span className="link-icon" aria-hidden>
      {!loaded && <span className="initial">{Array.from(name)[0]?.toUpperCase()}</span>}
      {src && (
        <img
          key={src}
          src={src}
          alt=""
          hidden={!loaded}
          onLoad={() => setLoaded(true)}
          // A service that answers every path with its page, as an SPA does,
          // gets here too: HTML isn't an image.
          onError={() => setIndex((i) => i + 1)}
        />
      )}
    </span>
  )
}
