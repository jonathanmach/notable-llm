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

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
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

	db.Init(dbPath)

	staticDir := filepath.Join(filepath.Dir(os.Args[0]), "static")
	r := newRouter(staticDir, true)

	fmt.Printf("Quiz API listening on :%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

// newRouter builds the HTTP router: middleware, the frontend (when staticDir
// exists) and the /api routes. Tests call it directly with logging off.
func newRouter(staticDir string, logRequests bool) http.Handler {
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

	r.Route("/api", func(r chi.Router) {
		// Folders
		r.Get("/folders", handlers.ListFolders)
		r.Post("/folders", handlers.CreateFolder)
		r.Put("/folders/{id}", handlers.UpdateFolder)
		r.Delete("/folders/{id}", handlers.DeleteFolder)
		r.Get("/folders/{id}/analytics", handlers.GetFolderAnalytics)

		// Data sources (folder-scoped)
		r.Get("/folders/{fid}/datasources", handlers.ListDataSources)
		r.Post("/folders/{fid}/datasources/import", handlers.ImportDataSource)
		r.Patch("/datasources/{id}", handlers.UpdateDataSource)
		r.Delete("/datasources/{id}", handlers.DeleteDataSource)

		// Data source folders (nested groups within a top-level folder)
		r.Get("/folders/{fid}/datasource-folders", handlers.ListDataSourceFolders)
		r.Post("/folders/{fid}/datasource-folders", handlers.CreateDataSourceFolder)
		r.Patch("/datasource-folders/{id}", handlers.UpdateDataSourceFolder)
		r.Delete("/datasource-folders/{id}", handlers.DeleteDataSourceFolder)

		// Questions + topics (for quiz/attempt creation)
		r.Get("/questions", handlers.ListQuestions)
		r.Get("/topics", handlers.ListTopics)

		// Saved quizzes
		r.Get("/folders/{fid}/quizzes", handlers.ListQuizzes)
		r.Post("/folders/{fid}/quizzes", handlers.CreateQuiz)
		r.Delete("/quizzes/{id}", handlers.DeleteQuiz)
		r.Get("/quizzes/{id}", handlers.GetQuizWithQuestions)

		// Play / retake saved quizzes → creates an Attempt
		r.Post("/quizzes/{id}/play", handlers.PlayQuiz)
		r.Post("/quizzes/{id}/retake", handlers.RetakeQuiz)

		// Ephemeral attempt
		r.Post("/folders/{fid}/attempts", handlers.StartEphemeralAttempt)

		// In-progress attempts for a folder (resume list)
		r.Get("/folders/{fid}/attempts/active", handlers.ListActiveAttempts)

		// Attempt detail + submit
		r.Get("/attempts/{id}", handlers.GetAttempt)
		r.Delete("/attempts/{id}", handlers.DeleteAttempt)
		r.Post("/attempts/{id}/responses", handlers.SubmitResponse)
		r.Patch("/attempts/{id}/complete", handlers.CompleteAttempt)

		// Flagged questions (attempt-scoped)
		r.Post("/attempts/{aid}/flagged-questions", handlers.CreateFlag)
		r.Delete("/attempts/{aid}/flagged-questions/{qid}", handlers.DeleteFlag)
	})

	return r
}
