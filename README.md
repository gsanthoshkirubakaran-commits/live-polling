# Live Polling App

Create a poll, share the link, and watch votes arrive in real time. No refresh needed.

**Live demo:** https://live-polling-umber.vercel.app/
**Backend API:** https://live-polling-api-8ala.onrender.com/health

<!-- Add a screenshot or a short GIF here: two browser windows side by side, the bars moving when you vote -->
![Live results demo](docs/demo.gif)

> The backend runs on a free Render instance, so the first request after a period of
> inactivity can take about a minute while it wakes up.

## Features

- Sign up and log in (passwords hashed with bcrypt, sessions via JWT)
- Create polls with 2 to 10 options and an optional automatic closing time
- Share a public link; anyone can vote without an account
- One vote per voter per poll, enforced by the database
- Live results over Server-Sent Events, driven by Redis
- Live "poll closed" notification to everyone watching
- Dashboard to see your polls, copy share links, and close polls early

## Tech stack

| Layer | Technology | Role |
|---|---|---|
| Frontend | React (Vite) | UI, live results via the browser's `EventSource` |
| Backend | Go (Gin) | REST API, validation, auth, SSE stream |
| Database | MongoDB | Permanent storage for users, polls and votes |
| Realtime | Redis | Live vote counters and pub/sub broadcasting |

## How it works

```
Voter ──POST /vote──▶ Go API ──1. save vote──▶ MongoDB (unique pollId + voterId)
                         │
                         ├──2. increment counter──▶ Redis hash  poll:<id>:counts
                         └──3. publish new totals──▶ Redis channel poll:<id>:updates
                                                          │
Viewers ◀──SSE stream── Go API (subscribed to the channel) ◀┘
```

1. **MongoDB is the source of truth.** Each vote is stored first. A unique index on
   `(pollId, voterId)` rejects duplicate votes, even when two requests arrive at the same instant.
2. **Redis is the live layer.** Counts live in a Redis hash and are incremented with an atomic
   Lua script. If the counters are ever missing, they are rebuilt from MongoDB.
3. **Pub/sub drives the updates.** Every vote publishes the new totals. Each open SSE connection
   is subscribed to its poll's channel and forwards messages to the browser immediately.
   Closing a poll publishes on a second channel, so open pages switch to "Closed" live.

## Key decisions

- **SSE instead of WebSockets:** updates only flow server to browser, so SSE is simpler,
  works over plain HTTP, and reconnects automatically.
- **Votes saved before Redis is touched:** if Redis fails, no vote is lost and counts can be rebuilt.
- **Anonymous voters:** a random ID stored in the browser identifies a voter. Only poll creators
  need accounts, which keeps voting frictionless.
- **Server-side validation everywhere:** input is checked in the backend before it reaches
  the database (lengths, option counts, duplicates, ownership checks, closing time in the future).
- **Separation of concerns:** `handlers` (HTTP), `services` (Redis logic), `models`, `middleware`,
  `database` and `config` are separate packages.
- **Ownership checks in queries:** closing a poll filters by both poll ID and owner ID, so users
  cannot modify each other's polls.

## Project structure

```
backend/
  main.go        wiring and routes
  config/        environment settings
  database/      MongoDB and Redis connections, indexes
  models/        User, Poll, Vote
  handlers/      auth, polls, voting, SSE stream
  services/      Redis counters and pub/sub
  middleware/    JWT authentication
frontend/
  src/           React app (pages, auth context, API helper)
docker-compose.yml   local MongoDB and Redis
```

## API

| Method | Path | Auth | Purpose |
|---|---|---|---|
| POST | `/api/auth/signup` | no | Create an account |
| POST | `/api/auth/login` | no | Log in, receive a JWT |
| POST | `/api/polls` | yes | Create a poll |
| GET | `/api/polls` | yes | List your polls |
| POST | `/api/polls/:id/close` | yes (owner) | Close a poll |
| GET | `/api/polls/:id` | no | Get a poll |
| POST | `/api/polls/:id/vote` | no (`X-Voter-ID` header) | Cast a vote |
| GET | `/api/polls/:id/results` | no | Current counts |
| GET | `/api/polls/:id/stream` | no | Live results (SSE) |

## Run it locally

Requirements: Go, Node.js, Docker.

```bash
# 1. Start MongoDB and Redis
docker compose up -d

# 2. Backend (http://localhost:8080)
cd backend
go run main.go

# 3. Frontend (http://localhost:5173), in a second terminal
cd frontend
npm install
npm run dev
```

Defaults work out of the box for local development.

### Environment variables

Backend:

| Variable | Default | Purpose |
|---|---|---|
| `PORT` | `8080` | Server port |
| `MONGO_URI` | `mongodb://localhost:27017` | MongoDB connection string |
| `REDIS_URL` | `redis://localhost:6379` | Redis URL (`rediss://` for TLS) |
| `JWT_SECRET` | dev value | Token signing key. **Required in production** |
| `CORS_ORIGIN` | `http://localhost:5173` | Allowed frontend origin |
| `GIN_MODE` | debug | Set to `release` in production |

Frontend: `VITE_API_URL` (default `http://localhost:8080`), set at build time.

## Deployment

- Frontend: Vercel (root directory `frontend`)
- Backend: Render (root directory `backend`)
- Database: MongoDB Atlas, Redis: Upstash

## Known limitations and next steps

- Voter identity lives in the browser, so clearing storage would allow a second vote.
  A per-IP rate limit in Redis would reduce this.
- Each open stream holds one Redis subscription. At large scale, one shared subscriber per
  server with in-memory fan-out would be more efficient.
- The JWT is stored in `localStorage`; httpOnly cookies would be safer for a production app.
- Polls cannot be deleted or edited after creation.

## AI usage

> "Yes, I used one AI tool, Claude. I'm new to Go, Redis and deployment, so I used it like a tutor. It explained each step and gave me code in small pieces, and I typed it in and tested it myself. It helped most with understanding things like JWT, Redis pub/sub and SSE, and with debugging errors like the CORS problem in production. It slowed me down sometimes when steps failed and I had to work out what was different in my setup, but that made me understand the code better."
