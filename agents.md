# Notable LLM — Agent Context

Personal quiz app running on a Raspberry Pi. Single user, no authentication. The goal is a fast, mobile-friendly study tool inspired by Gemini's quiz UX.

## Stack

| Layer | Tech |
|---|---|
| Backend | Go, Chi router, GORM, SQLite |
| Frontend | Vue 3 (`<script setup>`), TypeScript, Vite, Tailwind CSS v4, TanStack Vue Query v5, Vue Router 4 |
| DB | SQLite at `data/quiz.db` (relative to project root) |
| Prod | Single Docker container: Go binary serves the API + embedded Vue build on port 8090 |

## Project Layout

```
notable-llm/
├── backend/
│   ├── main.go               # wiring: db.Open → store → services → handlers; router; port env var (default 8090)
│   ├── api_test.go           # HTTP tests for every endpoint (real router + temp SQLite)
│   ├── db/                   # db.Open: connect, pragmas, run goose migrations
│   │   └── migrations/       # numbered SQL migrations (goose), embedded in the binary
│   ├── models/models.go      # GORM structs, shared by all layers
│   ├── opt/opt.go            # opt.Field[T]: "not sent" vs "sent as null" for partial updates
│   ├── handlers/             # REST layer: parse request → one service call → JSON
│   │   ├── api.go            # API struct, writeError (domain error → status), decode, idParam
│   │   ├── routes.go         # every /api route
│   │   └── <domain>.go       # folders, datasource_folders, datasources, attempts, flagged, analytics
│   ├── services/             # rules: validation, defaults, orchestration; one service per domain
│   │   ├── errors.go         # ErrNotFound, *ValidationError, *ConflictError
│   │   └── <domain>.go       # notebooks, groups, sources (incl. import), questions, attempts, analytics
│   └── store/                # repository layer: all GORM queries, no rules
│       ├── store.go          # Store{Folders, Groups, …} + InTx for transactions
│       └── <table group>.go
├── frontend/
│   ├── src/
│   │   ├── api/client.ts     # All typed fetch wrappers + TS interfaces
│   │   ├── router.ts         # Routes (lazy-loaded pages)
│   │   ├── style.css         # Design tokens (light + dark) and component classes
│   │   ├── pages/            # One *Page.vue per route
│   │   ├── components/       # Shared UI (FormattedText, ActionMenu, ReportSections…)
│   │   ├── composables/      # useTheme, useSwipe
│   │   └── lib/              # Pure helpers (tree, colors, format, lastQuiz)
│   └── vite.config.ts        # Proxies /api → http://localhost:8090
└── data/
    ├── quiz.db               # SQLite database (gitignored)
    └── *.json                # Imported question bank files
```

## Data Models

UI names: a **notebook** is a `Folder`, a **group** is a `DataSourceFolder`, a **source** is a `DataSource`.

```
Folder            id, parent_id(nullable), name, description, color, created_at   ← notebook; nests
DataSourceFolder  id, folder_id, parent_id(nullable), name, description, created_at ← group of sources; nests
DataSource        id, folder_id, data_source_folder_id(nullable), name, description,
                  file_path, format, imported_at, question_count                  ← source (question bank)
Topic             id, parent_id(nullable), name                                   ← two levels at most; shared by every notebook
Question          id, data_source_id, external_id(nullable; unique per source), content,
                  explanation, topic_id(nullable), type("mcq"), flagged
Choice            id, question_id, label(A–F), content, is_correct
Attempt           id, folder_id, mode, started_at, completed_at, score, total     ← one quick quiz
AttemptQ          id, attempt_id, question_id, position                          ← question order in an attempt
Response          id, attempt_id, question_id, choice_id, is_correct, answered_at
FlaggedQuestion   id, attempt_id, question_id, note, created_at                   ← unique per (attempt, question)
```

There are no saved quizzes: every quiz is built on the fly as an attempt.

## API Routes

All routes are registered in `backend/handlers/routes.go`.

