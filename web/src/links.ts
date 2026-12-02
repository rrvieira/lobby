import type { Host, Link } from './api.ts'

/** A link as the page shows it. */
export interface Shown extends Link {
  href: string
  /** What the link's address shows: ":7878", or the host of a url. */
  address: string
  /** Where its icon may be, in order of preference. */
  icons: string[]
}

export interface ShownSection {
  name?: string
  links: Shown[]
}

export interface ShownHost {
  name?: string
  /** Where its links by port lead: its address, or the page's own host. */
  address: string
  sections: ShownSection[]
}

const collator = new Intl.Collator(undefined, { sensitivity: 'base', numeric: true })

/** The hosts, sections and links as shown on a page opened at location: the
 *  links whose name, description or address has every word of the query,
 *  alphabetically, in the sections and hosts that have any. */
export function show(hosts: Host[], query: string, location: Pick<Location, 'hostname'>): ShownHost[] {
  const words = fold(query).split(/\s+/).filter(Boolean)
  const shown: ShownHost[] = []
  for (const host of hosts) {
    const address = host.address ?? location.hostname
    const sections: ShownSection[] = []
    for (const section of host.sections) {
      const links = section.links
        .map((link) => toShown(link, address))
        .filter((link) => {
          const text = fold(`${link.name} ${link.description ?? ''} ${link.address}`)
          return words.every((word) => text.includes(word))
        })
        .sort((a, b) => collator.compare(a.name, b.name))
      if (links.length > 0) {
        sections.push({ name: section.name, links })
      }
    }
    if (sections.length > 0) {
      shown.push({ name: host.name, address, sections })
    }
  }
  return shown
}

function toShown(link: Link, hostname: string): Shown {
  let href: string
  let address: string
  if (link.port !== undefined) {
    // The services speak plain HTTP on their own ports, whatever this page
    // was opened with. URL drops the port when it is HTTP's own, 80.
    href = toHref(`http://${hostname}:${link.port}${link.path ?? ''}`)
    address = `:${link.port}`
  } else {
    href = link.url ?? ''
    address = hostOf(href)
  }
  return { ...link, href, address, icons: icons(link, href) }
}

function toHref(url: string): string {
  try {
    return new URL(url).href
  } catch {
    return url
  }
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
