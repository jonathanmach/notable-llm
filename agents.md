# Quiz App — Agent Context

Personal quiz app running on a Raspberry Pi. Single user, no authentication. The goal is a fast, mobile-friendly study tool inspired by Gemini's quiz UX.

## Stack

| Layer | Tech |
|---|---|
| Backend | Go, Chi router, GORM, SQLite |
| Frontend | React 19, TypeScript, Vite, Tailwind CSS v4, React Query v5, React Router v6 |
| DB | SQLite at `data/quiz.db` (relative to project root) |
| Prod | Single Docker container: Go binary serves the API + embedded React build on port 8090 |

## Project Layout

```
quiz-app/
├── backend/
│   ├── main.go               # Chi router, port env var (default 8090)
│   ├── db/db.go              # GORM init + auto-migrate
│   ├── models/models.go      # All GORM structs
│   ├── handlers/             # One file per domain
│   │   ├── folders.go
│   │   ├── datasources.go    # also owns ListQuestions, ListTopics
│   │   ├── quizzes.go
│   │   ├── attempts.go       # also owns SubmitResponse, CompleteAttempt
│   │   ├── analytics.go
│   │   └── helpers.go        # jsonOK helper
│   └── services/
│       └── importer.go       # JSON → Question+Choice rows
├── frontend/
│   ├── src/
│   │   ├── api/client.ts     # All typed fetch wrappers + TS interfaces
│   │   ├── App.tsx           # Routes
│   │   ├── pages/            # One component per route
│   │   ├── components/       # Shared UI (QuizBuilder, ChoiceCard, ProgressBar)
│   │   └── hooks/            # useTheme, useSwipe
│   └── vite.config.ts        # Proxies /api → http://localhost:8090
└── data/
    ├── quiz.db               # SQLite database (gitignored)
    └── *.json                # Imported question bank files
```

## Data Models

```
DataSource     id, folder_id, name, description, file_path, format, imported_at, question_count
Question       id, data_source_id, content, explanation, topic, type("mcq")
Choice         id, question_id, label(A/B/C/D), content, is_correct
Folder         id, name, description, color, created_at
Quiz           id, folder_id, name, mode, created_at          ← saved/named quiz
QuizQuestion   id, quiz_id, question_id, position             ← canonical order for a Quiz
Attempt        id, folder_id, quiz_id(nullable), mode, started_at, completed_at, score, total
AttemptQ       id, attempt_id, question_id, position          ← actual order for this play-through
Response       id, attempt_id, question_id, choice_id, is_correct, answered_at
```

`Attempt.quiz_id` is NULL for ephemeral (Quick Quiz) attempts.

## API Routes

```
# Folders
GET    /api/folders
POST   /api/folders
PUT    /api/folders/{id}
DELETE /api/folders/{id}
GET    /api/folders/{id}/analytics

# Data Sources
GET    /api/folders/{fid}/datasources
POST   /api/folders/{fid}/datasources/import   body: {name, description, file_path}
DELETE /api/datasources/{id}

# Questions (for quiz/attempt creation UI)
GET    /api/questions?datasource=&topic=&wrong_only=&flagged_only=&filter_combinator=and|or&limit=
GET    /api/topics?datasource=

# Saved Quizzes
GET    /api/folders/{fid}/quizzes
POST   /api/folders/{fid}/quizzes              body: {name, mode, question_ids}
DELETE /api/quizzes/{id}
GET    /api/quizzes/{id}

# Play saved quizzes
POST   /api/quizzes/{id}/play                  body: {mode?}   → Attempt
POST   /api/quizzes/{id}/retake                body: {mode?}   → Attempt (shuffled)

# Ephemeral attempt (Quick Quiz)
POST   /api/folders/{fid}/attempts             body: {mode, question_ids}

# In-progress resume
GET    /api/folders/{fid}/attempts/active

# Attempt detail + actions
GET    /api/attempts/{id}                      → {attempt, questions[], responses[]}
POST   /api/attempts/{id}/responses            body: {question_id, choice_id}
PATCH  /api/attempts/{id}/complete
```

## Quiz Modes