```
# Notebooks
GET    /api/folders
POST   /api/folders                            body: {name, description, color, parent_id}
PUT    /api/folders/{id}                       partial: missing fields kept, parent_id: null moves to top level
DELETE /api/folders/{id}                       deletes nested notebooks and everything in them
GET    /api/folders/{id}/analytics

# Groups
GET    /api/folders/{fid}/datasource-folders
POST   /api/folders/{fid}/datasource-folders   body: {name, description, parent_id}
PATCH  /api/datasource-folders/{id}            partial; parent_id: null moves to top level
DELETE /api/datasource-folders/{id}?cascade=   409 {error, child_folder_count, datasource_count} if not empty

# Sources
GET    /api/folders/{fid}/datasources
POST   /api/folders/{fid}/datasources/import   body: {name, description, file_path, parent_id}
PATCH  /api/datasources/{id}                   partial; data_source_folder_id: null takes it out of its group
DELETE /api/datasources/{id}

# Questions (for building quick quizzes)
GET    /api/questions?folder=&datasource=1,2&datasource_folder=&topic=(id, repeatable)&wrong_only=&flagged_only=&filter_combinator=and|or&limit=
GET    /api/topics?datasource=&datasource_folder=     → [{id, parent_id, name, has_subtopics, question_count}], with the topics above them

# Quick quiz (attempt)
POST   /api/folders/{fid}/attempts             body: {mode, question_ids} or {mode, count, datasources,
                                                     datasource_folders, topics (ids), wrong_only, flagged_only, filter_combinator}
GET    /api/folders/{fid}/attempts/active      unfinished attempts, for resuming
GET    /api/attempts/{id}                      → {attempt, questions[], responses[], flagged[]}
DELETE /api/attempts/{id}
POST   /api/attempts/{id}/responses            body: {question_id, choice_id}; answering twice returns the first answer
PATCH  /api/attempts/{id}/complete

# Flags
POST   /api/attempts/{aid}/flagged-questions   body: {question_id}
DELETE /api/attempts/{aid}/flagged-questions/{qid}
```

## Quiz Modes

- **practice** — after each answer: correct choice highlighted green, wrong red, explanation shown
- **exam** — no feedback during the quiz; results shown only at the end
- **review** — same UX as practice; used by "Redo misses" on the results page

`isPractice` in the frontend: `mode === 'practice' || mode === 'review'`

## Frontend Conventions

- **Design**: "Index Card" style from the Quiz App Redesign canvas: grey desk, white ruled cards with a red header rule, Figtree body, Kalam for handwritten marks, highlighter yellow for topics. Every colour is a CSS variable in `src/style.css`; the dark "night desk" theme only redefines those variables under `.dark`. Use the token utilities (`bg-card`, `text-muted`, `text-accent`, `bg-hl`…) and component classes (`.card`, `.card-head`, `.btn btn-primary`, `.icon-btn`, `.hand`…). Never hard-code colours in templates.
- **State**: TanStack Vue Query for all server state. Query keys may contain refs/computeds (e.g. `['analytics', fid]`). Local `ref` only for transient UI.
- **Theme**: `useTheme` (shared ref) reads/writes `localStorage` key `quiz-theme` (`light | dark | system`) and toggles `dark` on `<html>`. `index.html` applies it before first paint.
- **API calls**: all go through `src/api/client.ts`. Never use raw `fetch` in components.
- **No auth**: no tokens, no login, no user IDs.
- **Icons**: lucide-vue-next only.
- **Fonts**: self-hosted via `@fontsource` (works offline on the LAN).
- **Accessibility**: real `<button>`/`<a>` elements, 44px touch targets, `aria-pressed` on toggle-like buttons, `aria-label` on icon-only buttons.

## Backend Conventions

