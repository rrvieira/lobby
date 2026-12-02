import type { Link, Section } from './api.ts'

/** A link as the page shows it. */
export interface Shown extends Link {
  href: string
  /** What the link's address shows: ":7878", or the host of a url. */
  address: string
  /** Where its icon may be, in order of preference. */
  icons: string[]
}

export interface ShownSection {
  name: string
  links: Shown[]
}

const collator = new Intl.Collator(undefined, { sensitivity: 'base', numeric: true })

/** The sections and links as shown on a page opened at location, which
 *  links by port lead to: those whose name, description or address has every
 *  word of the query, alphabetically, in the sections that have any. */
export function show(sections: Section[], query: string, location: Pick<Location, 'hostname'>): ShownSection[] {
  const words = fold(query).split(/\s+/).filter(Boolean)
  const shown: ShownSection[] = []
  for (const section of sections) {
    const links = section.links
      .map((link) => toShown(link, location))
      .filter((link) => {
        const text = fold(`${link.name} ${link.description ?? ''} ${link.address}`)
        return words.every((word) => text.includes(word))
      })
      .sort((a, b) => collator.compare(a.name, b.name))
    if (links.length > 0) {
      shown.push({ name: section.name, links })
    }
  }
  return shown
}

function toShown(link: Link, location: Pick<Location, 'hostname'>): Shown {
  let href: string
  let address: string
  if (link.port !== undefined) {
    // The services speak plain HTTP on their own ports, whatever this page
    // was opened with.
    href = `http://${location.hostname}:${link.port}${link.path ?? ''}`
    address = `:${link.port}`
  } else {
    href = link.url ?? ''
    address = hostOf(href)
  }
  return { ...link, href, address, icons: icons(link, href) }
}

function icons(link: Link, href: string): string[] {
  let origin: string
  try {
    origin = new URL(href).origin
  } catch {
    return []
  }
  if (link.icon) {
    return [link.icon.startsWith('/') ? origin + link.icon : link.icon]
  }
  return [`${origin}/favicon.ico`, `${origin}/favicon.svg`]
}

function hostOf(url: string): string {
  try {
    return new URL(url).host
  } catch {
    return url
  }
}

/** Lowercases s and drops its accents, so that "medias" finds "Mídias". */
function fold(s: string): string {
  return s.normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase()
}
