package main

import (
	"fmt"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"quiz-app/backend/db"
	"quiz-app/backend/handlers"
	"quiz-app/backend/services"
	"quiz-app/backend/store"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"gorm.io/gorm"
)

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "../data/quiz.db"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}

	gdb, err := db.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	api := newApp(gdb)

	staticDir := filepath.Join(filepath.Dir(os.Args[0]), "static")
	r := newRouter(api, staticDir, true)

	fmt.Printf("Quiz API listening on :%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

// newApp wires the layers together: database → store → services → REST
// handlers. Each layer gets what it needs passed in; nothing reaches for a
// global. Tests call this with their own temporary database.
func newApp(gdb *gorm.DB) *handlers.API {
	db.DB = gdb // for handlers not yet moved to the store layer

	st := store.New(gdb)
	return handlers.New(handlers.Services{
		Notebooks: services.NewNotebooks(st),
		Groups:    services.NewGroups(st),
		Sources:   services.NewSources(st),
		Questions: services.NewQuestions(st),
		Quizzes:   services.NewQuizzes(st),
		Attempts:  services.NewAttempts(st),
		Analytics: services.NewAnalytics(st),
	})
}

// newRouter builds the HTTP router: middleware, the frontend (when staticDir
// exists) and the /api routes. Tests call it directly with logging off.
func newRouter(api *handlers.API, staticDir string, logRequests bool) http.Handler {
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
