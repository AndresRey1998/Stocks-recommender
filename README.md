# stocks-recommender (Go + Vue 3 + CockroachDB)

## Correr12 `docker compose up --build`
- Backend: http://localhost:8080
- Frontend: http://localhost:5173

## Endpoints
- POST /api/refresh
- GET  /api/stocks
- GET  /api/health

## Pruebas
### Backend (Go)
```bash
docker compose run --rm backend go test ./... -v
```
### Frontend (Vitest)
```bash
cd frontend
npm i
npm run test
```