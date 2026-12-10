# PRD: URL Shortener in Go

Product requirements and learning plan for a backend-focused Go project.

## 1. Overview

A URL shortener is a web service that turns a long URL into a short link (like `short.ly/aB3x9Kq`) and redirects anyone who opens the short link to the original page. Users can sign up, manage their links, and see how many people clicked them.

This project is built as a portfolio piece and a learning vehicle. The product is deliberately simple to explain, while the engineering underneath it (concurrency, caching, auth, testing, deployment) is what makes it valuable for backend interviews.

**One-line pitch:** A production-style, authenticated URL shortening service with fast redirects, asynchronous click analytics, and Redis caching, written in idiomatic Go.

## 2. Problem and Goals

### Problem

Long URLs are hard to share, ugly in messages, and give no visibility into how many people used them.

### Product goals

- Shorten any valid http/https URL into a short, unique code
- Redirect quickly and reliably
- Let registered users manage their own links
- Give users basic analytics: total clicks, clicks over time, top referrers

### Learning goals (the real purpose)

- Build a layered Go backend that is easy to test and maintain
- Use Go's concurrency in a realistic, justified way
- Work with PostgreSQL and Redis from Go
- Practice production habits: config, logging, graceful shutdown, tests, Docker, CI, deployment
- Be able to explain every design decision in an interview

## 3. Non-goals

To keep scope under control, the following are out of scope for the first version:

