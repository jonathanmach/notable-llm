# MCP Server for Notable LLM: Plan and Learning Guide

This plan does two things. It adds a Model Context Protocol (MCP) server to notable-llm, and it teaches how MCP servers are designed while you build one. Each phase starts with the idea you need, then lists the work, then a check you can run yourself.

**Scope: creating content.** The assistant builds the library: notebooks, sources (question banks) and the questions in them. You build and take quizzes in the app. The MCP server doesn't create or run quizzes.

---

## 0. The goal

Today, adding content means writing a JSON file, copying it into `data/`, and importing it by file path (or running the `import-ace-study-guide` skill, which does the same thing). With an MCP server, an assistant (Claude Code, Claude Desktop, claude.ai) does it in a conversation:

- **Organise.** "Make a notebook for the AWS SAA exam with a group for each domain."
- **Add sources.** "Here's chapter 4 of the study guide. Extract the review questions into a new source under 'Chapter 4'." Or: "Write 15 questions on VPC peering from these notes and add them to the Networking source."
- **Generate questions.** "Write 15 harder questions on IAM conditions for the IAM source, without repeating the ones already there."

Then you open the app on your phone, and the notebook, source or questions are there, ready for a quick quiz.

> **Changed during Phase 1:** saved quizzes were removed from the app (§5, Phase 1 decisions). The original third job, "generate quizzes" (a `create_quiz` tool), became "generate questions".

**Lesson 1: an MCP server is designed from the jobs an assistant should do, not from the API you already have.** Write the jobs down before you write any code. Every later decision comes back to them.

