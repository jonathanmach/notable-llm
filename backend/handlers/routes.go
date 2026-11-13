package handlers

import "github.com/go-chi/chi/v5"

// Routes registers every /api endpoint on r.
func (a *API) Routes(r chi.Router) {
	// Notebooks
	r.Get("/folders", a.ListFolders)
	r.Post("/folders", a.CreateFolder)
	r.Put("/folders/{id}", a.UpdateFolder)
	r.Delete("/folders/{id}", a.DeleteFolder)
	r.Get("/folders/{id}/analytics", a.GetFolderAnalytics)

	// Sources (notebook-scoped)
	r.Get("/folders/{fid}/datasources", a.ListDataSources)
	r.Post("/folders/{fid}/datasources/import", a.ImportDataSource)
	r.Patch("/datasources/{id}", a.UpdateDataSource)
	r.Delete("/datasources/{id}", a.DeleteDataSource)

	// Groups (nested containers for sources within a notebook)
	r.Get("/folders/{fid}/datasource-folders", a.ListDataSourceFolders)
	r.Post("/folders/{fid}/datasource-folders", a.CreateDataSourceFolder)
	r.Patch("/datasource-folders/{id}", a.UpdateDataSourceFolder)
	r.Delete("/datasource-folders/{id}", a.DeleteDataSourceFolder)

	// Questions + topics (for building quick quizzes)
	r.Get("/questions", a.ListQuestions)
	r.Get("/topics", a.ListTopics)

	// Ephemeral attempt
	r.Post("/folders/{fid}/attempts", a.StartEphemeralAttempt)

	// In-progress attempts for a notebook (resume list)
	r.Get("/folders/{fid}/attempts/active", a.ListActiveAttempts)

	// Attempt detail + submit
	r.Get("/attempts/{id}", a.GetAttempt)
	r.Delete("/attempts/{id}", a.DeleteAttempt)
	r.Post("/attempts/{id}/responses", a.SubmitResponse)
	r.Patch("/attempts/{id}/complete", a.CompleteAttempt)

	// Flagged questions (attempt-scoped)
	r.Post("/attempts/{aid}/flagged-questions", a.CreateFlag)
	r.Delete("/attempts/{aid}/flagged-questions/{qid}", a.DeleteFlag)
}
