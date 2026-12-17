# Team & AI Engineering Rules — Student E-Portfolio System

Follow these rules on every task, branch, and pull request.

## 1. Final Technology Stack
- **Backend (`src/backend/`):** Go (Gin), PostgreSQL, Redis, MinIO (S3-compatible object storage), JWT, bcrypt.
- **Frontend (`src/frontend/`):** React, TypeScript, Vite, Tailwind CSS, React Router, Apache ECharts.
- **Infrastructure (repo root):** Docker & `docker-compose.yml` (PostgreSQL, Redis, MinIO).

## 2. Strict Frontend / Backend Separation
- **Frontend tasks** may modify files **only inside `src/frontend/`**.
- **Backend tasks** may modify files **only inside `src/backend/`** and root `docker-compose.yml` / `.env.example`.
- Do not mix frontend and backend changes in the same task unless explicitly assigned as a full-stack ticket.

## 3. API Contract Compliance
- [`docs/API_CONTRACT.md`](docs/API_CONTRACT.md) is the single source of truth.
- Every endpoint path, HTTP method, query parameter, request/response JSON field (`snake_case`), and error status code **must strictly match `docs/API_CONTRACT.md`**.
- If a contract change is required, update `docs/API_CONTRACT.md` in a dedicated PR and notify both frontend and backend developers first.

## 4. Database Schema & Migrations
- All new PostgreSQL tables, columns, and indexes **must be added exclusively through Go auto-migrations** in `src/backend/internal/db/` (`CREATE TABLE IF NOT EXISTS ...` / idempotent `ALTER TABLE ... IF NOT EXISTS`).
- Never rely on manual SQL setup steps that aren't executed automatically on backend startup.

## 5. Quality & Git Hygiene
- Work on dedicated feature branches (`feat/dip-XX-...`, `docs/...`) branched from up-to-date `main`.
- Never commit `.env`, secrets, `node_modules/`, build outputs (`dist/`), or compiled Go binaries.
- Before opening a PR:
  - Backend: run `go test ./...` and `go vet ./...` in `src/backend/`.
  - Frontend: run `npm run build` (`tsc -b && vite build`) in `src/frontend/`.
