package main

import (
	"context"
	"fmt"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"notable-llm/backend/db"
	"notable-llm/backend/handlers"
	"notable-llm/backend/mcpserver"
	"notable-llm/backend/services"
	"notable-llm/backend/store"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"gorm.io/gorm"
)

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "../data/quiz.db"
	}
	gdb, err := db.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	svc := newServices(gdb)

	// "notable-llm mcp" runs the MCP server on stdin/stdout for a local client
	// (MCP Inspector, Claude Code). stdout carries the protocol, so nothing
	// else may print there; the log package writes to stderr.
	if len(os.Args) > 1 && os.Args[1] == "mcp" {
		if err := svc.mcp().Run(context.Background(), &mcp.StdioTransport{}); err != nil {
			log.Fatal(err)
		}
		return
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}
	staticDir := filepath.Join(filepath.Dir(os.Args[0]), "static")
	r := newRouter(svc.api(), svc.mcpHTTP(), staticDir, true)

	fmt.Printf("Quiz API listening on :%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

// appServices holds one instance of every service. The REST API and the MCP
// server are both built from it, so they share the same rules and store.
type appServices struct {
	notebooks *services.Notebooks
	groups    *services.Groups
	sources   *services.Sources
	questions *services.Questions
	attempts  *services.Attempts
	analytics *services.Analytics
	library   *services.Library
}

// newServices wires database → store → services. Nothing reaches for a
// global; tests call this with their own temporary database.
func newServices(gdb *gorm.DB) appServices {
	st := store.New(gdb)
	return appServices{
		notebooks: services.NewNotebooks(st),
		groups:    services.NewGroups(st),
		sources:   services.NewSources(st),
		questions: services.NewQuestions(st),
		attempts:  services.NewAttempts(st),
		analytics: services.NewAnalytics(st),
		library:   services.NewLibrary(st),
	}
}

// api builds the REST layer on the services.
func (s appServices) api() *handlers.API {
	return handlers.New(handlers.Services{
		Notebooks: s.notebooks,
		Groups:    s.groups,
		Sources:   s.sources,
		Questions: s.questions,
		Attempts:  s.attempts,
		Analytics: s.analytics,
	})
}

// mcp builds the MCP server on the services.
func (s appServices) mcp() *mcp.Server {
	return mcpserver.New(mcpserver.Services{Library: s.library})
}

// mcpHTTP serves the MCP server over Streamable HTTP. It is stateless: each
// request stands alone, so clients survive restarts and nothing is kept in
// memory between calls (everything lasting is in SQLite).
func (s appServices) mcpHTTP() http.Handler {
	server := s.mcp()
	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: true})
}

// newRouter builds the HTTP handler: /mcp (when mcpHandler isn't nil), the
// /api routes and the frontend (when staticDir exists). Tests call it
// directly with logging off.
//
// /mcp sits outside the chi router on purpose: the router's CORS middleware
// allows every origin, which must not apply to the MCP endpoint. The SDK
// applies its own cross-origin protection there.
func newRouter(api *handlers.API, mcpHandler http.Handler, staticDir string, logRequests bool) http.Handler {
	app := newAppRouter(api, staticDir, logRequests)
	if mcpHandler == nil {
		return app
	}
	if logRequests {
		mcpHandler = middleware.Logger(mcpHandler)
	}
	mux := http.NewServeMux()
	mux.Handle("/mcp", mcpHandler)
	mux.Handle("/", app)
	return mux
}

// newAppRouter is the app itself: middleware, frontend and /api.
func newAppRouter(api *handlers.API, staticDir string, logRequests bool) http.Handler {
	r := chi.NewRouter()
	if logRequests {
		r.Use(middleware.Logger)
	}
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Content-Type"},
	}))

	// Serve embedded frontend if static dir exists (Docker production build)
	if info, err := os.Stat(staticDir); err == nil && info.IsDir() {
		// Alpine ships no MIME table entry for the PWA manifest.
		_ = mime.AddExtensionType(".webmanifest", "application/manifest+json")
		fs := http.FileServer(http.Dir(staticDir))
		r.Get("/*", func(w http.ResponseWriter, r *http.Request) {
			path := filepath.Join(staticDir, r.URL.Path)
			if _, err := os.Stat(path); os.IsNotExist(err) {
				w.Header().Set("Cache-Control", "no-cache")
				http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
				return
			}
			// The app shell must revalidate so installed PWAs pick up new deploys;
			// hashed assets under /assets can be cached normally.
			switch filepath.Base(r.URL.Path) {
			case "sw.js", "registerSW.js", "index.html", "manifest.webmanifest", "/":
				w.Header().Set("Cache-Control", "no-cache")
			}
			fs.ServeHTTP(w, r)
		})
	}

	r.Route("/api", api.Routes)

	return r
}
