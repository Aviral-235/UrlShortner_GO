# URL Shortener in Go

A backend service that turns long URLs into short codes, redirects visitors to the original link, and counts clicks. Built with Go, gorilla/mux, and MongoDB Atlas, and deployed on Render.

**Live demo:** https://urlshortner-go.onrender.com/

> The live demo runs on a free hosting plan, so the first request after a quiet period can take around 30 seconds while the server wakes up. Later requests are fast.

## Features

- **Shorten** any valid `http` or `https` URL into a random 6-character code
- **Custom aliases:** choose your own short code, with a `409 Conflict` if it is already taken
- **Redirect** short codes to the original URL (HTTP 302)
- **Click analytics:** every redirect increments a counter, and a stats endpoint reports it
- **Guaranteed unique codes** using a unique database index, with automatic retry on collisions
- **Input validation** with clear status codes (400, 404, 409, 500)
- **Request timeouts** on every database call so a slow database can't hang the server
- **Deployed** with configuration read from environment variables
- **Web page** to create links and check click counts, served by the same Go server
## Tech stack

| Concern | Choice |
|---|---|
| Language | Go |
| Router | [gorilla/mux](https://github.com/gorilla/mux) |
| Database | MongoDB Atlas, using the official Go driver v2 |
| Configuration | Environment variables via [godotenv](https://github.com/joho/godotenv) |
| Hosting | [Render](https://render.com) (free web service) |

## API

| Method | Path | Description |
|---|---|---|
| `GET` | `/` | Welcome message |
| `POST` | `/shortenUrl` | Create a short link with a random code |
| `POST` | `/shortenUrlWithAlias` | Create a short link with a custom alias |
| `GET` | `/redirectUrl/{id}` | Redirect to the original URL and count the click |
| `GET` | `/statsUrl/{id}` | Get details and click count for a code |

The examples below use the live deployment. To try them against your own local copy, replace `https://urlshortner-go.onrender.com` with `http://localhost:8080`.

> The multi-line `curl` commands use `\` for line continuation, which works in Git Bash, macOS, and Linux terminals. In Windows PowerShell, put each command on a single line instead.

### Create a short link (random code)

```bash
curl -X POST https://urlshortner-go.onrender.com/shortenUrl \
  -H "Content-Type: application/json" \
  -d '{"urlid": "https://go.dev"}'
```

Response:

```json
{"responseid": "aB3xK9"}
```

Invalid input (bad JSON, an empty string, or a non-http(s) URL such as `hello` or `ftp://...`) returns `400 Bad Request`.

### Create a short link with a custom alias

```bash
curl -X POST https://urlshortner-go.onrender.com/shortenUrlWithAlias \
  -H "Content-Type: application/json" \
  -d '{"urlid": "https://go.dev", "alias": "golang"}'
```

Response:

```json
{"responseid": "golang"}
```

If the alias is already in use, the server returns `409 Conflict`.

### Follow a short link

```bash
curl -i https://urlshortner-go.onrender.com/redirectUrl/<code>
```

Replace `<code>` with a code returned by one of the commands above. Returns `302 Found` with a `Location` header pointing to the original URL. An unknown code returns `404 Not Found`. You can also open the link directly in a browser.

### Get stats

```bash
curl https://urlshortner-go.onrender.com/statsUrl/<code>
```

Response:

```json
{
  "code": "aB3xK9",
  "long_url": "https://go.dev",
  "clicks": 3,
  "created_at": "2026-12-10T06:13:04.398Z"
}
```

## Getting started (run it locally)

### Prerequisites

- Go (the version in `go.mod` or newer)
- A MongoDB Atlas cluster (the free tier works), with your IP address allowed under **Network Access**

### Setup

```bash
git clone https://github.com/Aviral-235/UrlShortner_GO.git
cd UrlShortner_GO
```

Create a `.env` file in the project root:

```
connectionString=mongodb+srv://<user>:<password>@<cluster>.mongodb.net/
```

Do not wrap the value in `const` or quotes, and keep the file out of version control (it is already listed in `.gitignore`).

### Run

```bash
go run .
```

The server starts on `http://localhost:8080`. On startup it connects to MongoDB, pings it, and creates the unique index on `code`, so a bad connection fails immediately with a clear error. The port comes from the `PORT` environment variable and defaults to 8080.

## Deployment

The app is deployed as a Render web service connected to this GitHub repository, so every push to `main` builds and deploys automatically.

| Setting | Value |
|---|---|
| Language | Go |
| Build command | `go build -o app` |
| Start command | `./app` |
| Environment variable | `connectionString` (the MongoDB Atlas connection string) |

Notes:

- Render provides the `PORT` variable automatically, and the server reads it at startup
- Secrets are set in the hosting dashboard, never committed to the repository
- Atlas must accept connections from the hosting provider. This project uses a dedicated database user with read and write access to a single database, and a strong password.

## Project structure

```
.
├── main.go          # loads config, connects to MongoDB, creates the index, starts the server
├── router/          # route definitions
├── controller/      # HTTP handlers and helpers (validation, code generation)
└── model/           # request, response, and database structs
```

Dependencies point one way: `main` imports `router`, `router` imports `controller`, and `controller` imports `model`.

## Design decisions

- **302 instead of 301 for redirects.** Browsers cache 301s permanently, which would skip the server on repeat visits and stop clicks from being counted.
- **Random base62 codes, 6 characters.** That gives 62^6 (about 56 billion) possible codes, so collisions are rare.
- **Unique index plus retry.** Rather than checking whether a code exists before inserting (which can race), the unique index on `code` makes MongoDB reject duplicates. For random codes, the handler retries up to 3 times with a fresh code when it sees a duplicate-key error.
- **Aliases are just codes.** A custom alias is stored in the same `code` field, so redirects, stats, and the unique index all work without special cases. A taken alias returns `409` and is not retried, because the user chose that exact value.
- **Click counting runs in a goroutine.** The redirect doesn't wait for the database write. The goroutine uses its own context with a timeout, because the request's context is cancelled as soon as the handler returns.
- **`$inc` for the counter.** The increment happens atomically inside MongoDB, so concurrent clicks are all counted without needing a mutex in the application.
- **Contexts with timeouts on every database call.** Database failures become `500` responses instead of crashing the server or hanging requests.
- **Configuration from the environment.** The connection string and port are never hardcoded, which is what makes the same code run locally and in production.

## Known limitations

- A click can be lost if the server shuts down while a counting goroutine is still running (no graceful shutdown yet)
- No authentication, so anyone can create links
- No rate limiting
- No automated tests yet


## Roadmap

- [x] Custom aliases
- [x] Deployment
- [x] Simple web page to create and test links
- [ ] Graceful shutdown that waits for in-flight click updates
- [ ] Link expiry dates
- [ ] Unit and integration tests

## What I learned building this

- Structuring a Go project into packages and using exported names across them
- Building a REST API with `net/http` and gorilla/mux, including JSON decoding and status codes
- Working with MongoDB from Go: inserts, queries, `$inc` updates, and unique indexes
- Using `context` for timeouts and cancellation, and why a background goroutine needs its own
- Handling errors with `errors.Is` and checking driver-specific errors such as duplicate keys
- Keeping secrets out of source control, and configuring an app through environment variables
- Deploying a Go service to a hosting platform and connecting it to a cloud database
