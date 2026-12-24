# notable-llm

Self-hosted, mobile-first study desk and quiz app with an embedded Model Context Protocol (MCP) server for managing study notebooks, source groups, and question banks.

## Stack

- **Backend:** Go (Chi, GORM, SQLite, goose migrations, official MCP Go SDK)
- **Frontend:** Vue 3, TypeScript, Vite, Tailwind CSS v4, TanStack Vue Query, Vue Router, PWA
- **Deployment:** Single Docker container serving the REST API, `/mcp` endpoint, and built Vue SPA on port `8090`

## Running Locally

```bash
# Backend (Go 1.27+)
cd backend
go run .
go test ./...

# Frontend
cd frontend
npm install
npm run dev
```

## Docker

```bash
docker compose up --build -d
```

## MCP Server

The binary exposes an MCP server over both Streamable HTTP (`/mcp`) and stdio (`./notable-llm mcp`). See [docs/mcp-server-plan.md](docs/mcp-server-plan.md) for architecture and roadmap details.