- **Layers**: `handlers` → `services` → `store`. Handlers do HTTP only and never import `store`, `db` or GORM. Services hold the rules and never import `net/http` or GORM. Stores hold every query and no rules. Notebooks are `models.Folder`, groups are `models.DataSourceFolder`, sources are `models.DataSource`.
- **Wiring**: no globals. `newApp` in `main.go` builds store → services → `handlers.API`; tests use the same function with a temporary database.
- **Errors**: services return domain errors (`services.ErrNotFound`, often wrapped as `fmt.Errorf("choice %w", ErrNotFound)`; `*ValidationError`; `*ConflictError`). Handlers pass them to `writeError`, the only place that picks status codes. Error bodies are plain text because the frontend shows them as-is (409 conflicts are JSON).
- **Inputs**: each service method takes its own input struct, which handlers decode the request into, so clients can't set fields like `id`. Use `opt.Field` where "not sent" and `null` must differ.
- **Transactions**: `store.InTx(ctx, func(tx *store.Store) error {…})` runs everything inside in one transaction.
- **JSON responses**: `jsonOK(w, v)` / `writeJSON(w, status, v)` in `handlers/api.go`.
- **Schema changes**: goose owns the schema; AutoMigrate is not used. Add the next numbered file in `backend/db/migrations/` (`-- +goose Up` / `-- +goose Down`) and update the struct in `models/models.go` (and `models.All()` for a new table). `TestSchemaMatchesModels` fails until the two agree. Never edit a migration that has already run on the live database.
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
  "parent_topic": "Name of the topic it sits under",
  "flagged": false
}
```

- `correct` is 0-indexed into `options`
- `options` can have 2–6 entries, none empty and no two the same (ignoring case and spacing); labels A–F are assigned automatically
- `question`, `explanation` and `topic` are required (not empty); `topic` drives filtering and the weak-topics analytic
- `parent_topic` is optional: it puts the topic under a broader one, such as "Caching" under "System Design". Topics are created the first time a question uses them and matched by exact name, so "Caching" under "System Design" and "Caching" under "Back-end" are two topics
- Topics go two levels deep, no further: the card has one place for the area and one for the topic. `parent_topic` always names a topic at the top level, and `store.TopicStore.FindOrCreate` refuses a third level
- Questions with an area as their `topic` ("System Design" when "Caching" is under it) are shown as "General" in that area. It's only a label, made in `frontend/src/lib/topics.ts` from `has_subtopics`
- `id` is optional but must be unique within the file
- Limits: question 2,000 characters, explanation 8,000, option 1,000, topic and parent topic 100, id 200; at most 500 questions per import
- `id` is stored as `questions.external_id`. `services.Sources.AddQuestions` adds to an existing source and skips questions already in it (same `id`, or same text ignoring case and spacing), reporting each skip; `dry_run` reports without saving. Import always creates a new source and uses the same code.
- Every question is checked before anything is saved (`services.ValidateQuestions`). If any breaks a rule, nothing is imported and the 400 response lists each problem as `question N (id "…"), field: reason`
- JSON files live in `data/` and the path passed to the API must be an absolute or server-relative path accessible to the backend process

## Analytics (folder-level)

`GET /api/folders/{id}/analytics` returns:

- **score_over_time**: `[{date, score, total, pct}]` — one entry per completed attempt, chronological
- **weak_topics**: `[{topic_id, topic, parent_topic, has_subtopics, wrong, total, wrong_pct}]` — aggregated across all folder attempts, sorted by wrong% desc
- **history**: `[{attempt_id, mode, score, total, completed_at}]`
- **due_for_review**: questions wrong ≥ 2 times with no correct answer in the last 7 days

## Running Locally

```bash
# Backend (from backend/), Go 1.27+
go run .
go test ./...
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
# Vue build is copied to static/ inside the container; Go binary serves it.
# DB persisted via volume mount ./data:/data
```

The Dockerfile builds the Vue app, copies the dist to `static/`, then builds the Go binary. The backend detects a `static/` dir next to the binary and serves it as the SPA root.

## Key Constraints

- **Single user, no auth** — don't add authentication, sessions, or user IDs to any model or endpoint.
- **Raspberry Pi** — the device is low-RAM (keep Docker image lean, avoid heavy dependencies).
- **SQLite only** — no Postgres, no external DB. WAL mode is fine but keep queries simple.
- **Mobile-first** — UI targets phone screen widths. Max content width `max-w-md` for quiz flow, `max-w-2xl` for builder/settings. Touch gestures (swipe) are first-class.
- **Tests**: `cd backend && go test ./...`. `api_test.go` drives every endpoint; add a test with every behaviour change.
