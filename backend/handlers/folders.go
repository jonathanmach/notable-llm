package handlers

import (
	"encoding/json"
	"net/http"
	"quiz-app/backend/services"
)

func (a *API) ListFolders(w http.ResponseWriter, r *http.Request) {
	folders, err := a.notebooks.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOK(w, folders)
}

func (a *API) CreateFolder(w http.ResponseWriter, r *http.Request) {
	var in services.CreateNotebookInput
	if !decode(w, r, &in) {
		return
	}
	f, err := a.notebooks.Create(r.Context(), in)
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOK(w, f)
}

func (a *API) UpdateFolder(w http.ResponseWriter, r *http.Request) {
	var in services.UpdateNotebookInput
	// A malformed body is ignored rather than rejected, as before.
	_ = json.NewDecoder(r.Body).Decode(&in)
	f, err := a.notebooks.Update(r.Context(), idParam(r, "id"), in)
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOK(w, f)
}

func (a *API) DeleteFolder(w http.ResponseWriter, r *http.Request) {
	if err := a.notebooks.Delete(r.Context(), idParam(r, "id")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
