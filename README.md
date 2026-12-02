# Lobby

Lobby is a home page for a home server: one page with a link to each of its services, grouped in sections, and a filter at the top to find one quickly. The links live in a JSON file, read every time the page loads, so a change to the file shows on the next reload, without a restart.

- **Hosts**, optionally: when the services run on more than one machine, each gets a panel, headed by its name and address, around its sections.
- **Sections** come in the order of the file, and the links in each alphabetically.
- **The filter** keeps the links whose name, description or address has every word typed, accents and case aside. It has the focus when the page opens, on a computer, so you can just start typing; `/` brings it back from anywhere. **Enter** opens the first link left, **Cmd/Ctrl+Enter** opens it in a new tab, and **Esc** clears the filter.
- **Links by port** lead to their host's address on that port, or, for a host without one, to the host the page was opened from: the same file works whether the server is reached by its IP address, by a name, or through a VPN.
- **Icons** are each service's own, which the browser fetches straight from it: `/favicon.ico`, else `/favicon.svg`, else the path the link names. Until one loads, and when none does, e.g. while the service is down, the link shows its initial.

> [!IMPORTANT]
> The web page has no authentication: it is meant for your local network.

## The links file

```json
{
  "title": "Home",
  "hosts": [
    {
      "name": "NAS",
      "sections": [
        {
          "name": "Media",
          "links": [
            { "name": "Plex", "description": "Movies and TV", "port": 32400, "path": "/web" },
            { "name": "Radarr", "description": "Movies", "port": 7878 }
          ]
        },
        {
          "name": "Network",
          "links": [
            { "name": "Router", "url": "http://192.168.1.1", "icon": "/favicon.png" }
          ]
        }
      ]
    },
    {
      "name": "Raspberry Pi",
      "address": "pi.lan",
      "sections": [
        { "links": [{ "name": "Pi-hole", "port": 80, "path": "/admin/" }] }
      ]
    }
  ]
}
```

| Field         | What                                                                                       |
| ------------- | ------------------------------------------------------------------------------------------ |
| `title`       | The page's title, `Lobby` when left out                                                    |
| `hosts`       | The machines, in the order shown, each with a `name`, unique, case aside, and its `sections` |
| `address`     | Optional, a host's name or IP address alone, which its links by port lead to. Without it, they lead to the host the page was opened from, the one Lobby runs on |
| `sections`    | A host's groups of links, in the order shown, each with its `links`                        |
| `name`        | A section's heading, optional and unique within its host; or a link's name, unique within its section |
| `description` | Optional, under the link's name                                                            |
| `port`        | A service on the link's host, over HTTP, optionally followed by `path`                     |
| `url`         | A full `http` or `https` address, for anything else; a link has a `port` or a `url`       |
| `icon`        | Optional: a path on the link's host, or a full URL, when its icon isn't at `/favicon.ico` or `/favicon.svg`. To find it, look for `<link rel="icon">` in the service's page |

For a single machine, `hosts` can be left out: a file of `sections` alone, at the top, shows them without a panel.

Fields Lobby doesn't know are an error, so that a misspelled one doesn't go unnoticed. When the file can't be read or has mistakes, the page lists them all, with the line and column of a JSON syntax error, until it is fixed.

## Getting started

### Docker Compose

```yaml
services:
  lobby:
    image: rrvieir4/lobby:latest
    container_name: lobby
    restart: unless-stopped
    user: "1000:1000"
    ports:
      - "7882:7882"
    environment:
      - TZ=Europe/Lisbon
    volumes:
      - ./lobby:/config:ro
    read_only: true
    cap_drop:
      - ALL
    security_opt:
      - no-new-privileges:true
```

Put the links in `./lobby/links.json`, readable by the `user` set. Mount the folder, not the file: an editor or `git pull` that replaces the file with a new one leaves a single-file mount on the old one. Then open `http://<host>:7882`.

To have the page at `http://<host>/`, put it behind a reverse proxy on port 80. On a Synology NAS, whose own web server takes port 80 to redirect to DSM, that is a reverse proxy rule of DSM's (Control Panel → Login Portal → Advanced → Reverse Proxy): source `HTTP`, a name the NAS is reached by as hostname, port `80`; destination `HTTP`, `localhost`, port `7882`. DSM refuses an IP address as the hostname, so the name has to come from your local DNS, such as a Pi-hole's Local DNS records; not a `.local` name, which Apple devices only look up by mDNS, which doesn't cross a VPN.

### Environment variables

| Variable     | Default                                            | What                       |
| ------------ | -------------------------------------------------- | -------------------------- |
| `LINKS_PATH` | `/config/links.json` in the image, else `links.json` | The links file             |
| `TZ`         | UTC                                                | Time zone of the logs      |

## Development

You need Go and Node.js.

```sh
make run     # build and run at http://localhost:7882, with links.example.json copied to links.json
make dev     # lobby on :7882, plus Vite on :5173 with live reload
make check   # tests and lint
make         # every task
```

`make image` builds the Docker image, and `make push IMAGE=<user>/lobby VERSION=1.0` publishes it. A `.env` file, from `.env.example`, sets the variables for `make run`, and `IMAGE`, `NAS` and `NAS_DIR` for `make push deploy`.

## License

[MIT](LICENSE)
