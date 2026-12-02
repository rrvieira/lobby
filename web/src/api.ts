/** Leads to a service on the host the page is opened from, at port and path,
 *  or elsewhere, at url: one of the two. */
export interface Link {
  name: string
  description?: string
  port?: number
  /** Starts with /, after the port. */
  path?: string
  url?: string
  /** A path on the link's host, or a full URL, when the service's icon isn't
   *  /favicon.ico or /favicon.svg. */
  icon?: string
}

export interface Section {
  name: string
  /** In the file's order. */
  links: Link[]
}

/** The links file, as checked by the server. */
export interface Page {
  title?: string
  /** In the order they are shown. */
  sections: Section[]
}

export class ApiError extends Error {
  status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

/** Reads the links, which the server reads anew from its file each time. */
export async function fetchLinks(signal?: AbortSignal): Promise<Page> {
  const res = await fetch('/api/links', { signal })
  const text = await res.text()
  if (!res.ok) {
    let message = text.trim() || res.statusText
    try {
      message = (JSON.parse(text) as { error?: string }).error ?? message
    } catch {
      // Not a JSON error, e.g. from a proxy: keep the text.
    }
    throw new ApiError(res.status, message)
  }
  return JSON.parse(text) as Page
}