- A frontend UI (the API is the product; a minimal page can come later)
- Payments, teams, or organizations
- Custom domains
- Link previews, malware scanning, or abuse detection
- Multi-region or horizontally scaled infrastructure (we discuss it, we don't build it)

## 4. Users

| User | What they want |
| --- | --- |
| Anonymous visitor | Open a short link and land on the right page, fast |
| Registered user | Create, list, delete links; pick custom aliases; see click stats |
| You (the developer) | A project with depth to talk about in interviews |

## 5. Functional Requirements

Priority key: **P0** must have, **P1** should have, **P2** stretch.

### 5.1 Core shortening (P0)

- FR-1: `POST /api/shorten` accepts a long URL and returns a short code and full short URL
- FR-2: URLs are validated: scheme must be http or https, host must be non-empty, and length is capped (e.g. 2048 chars)
- FR-3: Codes are 7-character base62 strings generated with `crypto/rand`
- FR-4: Code collisions are detected by a database unique constraint and retried a limited number of times
- FR-5: `GET /{code}` responds with a 302 redirect to the long URL, or 404 if the code does not exist or has expired

### 5.2 Users and auth (P0)

- FR-6: Users can register and log in with email and password (passwords hashed with bcrypt)
- FR-7: Login returns a JWT access token; protected routes require it
- FR-8: Links created while authenticated belong to that user
- FR-9: Users can list their links and delete their own links only
- FR-10: Authenticated users can request a custom alias; a taken alias returns 409 Conflict (P1)
- FR-11: Links can have an optional expiry time (P1)

### 5.3 Click analytics (P0)

- FR-12: Every successful redirect records a click event: code, timestamp, referrer, user agent, and IP
- FR-13: Recording a click must never slow down or block the redirect
- FR-14: `GET /api/links/{code}/stats` returns total clicks, clicks per day, and top referrers (owner only)

### 5.4 Platform behavior (P0/P1)

- FR-15: Request logging, panic recovery, and rate limiting are applied as middleware (P0)
- FR-16: Redirect lookups are served from a Redis cache when possible (P1)
- FR-17: The server shuts down gracefully, finishing in-flight requests and flushing pending click events (P0)

## 6. API Summary

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| POST | `/api/auth/register` | No | Create an account |
| POST | `/api/auth/login` | No | Get a JWT |
| POST | `/api/shorten` | Optional | Create a short link |
| GET | `/api/links` | Yes | List my links |
| DELETE | `/api/links/{code}` | Yes | Delete one of my links |
| GET | `/api/links/{code}/stats` | Yes | Click analytics for my link |
| GET | `/{code}` | No | Redirect to the long URL |
| GET | `/healthz` | No | Health check |

Error responses use a consistent JSON shape, e.g. `{"error": "url is invalid"}`, with correct status codes (400, 401, 403, 404, 409, 429, 500).

## 7. Data Model

**users**: id, email (unique), password\_hash, created\_at

**urls**: id, code (unique, indexed), long\_url, user\_id (nullable, FK), created\_at, expires\_at (nullable)

**clicks**: id, url\_id (FK, indexed), clicked\_at, referrer, user\_agent, ip

Key design point: the unique index on `urls.code` is what makes lookups fast and collisions safe.

## 8. Architecture

The code is organized in layers, each depending on the one below through interfaces:

1. **Handler layer**: HTTP only. Parses requests, calls services, writes responses.
2. **Service layer**: business rules (validation, code generation, ownership checks).
3. **Repository layer**: all SQL and cache access, behind interfaces.

**Redirect flow:** request arrives, middleware runs, cache is checked, database is queried on a miss, a click event is pushed onto a buffered channel, and the 302 is returned immediately. A background worker batches click events and writes them to Postgres.

**Project layout:**

```
cmd/server/          entry point
internal/handler/    HTTP layer
internal/service/    business logic
internal/repository/ Postgres and Redis
internal/config/     env-based configuration
migrations/          SQL migrations
```

## 9. Non-Functional Requirements

- **Performance:** redirects should be fast; target a measurable improvement from caching and record benchmark numbers (before and after) in the README
- **Reliability:** graceful shutdown, DB timeouts via `context`, no panics reaching the client
- **Security:** bcrypt, JWT expiry, parameterized queries only, rate limiting, input validation, no secrets in the repo
- **Testability:** service logic is unit-tested with mocked repositories; handlers use `httptest`; critical paths have integration tests against a real Postgres
- **Operability:** structured logs (`log/slog`), health endpoint, config through environment variables

## 10. Tech Stack

| Concern | Choice |
| --- | --- |
| Language | Go |
| Router | mux |
| Database | PostgreSQL via pgx |
| Cache | Redis |
| Auth | JWT + bcrypt |
| Logging | log/slog |
| Containers | Docker, docker-compose |
| CI | GitHub Actions |
| Deployment | Railway, Render, or Fly.io |

## 11. What You Will Learn

| Skill | Where it shows up |
| --- | --- |
| Project structure and layered architecture | Handler / service / repository split |
| Interfaces and dependency injection | Repositories behind interfaces, mocked in tests |
| SQL and Postgres from Go | pgx, migrations, indexes, unique-violation handling |
| Error handling | Sentinel errors, wrapping with `%w`, mapping errors to HTTP codes |
| Goroutines and channels | Async click tracking with a buffered channel and batching worker |
| `context` | Timeouts and cancellation on every DB call |
| Middleware | Logging, recovery, auth, rate limiting |
| Authentication | Password hashing, JWT issue and verification |
| Caching | Cache-aside with Redis, TTLs, invalidation on delete |
| Graceful shutdown | Signals, `server.Shutdown`, flushing background workers |
| Testing | Table-driven tests, mocks, `httptest`, integration tests |
| DevOps basics | Multi-stage Dockerfile, docker-compose, CI, deployment |
| Benchmarking | Measuring cache impact with a load tool |
| System design thinking | Code generation trade-offs, scaling discussion |

## 12. Milestones

| Phase | Scope | Rough time |
| --- | --- | --- |
| 1 | Core shortening and redirect with Postgres | 2-3 days |
| 2 | Users, JWT auth, link ownership, custom aliases | 2 days |
| 3 | Middleware, config, graceful shutdown | 2 days |
| 4 | Async click analytics and stats endpoint | 2-3 days |
| 5 | Redis caching and benchmarks | 1-2 days |
| 6 | Tests, Docker, CI, deployment, README | 2-3 days |

Each phase ends with a working, committed state of the project.

## 13. Success Criteria (Definition of Done)

- All P0 requirements work end to end
- The service is deployed and reachable at a public URL
- Test suite passes in CI
- README includes an architecture diagram, API docs, setup instructions, benchmark results, and a design-decisions section
- You can explain, without notes, why each major choice was made

## 14. Risks and Open Questions

| Risk or question | Mitigation or decision needed |
| --- | --- |
| Scope creep | Hold to the P0 list; stretch goals only after Phase 6 |
| Click channel fills up under load | Decide: drop events or apply backpressure; document the choice |
| Cache and delete consistency | Invalidate the cache entry when a link is deleted |
| Random codes vs counter-based codes | Start with random; compare with counter plus base62 as an experiment |
| Anonymous link creation abuse | Rate limit by IP; consider requiring login later |

## 15. Stretch Goals

- QR code generation for links
- Prometheus `/metrics` endpoint
- Snowflake-style distributed ID generation
- A minimal frontend page
- Link expiry cleanup job (a scheduled goroutine)

## 16. Interview Talking Points

This project gives you real answers to common backend questions:

- How do you generate unique short codes at scale, and what are the collision odds?
- Why 302 and not 301?
- How do you keep redirects fast while recording analytics?
- What happens when the click buffer is full or the server shuts down?
- How does cache-aside work, and how do you handle invalidation?
- How would you scale this to many servers and a much larger dataset?
