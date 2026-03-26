# Course Archive Explorer

Web app to upload Open edX OLX exports (ZIP / tar.gz), browse course structure, select content, and download ZIP exports.

**Stack:** Go (Chi, GORM, SQLite, JWT), Vue 3 (Vite, Pinia, Vue Router, Tailwind), Docker.

## Development (Docker, hot reload)

```bash
cd course-archive-explorer
docker compose up --build
```

- Frontend: http://localhost:5173 (Vite HMR)
- Backend API: http://localhost:8080

The Vite dev server proxies `/api` to the backend container.

The dev backend image installs [Air](https://github.com/air-verse/air) **v1.52.3** (pinned): newer Air releases may require a newer Go toolchain than `golang:1.22-alpine`.

The frontend service waits until the backend passes **`GET /api/health`** (Docker `depends_on: condition: service_healthy`) so the API is listening before Vite proxies requests.

## Production

```bash
cp .env.example .env
# set JWT_SECRET

docker compose -f docker-compose.prod.yml up --build -d
```

- Frontend + nginx: port **80** (proxies `/api` to backend)
- Backend: port **8080**
- SQLite and uploaded course files persist in Docker volume `app-data`.

## Local dev without Docker

**Backend:**

```bash
cd backend
export DATA_DIR=./data JWT_SECRET=dev-secret
go run ./cmd/server
```

**Frontend:**

```bash
cd frontend
npm install
npm run dev
```

Vite proxies `/api` to `http://127.0.0.1:8080` by default.

## API (authenticated, `Authorization: Bearer <token>`)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/auth/register` | `{ "email", "password" }` |
| POST | `/api/auth/login` | `{ "email", "password" }` |
| POST | `/api/courses/upload` | multipart `file` (zip/tar.gz) |
| GET | `/api/courses` | list courses |
| GET | `/api/courses/:id` | full parsed tree |
| POST | `/api/courses/:id/export` | `{ "categories": [...], "items": [] }` |
| DELETE | `/api/courses/:id` | remove course + files |

Export categories: `course_structure`, `video_urls`, `subtitles`, `html_content`, `problems`, `images`, `static_assets`.

## UI kit

Reusable components live under `frontend/src/ui/` (Tailwind, dark mode via `class` on `<html>`).