- **practice** — after each answer: correct choice highlighted green, wrong red, explanation shown
- **exam** — no feedback during the quiz; results shown only at the end
- **review** — same UX as practice; intended for wrong-answer retakes

`isPractice` in the frontend: `mode === 'practice' || mode === 'review'`

## Frontend Conventions

- **State**: React Query for all server state. Local `useState` only for transient UI (current question index, pending choice, collapsed sections).
- **Styling**: Tailwind CSS v4 via `@tailwindcss/vite` plugin. Dark mode uses the `dark:` variant; toggled by adding/removing the `dark` class on `<html>`. No `tailwind.config.js` — config lives in `src/index.css`.
- **Theme**: `useTheme` hook reads/writes `localStorage` key `theme` (`light | dark | system`). `App.tsx` calls it at the top to keep the class in sync.
- **API calls**: all go through `src/api/client.ts`. Add new endpoints there alongside their TypeScript types. Never use raw `fetch` in components.
- **No auth**: no tokens, no login, no user IDs. Every API call is unauthenticated.
- **Icons**: lucide-react only.
- **React Rules of Hooks**: all hooks must be called before any conditional early return. This is especially important in `QuizSession.tsx` which has an early loading guard — hooks like `useSwipe` must come before `if (isLoading || !data) return`.

## Backend Conventions

- **Error handling**: handlers return early with `http.Error(w, msg, code)`. No panic. GORM errors for "not found" use `.Error`.
- **JSON responses**: always via `jsonOK(w, payload)` from `handlers/helpers.go`.
- **GORM**: use `db.DB` (package-level singleton). Auto-migrate runs in `db.Init`. Add new models to the `AutoMigrate` call in `db/db.go`.
- **No transactions** currently — for multi-step writes, create records sequentially and handle errors individually.
- **Router param names**: folder ID is `{fid}` when scoped under a folder resource, `{id}` otherwise.

## Data Import Format

`POST /api/folders/{fid}/datasources/import` reads a JSON file from disk. The file must be an array of:

```json
{
  "id": "unique-string",
  "question": "Question text",
  "options": ["Option A text", "Option B text", "Option C text", "Option D text"],
  "correct": 1,
  "explanation": "Why the correct answer is correct.",
  "topic": "Topic name",
  "flagged": false
}
```

- `correct` is 0-indexed into `options`
- `options` can have 2–6 entries; labels A/B/C/D/E/F are assigned automatically
- `topic` is used for filtering and the weak-topics analytic; leave empty string if none
- JSON files live in `data/` and the path passed to the API must be an absolute or server-relative path accessible to the backend process

## Analytics (folder-level)

`GET /api/folders/{id}/analytics` returns:

- **score_over_time**: `[{date, score, total, pct}]` — one entry per completed attempt, chronological
- **weak_topics**: `[{topic, wrong, total, wrong_pct}]` — aggregated across all folder attempts, sorted by wrong% desc
- **history**: `[{attempt_id, quiz_name, mode, score, total, completed_at}]`
- **due_for_review**: questions wrong ≥ 2 times with no correct answer in the last 7 days

## Running Locally

```bash
# Backend (from backend/)
go run .
# Listens on :8090. DB at ../data/quiz.db by default.
# Override with PORT and DB_PATH env vars.

# Frontend (from frontend/)
npm run dev
# Listens on :5173. Proxies /api/* to :8090.
```

## Production (Docker)

```bash
docker compose up --build
# Single container on port 8090.
# React build is copied to static/ inside the container; Go binary serves it.
# DB persisted via volume mount ./data:/data
```

The Dockerfile builds the React app, copies the dist to `static/`, then builds the Go binary. The backend detects a `static/` dir next to the binary and serves it as the SPA root.

## Key Constraints

- **Single user, no auth** — don't add authentication, sessions, or user IDs to any model or endpoint.
- **Raspberry Pi** — the device is low-RAM (keep Docker image lean, avoid heavy dependencies).
- **SQLite only** — no Postgres, no external DB. WAL mode is fine but keep queries simple.
- **Mobile-first** — UI targets phone screen widths. Max content width `max-w-md` for quiz flow, `max-w-2xl` for builder/settings. Touch gestures (swipe) are first-class.
- **No test suite yet** — changes should be manually verifiable against the running app.
