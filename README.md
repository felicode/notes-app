# Notes App

A small full-stack notes application: a Go REST API backed by SQLite, and a
React + TypeScript frontend built with Vite.

## Features
- Create, list, update and delete notes (title + body) through a JSON REST API
- SQLite storage via the pure-Go driver [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite) (no CGO or external database needed)
- The `notes` table is created automatically on first start
- Request logging middleware (method, path, status, duration)
- Input validation with proper `400` / `404` responses
- React frontend to create, edit and delete notes, using a typed API client (`frontend/src/api/notes.ts`)
- Vite dev server proxies `/notes` to the backend, so no CORS setup is needed in development
- `routes.rest` file for trying the API from an editor REST client

## Tech stack
| Layer    | Technology                                          |
|----------|-----------------------------------------------------|
| Backend  | Go (standard library `net/http`), SQLite            |
| Frontend | React 19, TypeScript, Vite, ESLint                  |
| Tooling  | [asdf](https://asdf-vm.com/) (`.tool-versions`)     |

## Requirements
- Go 1.25+ (`.tool-versions` pins `golang 1.26.3`)
- Node.js (`.tool-versions` pins `nodejs 26.3.0`)

With asdf installed, run `asdf install` from the repo root to get both.

## Project structure
```text
.
├── backend/
│   ├── main.go            # Entry point: opens SQLite, creates table, routes, logging middleware
│   ├── handler/notes.go   # HTTP handlers (decode request, call store, encode response)
│   ├── store/notes.go     # Data access layer (SQL queries)
│   ├── model/notes.go     # Note struct
│   ├── go.mod / go.sum
│   └── notes.db           # SQLite database (created at runtime, gitignored)
├── frontend/
│   ├── src/
│   │   ├── App.tsx        # Notes UI (list, create, edit, delete)
│   │   ├── api/notes.ts   # Typed fetch client for the notes API
│   │   └── main.tsx       # React entry point
│   ├── vite.config.ts     # Dev server + proxy to :8080
│   └── package.json
├── routes.rest            # Example HTTP requests (VS Code REST Client / JetBrains HTTP client)
├── docker-compose.yml     # Placeholder (currently empty)
└── .tool-versions         # asdf tool versions
```

## Getting started

### 1. Run the backend
```bash
cd backend
go run .
```
The API listens on `http://localhost:8080`. The database file `notes.db` is
created in the directory you run the command from.

### 2. Run the frontend
In a second terminal:
```bash
cd frontend
npm install
npm run dev
```
Open the URL printed by Vite (usually `http://localhost:5173`). Requests to
`/notes` are proxied to the backend.

### Other frontend scripts
| Command           | Description                          |
|-------------------|--------------------------------------|
| `npm run build`   | Type-check and build to `dist/`      |
| `npm run preview` | Serve the production build locally   |
| `npm run lint`    | Run ESLint                           |

## API

Base URL: `http://localhost:8080`

A note looks like:
```json
{ "id": 1, "title": "My first note", "body": "Hello world" }
```

| Method   | Path          | Body                      | Success                     | Errors          |
|----------|---------------|---------------------------|-----------------------------|-----------------|
| `GET`    | `/notes`      | –                         | `200` array of notes (`[]` if empty) | –      |
| `GET`    | `/notes/{id}` | –                         | `200` the note              | `400`, `404`    |
| `POST`   | `/notes`      | `{ "title", "body" }`     | `201` the created note      | `400`           |
| `PUT`    | `/notes/{id}` | `{ "title", "body" }`     | `204` no content            | `400`, `404`    |
| `DELETE` | `/notes/{id}` | –                         | `204` no content            | `400`, `404`    |

- `400`: invalid JSON body, missing or blank `title`, or a non-numeric `{id}`
- `404`: no note with that `{id}`

Error responses are plain-text messages.

Examples:
```bash
# Create
curl -X POST localhost:8080/notes \
  -H 'Content-Type: application/json' \
  -d '{"title":"My first note","body":"Hello world"}'

# List
curl localhost:8080/notes

# Update
curl -X PUT localhost:8080/notes/1 \
  -H 'Content-Type: application/json' \
  -d '{"title":"Updated title","body":"Updated body"}'

# Delete
curl -X DELETE localhost:8080/notes/1
```

You can also open `routes.rest` in an editor with a REST client extension and
send the requests from there.
