# Student Management — Dashboard and API

A simple student management app (Go backend + React frontend) for adding students, managing marks, and auto-calculating grades by percentile.

This repo contains a lightweight API server (Gin + database/sql + Postgres) and a Vite + React dashboard that talks to the API.

## Features
- Add / list / remove students
- Update marks; grades auto-recalculated using percentile rules (A+, A, B, C, D, E; F for < 40)
- Simple dashboard to manage students and view grades

## Quick start (development)

### 1. Backend — run API

- Create environment variables (copy example):
  ```bash
  cp backend/.env.example backend/.env
  # edit backend/.env and fill DB_PASSWORD
  export DB_USER=postgres
  export DB_PASSWORD=your_password
  export DB_NAME=student_management
  export DB_HOST=localhost
  export DB_PORT=5432
  export DB_SSLMODE=disable
  ```

- Start backend (from repo root):
  ```bash
  cd backend
  go run .
  ```

- Root check:
  ```bash
  curl http://localhost:8080/
  # => {"message":"Server Running"}
  ```

### 2. Frontend — run dashboard

- From repo root:
  ```bash
  cd frontend
  npm install
  npm run dev
  ```

- Open the Vite URL (usually http://localhost:5173)

## API endpoints (examples)

- `GET /students`
  - Returns all students
  - Example: `curl http://localhost:8080/students`

- `POST /students`
  - Create a student: JSON `{ "name":"Alice", "roll_no":1, "marks":85 }`
  - Example:
    ```bash
    curl -X POST http://localhost:8080/students \
      -H "Content-Type: application/json" \
      -d '{"name":"Alice","roll_no":1,"marks":85}'
    ```

- `GET /students/:roll` — fetch single student by roll number
- `PUT /students/:roll/marks` — update marks (body `{ "marks": 92 }`) — grades will be recalculated
- `DELETE /students/:roll`

## Database notes

The backend expects a `students` table. Example SQL:
```sql
CREATE TABLE IF NOT EXISTS students (
  id SERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  roll_no INTEGER UNIQUE NOT NULL,
  marks NUMERIC,
  grade TEXT
);
```

## Security & config

- Do NOT commit real secrets. Use `backend/.env` locally and keep it in `.gitignore`.
- In production, store DB credentials in your hosting provider's secrets manager.

## Repo layout

- `backend/` — Go API server
- `frontend/` — Vite + React dashboard
- `student_management.go`, `todo_app.go` — small local demos

## What's next (suggestions)

- Add unit tests for grade logic and controller handlers
- Add migrations (Flyway, golang-migrate) and seed data
- Add CI (GitHub Actions) and deployment instructions

If you want, I can add a polished `README` section for deployment (Render/Heroku/Fly) or create a GitHub Actions workflow now.
