# Go4Food — Context‑Aware Food Finder

Go4Food is a full‑stack web app that extends "Food Near Me" by ranking places using **allergy safety**, **dish/category match**, **price**, **distance**, and **reviews**. Users can create accounts, store allergens, and search via a map UI.

## Stack
- **Frontend**: React + Vite + TypeScript
- **Backend**: Go (net/http + chi)
- **DB**: MySQL 8
- **Maps**: Google Maps JavaScript API
- **Auth**: HTTP-only JWT cookies
- **Scraping**: Pluggable module (stub + mock runner provided)

## Quickstart (Docker)
1. Create the env files:
   - Copy `.env.example` to `.env` (root) and fill **GOOGLE_MAPS_API_KEY**.
   - Copy `backend/.env.example` to `backend/.env` and set secrets (dev defaults are fine).
2. From the project root, run:
   ```bash
   docker compose up --build
   ```
3. Open the app at http://localhost:5173

> If you prefer local runs, see the per‑service READMEs.

## Features implemented in this scaffold
- Account registration/login (JWT cookie) and user allergen profile.
- Restaurant model + mock ingest + sample seed data.
- Search endpoint with a **scoring function** that weights:
  - allergy safety (hard negative if unsafe),
  - dish/category match,
  - distance (Haversine),
  - price level,
  - avg review rating.
- React UI with:
  - Map, search bar, filters (categories, price, max distance, includes dish),
  - Allergy profile editor,
  - Ranked list with safety badges and details,
  - Place detail drawer.
- Pluggable scraper interface (`backend/scraper`) with a mock scraper and a job runner.
- MySQL schema + initial seed SQL.

## Roadmap
- Real scrapers (Yelp/Google/TripAdvisor) via lawful APIs or permitted HTML parsing.
- Caching + rate limiting; background workers (e.g., BullMQ, but we’ll keep Go-only).
- Pagination and infinite scroll.
- Advanced ranking with learnable weights.

---

## Ports
- Frontend: **5173**
- Backend API: **8080**
- MySQL: **3306**

> Adjust in `docker-compose.yml` if needed.

## Scripts (local dev)
- Backend:
  ```bash
  cd backend
  go run ./cmd/api
  ```
- Frontend:
  ```bash
  cd frontend
  npm i
  npm run dev
  ```

## License
MIT (adjust as needed)
