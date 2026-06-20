# Kalaha

A full-stack [Kalaha (Mancala)](https://en.wikipedia.org/wiki/Kalah) application:

- **Play vs AI** — challenge a minimax opponent or a neural-network agent you trained.
- **Online PvP** — two players share a room code over a server-authoritative WebSocket.
- **Agent Lab** — train neural-network agents with REINFORCE, watch live metrics,
  tune hyperparameters, and compare strategies.

## Stack

| Layer     | Tech                                                             |
| --------- | --------------------------------------------------------------- |
| Backend   | Go (stdlib `net/http`), gorilla/websocket, pgx (Postgres)       |
| AI        | From-scratch MLP + REINFORCE policy gradient (no ML libraries)  |
| Frontend  | SvelteKit 5 (runes), Vite, TypeScript, Bun, `adapter-node`      |
| Storage   | In-memory (default) or Supabase Postgres                        |
| Deploy    | Docker, Render blueprint                                        |

## Project layout

```
backend/                 Go API, game engine, agents, trainer
  cmd/server/            main entrypoint
  internal/game/         Kalaha rules engine
  internal/agent/        random / minimax / MLP / policy
  internal/training/     REINFORCE trainer
  internal/trainmgr/     run manager + live metric streaming
  internal/api/          HTTP routes + handlers
  internal/ws/           online-play WebSocket hub
  internal/store/        in-memory + Postgres persistence
frontend/                SvelteKit app (Play, Online, Agent Lab)
db/migrations/           SQL schema for Supabase
docker-compose.yml       local full stack (db + backend + frontend)
render.yaml              Render deployment blueprint
Makefile                 developer commands
```

## Quick start (local, no Docker)

Prereqs: Go 1.24+, Bun 1.3+.

```sh
make setup          # install Go modules + frontend deps
make dev-backend    # terminal 1 → API on :8080 (in-memory store)
make dev-frontend   # terminal 2 → UI on :5173
```

Open http://localhost:5173.

## Quick start (Docker)

Runs the frontend, backend, and a Postgres database together:

```sh
make up             # build + start everything (UI on :3000)
make down           # stop
make clean-volumes  # stop and wipe the database volume
```

## Make commands

```sh
make help           # list all targets
make build          # build backend binary + frontend bundle
make test           # Go unit tests
make lint           # go vet + svelte-check
make train          # kick off a training run via the API
```

## Configuration

Copy the example and adjust as needed:

```sh
make env            # creates .env from .env.example
```

| Variable         | Used by  | Description                                              |
| ---------------- | -------- | ------------------------------------------------------- |
| `PORT`           | backend  | HTTP port (default 8080)                                |
| `DATABASE_URL`   | backend  | Postgres URL; empty → in-memory store                   |
| `CORS_ORIGINS`   | backend  | Comma-separated allowed origins                         |
| `PUBLIC_API_URL` | frontend | Backend base URL (read at runtime)                      |
| `PUBLIC_WS_URL`  | frontend | WebSocket base URL (read at runtime)                    |

## How training works

Agents use a small multilayer perceptron that maps the 14-cell board (encoded
from the side to move) to a probability distribution over the 6 possible moves.
Training is self-play with **REINFORCE** (Monte-Carlo policy gradient) and a
batch-mean baseline. After each batch the agent is evaluated against a random
player and a depth-3 minimax player; win rates, loss, policy entropy, and
average game length stream live to the Agent Lab via Server-Sent Events.

Tune the network shape, learning rate, discount, temperature, and batch size
from the UI, then save promising agents to play against in **Play vs AI**.

## Deploying to Render + Supabase

1. Create a Supabase project and run `db/migrations/0001_init.sql`.
2. Push this repo and create a new **Blueprint** in Render pointing at
   `render.yaml`.
3. Set the `sync: false` variables in the Render dashboard:
   - `kalaha-backend` → `DATABASE_URL` (Supabase pooled URI),
     `CORS_ORIGINS` (`https://<frontend>.onrender.com`)
   - `kalaha-frontend` → `PUBLIC_API_URL` (`https://<backend>.onrender.com`),
     `PUBLIC_WS_URL` (`wss://<backend>.onrender.com`)

## API overview

| Method & path                        | Purpose                              |
| ------------------------------------ | ------------------------------------ |
| `GET /api/health`                    | Liveness probe                       |
| `POST /api/ai/move`                  | Best move from minimax or an agent   |
| `POST /api/analyze`                  | Per-move policy probability + value  |
| `GET/DELETE /api/agents[/{id}]`      | List / fetch / delete saved agents   |
| `GET /api/training/defaults`         | Default hyperparameters              |
| `POST/GET /api/training`             | Start / list training runs           |
| `GET /api/training/{id}`             | Run status + metrics                 |
| `GET /api/training/{id}/stream`      | Live metrics (SSE)                   |
| `POST /api/training/{id}/cancel`     | Stop a run                           |
| `POST /api/training/{id}/save`       | Persist the trained agent            |
| `GET /ws/play?room=CODE`             | Online PvP WebSocket                 |
