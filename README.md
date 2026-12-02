# tickgo

A full-stack todo list app built as a learning project — React + TypeScript on the frontend, Go on the backend.

## Tech stack

| Layer | Technology |
|-------|-----------|
| Frontend | React, TypeScript, Vite |
| Backend | Go, [chi](https://github.com/go-chi/chi) router |
| Database | SQLite (via `database/sql`) |

## Project structure

```
tick-go/
├── frontend/          # Vite React TypeScript app
└── backend/
    ├── main.go        # Entry point — wires router, starts server
    ├── internal/
    │   └── handler/   # HTTP handler functions
    ├── go.mod
    └── go.sum
```

## Getting started

### Prerequisites

- [Go 1.22+](https://go.dev/dl/)
- [Node.js 24.2.0](https://nodejs.org/) — use [nvm](https://github.com/nvm-sh/nvm) with the included `.nvmrc`
- [pnpm](https://pnpm.io/installation)

```sh
nvm use   # switches to Node 24.2.0 automatically
```

### Run the backend

```sh
cd backend
go run .
```

The server starts on `http://localhost:8080`.

### Run the frontend

```sh
cd frontend
pnpm install   # first time only
pnpm dev
```

The app starts on `http://localhost:5173`. All `/api` requests are proxied to the backend automatically — no CORS configuration needed.

## Verify the setup

```sh
curl http://localhost:8080/api/health
# {"status":"ok"}
```

## Milestones

See [MILESTONES.md](./MILESTONES.md) for the feature roadmap and learning goals.