**Lesson 2: the host's model writes the content; your server checks it and stores it.** The server never calls an LLM. When you say "write 15 questions from these notes", the model in Claude Code writes them, using the notes already in its context, and sends them to your tool as structured data. Your server's job is to refuse anything malformed and to store the rest correctly. (MCP has **sampling**, where a server asks the client's model for a completion, but it isn't needed here: the host already has the material and the model. Most clients don't support it either.)

---

## 1. Core concepts (read first)

### 1.1 The three roles

```
┌──────────── Host (Claude Code, Claude Desktop) ───────────┐
│  LLM  ◄──►  MCP client ──┐                                 │
│             MCP client ──┼── one client per server          │
└──────────────────────────┼────────────────────────────────┘
                           │  JSON-RPC 2.0 over a transport
                           ▼
                   MCP server (notable-llm)  ──►  SQLite
```

- **Host**: the app you talk to. It owns the LLM, the UI and the permission prompts.
- **Client**: a connector inside the host. It holds one connection to one server.
- **Server**: your code. It offers capabilities and knows nothing about which LLM is on the other side.

### 1.2 The protocol in one paragraph

MCP messages are JSON-RPC 2.0: requests (with an `id`), responses, and notifications (no `id`, no reply). A connection begins with a handshake. In the long-standing versions (up to `2025-11-25`) that is `initialize`: client and server agree on a protocol version and state their **capabilities** (for example, "I offer tools and resources"; "I support elicitation"). Then the client calls methods such as `tools/list`, `tools/call`, `resources/read` and `prompts/get`.

> The newest spec revision (`2026-07-28`, supported by Go SDK v1.8.0) deprecates `initialize` and adds multi-round-trip requests (SEP-2322), where a tool result can say "I need input from the user first". The SDK negotiates the version for you and still supports older clients. I took this from the SDK's source code; check the spec's changelog when you reach Phase 6.

### 1.3 The three server primitives and who controls them

This is the most important idea in MCP design:

| Primitive | Controlled by | Meaning | Quiz-app example |
|---|---|---|---|
| **Tools** | The **model** decides when to call one | Actions and computed queries, which may have side effects | `create_notebook`, `create_source`, `add_questions` |
| **Resources** | The **application or user** chooses what to attach | Read-only data addressed by URI | `quiz://guide/question-format`, `quiz://sources/12` |
| **Prompts** | The **user** picks one (often as a slash command) | Reusable message templates with arguments | `/generate-questions source="Networking" count=15` |

Ask "who decides this happens?":
- The model, in the middle of a task → **tool**.
- The user wants data attached as context → **resource**.
- The user wants a ready-made workflow they start by name → **prompt**.

Clients support these unevenly. Tools work everywhere. Resources and prompts are supported more patchily, so put the essential features in tools and use resources and prompts as extras.

### 1.4 Transports

| | stdio | Streamable HTTP |
|---|---|---|
| How | The host starts your binary and talks over stdin/stdout | The server listens on an HTTP endpoint (`POST /mcp`, with SSE for streaming) |
| Good for | Local tools, development | Shared or remote servers, one process serving many clients |
| Auth | None needed (it's your process) | Your job (bearer token or OAuth) |
| Notable LLM fit | A `notable-llm mcp` subcommand, useful for learning and tests | Mounted at `/mcp` on the existing Chi router. This is the main target |

**Lesson 3: the server logic doesn't depend on the transport.** In the Go SDK you build one `*mcp.Server` and then either `server.Run(ctx, &mcp.StdioTransport{})` or wrap it in `mcp.NewStreamableHTTPHandler(...)`.

### 1.5 MCP server or skill?

You already have a skill, `import-ace-study-guide`. How does it relate to an MCP server?

- A **skill** is know-how: instructions for *how* to do a task (where the study guide lives, how to clean OCR text, which answer goes with which question).
- An **MCP server** is access: *what* the assistant is able to do (create a source in your database).

They work together. With the MCP server in place, the skill loses its last steps (write JSON, copy it into `data/`, call the import endpoint) and ends with a single `create_source` call. The skill keeps the knowledge about the book. The server keeps the rules about the data.

---

## 2. Current state of the codebase (what we're building on)

**Words used in this plan.** UI "notebook" = `Folder` (nests through `ParentID`). UI "group" = `DataSourceFolder` (organises sources inside a notebook; nests). UI "source" = `DataSource` (a question bank). A quiz is always a quick quiz: an `Attempt` built on the fly (saved quizzes were removed in Phase 1).

- **Backend**: Go (1.23.4 when this plan was written; 1.27.4 since Phase 1), Chi, GORM, SQLite, one binary on `:8090`. Docker binds `127.0.0.1:5173` and `172.17.0.1:5173`, and Caddy publishes it as `notable-llm.dev.m4.casa`.
- **Logic lives inside HTTP handlers**, tied to `http.ResponseWriter`/`*http.Request`. An MCP tool can't call those cleanly.
- **The write path is fragile:**
  - `services.ImportJSON` only reads a file path *on the server*. A remote assistant can't use it: the file is on your laptop or in the conversation, not inside the container.
  - It always creates a **new** source. You can't add questions to an existing one.
  - It doesn't validate. `correct` out of range means no correct answer; more than 6 options gives a label of `"?"`; empty questions are accepted.
  - It ignores the question `id` field, so importing twice creates duplicates.
  - It writes row by row **without a transaction**. One failure leaves half a source behind.
  - `CreateQuiz` ignores DB errors and doesn't check that question IDs belong to the notebook. (Moot: saved quizzes were removed in Phase 1.)
- **No tests** (`agents.md`: "No test suite yet").
- **No auth**, by design for the UI.
- **The official Go SDK** is `github.com/modelcontextprotocol/go-sdk`. The latest is **v1.8.0**, which **requires at least Go 1.25**. The project was on 1.23. Go only supports its two newest releases (1.27 and 1.26 as of November 2026), so Phase 1 moves to 1.27.4.

**Lesson 4: an MCP server makes weaknesses in your write path visible.** A person importing a file they wrote by hand rarely triggers these bugs. A model calling `add_questions` repeatedly will hit every one of them: it retries after timeouts, it sometimes sends slightly wrong data, and it works in batches. Phase 1 fixes the write path before any MCP code is written.

---

## 3. Design: tools for creating content

**Lesson 5: don't mirror your REST API.** There are about 30 routes. Wrapping each as a tool costs context tokens on every turn and makes the model chain many small calls. Design around the jobs in §0.

### 3.1 Tool list

| Tool | Job | Hints¹ | What it does |
|---|---|---|---|
| `list_library` | All | read-only | The whole tree in **one** call: notebooks → groups → sources, with question counts and topics. The model calls this first to find where things go. |
| `create_notebook` | Organise | additive, idempotent | Creates a notebook (name, description, colour, optional parent). If one with the same name already exists under that parent, it **returns the existing one** instead of making a copy. |
| `create_source` | Add sources | additive | Creates a source inside a notebook. Takes an optional `group` path such as `"Domain 2 / Networking"`, creating missing groups along the way. Can include the first batch of questions. |
| `add_questions` | Add sources | additive, idempotent | Adds questions to an existing source. Questions are **inline JSON** in the existing import format. All are checked first; then either all are stored (one transaction) or none are, and the result lists every error by item. `dry_run: true` only checks. |
| `find_questions` | All | read-only | Searches existing questions by notebook, source, topic or text, with paging. Used to avoid duplicates before generating, and to review what a source already covers. |

¹ Tool annotations: `readOnlyHint`, `destructiveHint`, `idempotentHint`. Hosts use them to decide what to auto-approve. They are hints, not security.

**Left out on purpose:** delete, rename and move. Changing or removing content stays in the UI, where you can see what you're doing. Lesson: **the safest tool is the one you don't ship.** If you later find you need one (say, to fix a typo in a question), add one narrow tool rather than general update access.

### 3.2 Design principles for a server that writes

1. **The server enforces the rules (Lesson 2 in practice).** Every question is checked by the server: 2–6 options, `correct` in range, no repeated options, non-empty text and explanation, a topic, length limits. The model writes the questions; the server decides what gets stored.
2. **Errors the model can fix.** Don't fail the whole call with "invalid input". Return `isError: true` with one entry per bad item: `"item 7: 'correct' is 4 but there are only 4 options (0–3)"`. The model fixes item 7 and sends it again. JSON-RPC protocol errors are for real faults (unknown method, server crash), not bad input.
3. **Idempotency.** A model may call a tool again after a timeout or a lost response. `create_notebook` returns the existing notebook; `add_questions` uses each question's `id` (already in the import format but ignored today) and skips ones it has seen, reporting `added: 12, skipped_duplicates: 3`. Running the same call twice must not create twice the content.
4. **All or nothing.** One transaction per call. A source is never left half-imported.
5. **Do the whole job in one call.** `create_source` with `group: "Domain 2 / Networking"` creates the groups it needs, instead of three separate calls. `add_questions` takes the whole batch, not one question per call.
6. **Accept the names people use.** `notebook: "AWS SAA"` works as well as `notebook_id: 7`. If a name matches more than one, return an error listing the matches so the model can pick.
7. **Names and descriptions are prompts.** The model chooses a tool using only its `name`, `description` and input schema. Say *when* to use it and *what it returns*: "Use this after create_source to add more questions. Questions are checked first; on errors nothing is stored and each error names the item." Give every field a description (Go: `jsonschema:"..."` struct tags) and use enums where possible (`mode: practice|exam|review`).
8. **Return what comes next.** Return IDs (for the next call), counts, a short summary, and an app link (`https://notable-llm.dev.m4.casa/folders/7`), so both the model and you know what happened. Use `structuredContent` (from the Go SDK's typed `Out`) plus a short text summary.
9. **Limits.** At most N questions per `add_questions` call, and paging on `find_questions`. One runaway call shouldn't add 5,000 questions or fill the context.

### 3.3 Resources

| URI | Content | Why a resource |
|---|---|---|
| `quiz://guide/question-format` | The question JSON format and the quality rules (one clearly correct answer, plausible wrong options, explanation says *why*, a consistent topic name). | You attach it when asking for new questions, so the model writes them correctly the first time. |
| `quiz://notebooks/{id}` | A notebook's structure: groups and sources (**resource template**: a URI with a parameter). | Attach it as context: "add to this notebook". |
| `quiz://sources/{id}` | All questions in a source. | Attach it to review a source, or to say "write 10 more questions in this style, without repeating these". |

Note the overlap with `list_library` and `find_questions`. Same data, different controller: the **model** calls the tool on its own, while **you** attach the resource. Overlap like this is normal.

### 3.4 Prompts

| Prompt | Arguments | Expands to |
|---|---|---|
| `new-notebook` | subject, outline? | Plan a notebook and group structure for a subject, show the plan to the user, then create it. |
| `generate-questions` | source, count=10, difficulty?, focus? | Write questions from the material in the conversation, following `quiz://guide/question-format`. Check `find_questions` first to avoid repeats. Call `add_questions` with `dry_run: true` first, fix any errors, then store. |

Prompts are where the **order of tool calls** lives. The tools stay simple, and the prompt describes the workflow, for example "check first (dry run), then store".

---

## 4. Architecture

```
backend/
├── main.go                 # wiring: open DB → store → services → handlers/router; later + /mcp and "mcp" subcommand
├── handlers/               # REST layer: parse request → call a service → write JSON; maps domain errors to status codes
├── services/               # rules: validation, transactions, find-or-create, choosing questions (no net/http, no GORM queries)
│   ├── errors.go           #   ErrNotFound, ErrConflict, *ValidationError
│   ├── library.go          #   tree of notebooks/groups/sources; name → ID lookup
│   ├── questions.go        #   Validate([]Item), AddQuestions(sourceID, items) in one transaction
│   ├── importer.go         #   read file → questions.go (the file path is just one input)
├── store/                  # repository layer: GORM only, one struct per table group, no rules
│   ├── store.go            #   Store{Folders, Sources, Questions, …} + InTx(func(*Store) error)
│   └── *.go
└── mcpserver/              # Phase 2+
    ├── server.go           #   New() *mcp.Server: registers everything
    ├── tools.go            #   one func per tool; thin adapters over services/
    ├── resources.go
    ├── prompts.go
    └── server_test.go      #   in-memory client↔server tests
```

**Lesson 6: an MCP server is an adapter, like an HTTP handler.** Both translate a protocol into calls on the same domain layer. If tool code contains SQL or validation rules, the layering is wrong. A good result of doing it this way: the UI's import endpoint gets the same validation, transactions and duplicate check for free.

Why mount on the existing server instead of a separate service: the Pi has little RAM, SQLite prefers one writer process, and Caddy and Docker already route to `:8090`.

---

## 5. Phases

Each phase ends with a commit and a check you can run.

### Phase 1: Fix the write path
**Learn:** why logic has to be shared and safe before you add a second interface (Lessons 4 and 6); layered architecture in Go; refactoring safely.

Steps, in order:
1. **Upgrade Go** to 1.27.4 (`go.mod`, `Dockerfile` → `golang:1.27-alpine`) and run `go mod tidy`.
2. **Characterisation tests.** Before changing structure, write HTTP tests (`httptest` + the real Chi router + a temporary SQLite DB) that record what every endpoint does today.
3. **Refactor, one domain per commit**, into `handlers/` → `services/` → `store/` with explicit wiring from `main.go`. No behaviour changes; the step 2 tests must pass unchanged after every commit.
4. **Fix known bugs, one commit each, each with a test:** missing transactions on multi-step writes and deletes (done, with rollback tests), ignored DB errors (done during the refactor), `CreateFolder` letting the client set the ID (done), a missing or invalid import file returning 500 instead of 400, a malformed notebook update being silently ignored. `CreateQuiz` not checking question ownership became moot: saved quizzes were removed (frontend, backend, then the tables).
4b. **Schema migrations with goose.** goose replaces `AutoMigrate`: a baseline migration of the live schema, then one migration per change (the first drops the saved-quiz tables). A test fails if the migrations and the models drift apart.
5. **New write path (done):** `Validate` (§3.2.1), an `external_id` column, duplicate detection, and `AddQuestions` in one transaction. `ImportJSON` becomes a thin wrapper.

**Check:** the app works as before; `go test ./...` passes; importing the same file twice adds 0 questions; a file with one bad question stores nothing and shows the error.

#### Phase 1 decisions

| Decision | Choice | Why | Rejected |
|---|---|---|---|
| Repository layer | Concrete structs in `store/` plus `Store.InTx` for transactions | Keeps GORM out of services; transactions across several stores stay simple; tests use real SQLite, which is fast | Interfaces + mocks (Java style: more code, tests that check mocks rather than SQL); no repository (services mix rules with queries) |
| Wiring | Explicit constructor injection from `main.go`, no globals | Each test gets its own DB; dependencies are visible; the MCP server reuses the same services object | Global `db.DB` (hidden dependency, one shared DB in tests) |
| Package layout | By layer (`handlers/`, `services/`, `store/`) | Makes the layering easy to see while learning it; close to the current structure | By feature (`notebook/`, `source/`, …): better at scale, bigger move |
| Scope | All domains, not only the content write path | One consistent architecture | Write path only (two styles side by side for a while) |
| Errors | Domain errors (`ErrNotFound`, `ErrConflict`, `*ValidationError`) mapped to status codes in one place in `handlers/` | Services stay free of HTTP; the MCP layer maps the same errors to `isError` results | Status codes carried by service errors (service layer would know about HTTP) |
| Bug fixes | After the refactor, one commit each | Each commit either moves code or changes behaviour, never both, so any regression points to its cause | Fixing during the move |
| Safety net | HTTP characterisation tests before the refactor | Proves the API behaves the same before and after | Service tests only (nothing checks the API stays the same) |
| Duplicates | Match on `external_id` when present, otherwise on normalised question text within the same source | Covers retries, re-imports and the 500 existing questions, which have no stored id | Text only (rewording counts as new; id unused); id only (existing questions can't be matched) |
| Saved quizzes | Removed (UI, API, tables) | Quizzes are always built on the fly; the assistant's job is writing questions, not assembling quizzes. One saved quiz existed and had never been played | Keeping them; validating their question lists |
| MCP "generate quizzes" | Generate questions only | Follows from removing saved quizzes; you build quick quizzes in the app | A tool that starts a ready-to-play attempt |
| Schema migrations | goose, as the only way: embedded SQL migrations run at startup; `AutoMigrate` removed | Shrinking the schema needs explicit migrations; goose embeds in the single binary and allows Go migrations later. A test catches model/migration drift | golang-migrate (most widely used, SQL only); Atlas (generates migrations from GORM models, more tooling); `AutoMigrate` plus ad-hoc SQL (two mechanisms) |
| Topic | Required on every question | Topics drive filtering and the weak-topic stats; every existing question has one | Optional, as the old format allowed |
| `external_id` | Nullable `*string`, unique per source (`data_source_id`, `external_id`) | The 500 old questions have no id; NULLs don't collide in a unique index, `''` would (checked on the live data) | `NOT NULL DEFAULT ''`; a global unique index |
| Duplicates (refined) | Skip a question if the source has the same id **or** the same normalised text; report each skip, don't fail | Text matching also catches old id-less questions re-sent with an id; skipping makes retries safe | Id-only match when an id is given; failing the whole call on a duplicate |
| Go version | 1.27.4 | Newest supported release; the SDK needs at least 1.25, and 1.25 is no longer supported | 1.25 (unsupported) |

All 9 JSON files in `data/` and all 500 questions in the database already pass the planned validation rules, so strict validation won't reject existing content.

### Phase 2: Hello MCP (stdio, one tool)
**Learn:** the handshake, `tools/list`, `tools/call`, and how the Go SDK builds the input schema from a struct.
- Add `github.com/modelcontextprotocol/go-sdk@v1.8.0`.
- `mcpserver.New()` registers `list_library` with `mcp.AddTool(server, &mcp.Tool{...}, handler)`.
- `notable-llm mcp` subcommand → `server.Run(ctx, &mcp.StdioTransport{})`.
- Open it in the **MCP Inspector** (`npx @modelcontextprotocol/inspector ./notable-llm mcp`). Look at the raw JSON-RPC messages, the generated schema and the result.
- **Exercise:** change a field's `jsonschema` description and watch the schema change in the Inspector.
- **Check:** you can call `list_library` from the Inspector and see your notebooks.

#### Phase 2 decisions

| Decision | Choice | Why | Rejected |
|---|---|---|---|
| `list_library` scope | Notebooks, groups and sources with question counts and topics; optional `notebook` (name or id, includes nested notebooks) | One call gives the model its map; the filter keeps it small as the library grows | Tree without topics (needs a second call); notebooks only (REST-style drill-down) |
| What the model reads | A text outline in `content`, typed JSON in `structuredContent` | Hosts show the model `content`; an outline is far more compact than JSON and has ids inline | The SDK default (JSON copied into `content`) |
| Structured shape | Flat lists (notebooks, groups, sources) with parent ids | The SDK can't generate a schema for recursive types (it panicked at startup); flat rows are easy to filter | Hand-written recursive schema with `$ref`; no output schema |
| Server instructions | Short orientation (what the things are, call `list_library` first, the app runs quizzes) | Cheap and in context every turn, so keep it short; detailed rules go in a resource/prompt | None; a detailed guide |
| Entry point | `notable-llm mcp` subcommand on stdio | One binary and one wiring (`newServices`) for REST and MCP | A separate `cmd/` binary |

Observed on the first run: topic names have drifted (`IAM`, `IAM Roles`, `IAM Policies`; `Kubernetes`, `Google Kubernetes Engine`, `GKE Clusters`). New questions should reuse existing topic names: say so in `add_questions` and the question-format guide.

### Phase 3: Notebooks and sources
**Learn:** write tools: validation errors the model can fix, idempotency, dry runs.
- Implement `create_notebook`, `create_source` (with the group path), `add_questions` and `find_questions`.
- Test with `mcp.NewInMemoryTransports()`: connect a real `mcp.Client` to your server in-process and call tools as a host would. Cover these cases: a bad item returns `isError` with that item's index; the same `add_questions` call twice gives `skipped_duplicates`; `dry_run` stores nothing; an unknown notebook name returns the list of near matches.
- Connect a real host: `claude mcp add notable-llm -- /path/to/notable-llm mcp` (with `DB_PATH` set).
- **Exercise:** ask Claude Code to create a notebook and write 10 questions from a page of notes. Read the tool calls it makes. Did it check first? Did it fix its own errors?
- **Check:** the new notebook and source show up in the app on your phone, and a quick quiz built from them plays correctly.

### Phase 4: Streamable HTTP inside the main server (done early, during Phase 2)

#### Phase 4 decisions

| Decision | Choice | Why | Rejected |
|---|---|---|---|
| Where `/mcp` lives | Same port as the app, path `/mcp` | One port and one container; Claude Code on the Pi uses `http://127.0.0.1:5173/mcp`, other devices `https://notable-llm.dev.m4.casa/mcp` | A second port bound to 127.0.0.1 only; a second port behind Caddy with a token |
| Who can reach it | Whoever reaches `notable-llm.dev.m4.casa`: the LAN (`192.168.1.0/24`, IPv6 LAN) and the tailnet, per `ufw`. Accepted as fine. Not reachable from the internet | Your network, your devices | Restricting before write tools exist (Phase 5 remains the place to add a token if that changes) |
| Sessions | Stateless (`StreamableHTTPOptions.Stateless`) | Survives container restarts; state lives in SQLite | Stateful sessions (needed only for elicitation, Phase 6) |
| CORS | `/mcp` is mounted outside the chi router, so the app's allow-all CORS doesn't apply; the SDK's cross-origin protection does | Web pages in your browser must not be able to call or read `/mcp` | Mounting `/mcp` inside the router |
| Localhost protection | Left on; it never triggers in Docker | The SDK checks the server-side address, which inside the container is never localhost (Docker's port mapping and Caddy both arrive on the container IP) | Disabling it |

The stdio subcommand (`notable-llm mcp`) stays for the Inspector and for `docker exec -i notable-llm-app-1 ./notable-llm mcp`.

Original plan for this phase:

**Learn:** HTTP transport, sessions vs stateless mode, DNS-rebinding protection.
- `mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv }, &mcp.StreamableHTTPOptions{...})`, mounted at `/mcp` in `main.go`.
- Decide **stateful or stateless**. Stateless (`Stateless: true`, each request is independent) is simpler and survives restarts. Stateful is needed only for server→client requests such as elicitation. Recommendation: **stateless now.** Everything worth keeping is already in SQLite. Revisit in Phase 6.
- The SDK has built-in localhost/DNS-rebinding protection (`DisableLocalhostProtection`). Behind Caddy, with Host `notable-llm.dev.m4.casa`, check whether it blocks requests. Learn what it protects against before you disable anything.
- Same `mcpserver.New()` as Phase 2. Only the transport changes (Lesson 3). notable-llm can't see files on your laptop, which is why `add_questions` takes inline JSON instead of a path.
- **Check:** `claude mcp add --transport http quiz http://127.0.0.1:5173/mcp` works, and the Inspector works over HTTP.

### Phase 5: Security
**Learn:** MCP's threat model for a server that writes.
- **Who can reach `/mcp`?** The UI has no auth because only you use it on your network. `/mcp` lets an automated agent write to your library. Choose one:
  - (a) Don't route `/mcp` through Caddy; only local access via `127.0.0.1`. Simplest.
  - (b) Static bearer token with the SDK's `auth.RequireBearerToken` middleware and a token from an environment variable. Enough for Claude Code on another machine.
  - (c) Full OAuth 2.1 (the spec's authorization flow). Needed only for claude.ai custom connectors. A good later exercise, not a starting point.
  Recommendation: (a) or (b), and write down why in `agents.md`. This doesn't break the "no auth" rule, which covers users in the UI, not machine access.
- **Prompt injection from material.** The model reads scraped HTML, PDFs and notes before calling your tools. Hidden text in that material could tell it to do something else. Because the server has no delete or update tools, the worst case is unwanted *added* content, which you can remove in the UI. That limit on damage is the main point of leaving destructive tools out.
- **Limits:** cap questions per call, string lengths, and notebooks or sources created per call.
- **Check:** a request to `/mcp` without the token (b) or from outside the Pi (a) is refused.

### Phase 6: Resources, prompts and confirmation
**Learn:** the other two primitives; client-side features.
- Add the resources (§3.3), including the `quiz://notebooks/{id}` template, and the prompts (§3.4).
- Add a `CompletionHandler` so prompt arguments autocomplete notebook and source names.
- **Elicitation:** before a large `add_questions` (say, over 25 items), the server asks the user "Add 40 questions to 'Networking'?" using `ServerSession.Elicit`. This needs stateful mode or multi-round-trip results (§1.2). Compare it with `dry_run`, which needs neither: two ways to confirm, with different trade-offs.
- Update the `import-ace-study-guide` skill to end with `create_source` instead of writing a file (§1.5).
- **Check:** `/generate-questions` appears as a slash command in Claude Code; the skill imports a chapter without touching `data/`.

### Phase 7: Evaluate the design
**Learn:** tools are a UI for a model, so test them the way you'd test a UI.
- Write about 10 realistic requests ("new notebook for Terraform Associate, a group per objective", "extract chapter 5's questions", "add 10 harder questions on IAM conditions", "write 10 questions on my weakest topic"). Run each in Claude Code and record: was the right tool chosen, how many calls did it take, did validation catch bad questions, did it create duplicates, did it recover from errors.
- Improve descriptions, schemas and error messages based on what you see. This loop is where most MCP quality comes from.
- Update `agents.md` with the MCP section (tools, how to run, the security decision).

---

## 6. Glossary

| Term | Meaning |
|---|---|
| Host / client / server | App with the LLM / connector inside it / your capability provider |
| Capability negotiation | Both sides say which features they support when the connection starts |
| Tool | Model-controlled action with a JSON Schema input (and optional output schema) |
| Resource / resource template | App-controlled read-only data at a URI / URI with `{params}` |
| Prompt | User-controlled message template with arguments |
| `structuredContent` | Typed JSON result of a tool, alongside the human-readable `content` |
| `isError` | Tool-level failure the model should read and recover from |
| Annotations | Hints (`readOnlyHint`, `destructiveHint`, `idempotentHint`) that hosts use for approval UX |
| Idempotent | Calling it twice has the same effect as calling it once |
| Dry run | Check the input and report what would happen, without storing anything |
| Elicitation / sampling | Server asks the user for input / server asks the client's LLM for a completion |
| Stateless HTTP | Each request is self-contained, with no MCP session to keep |

## 7. References

- Spec and concepts: https://modelcontextprotocol.io (read *Architecture*, then *Server features → Tools*)
- Go SDK: https://github.com/modelcontextprotocol/go-sdk. The `examples/server/` folder (`hello`, `everything`, `memory`, `middleware`) is the best reference when writing code.
- MCP Inspector: https://github.com/modelcontextprotocol/inspector
- Claude Code MCP setup: https://code.claude.com/docs/en/mcp
