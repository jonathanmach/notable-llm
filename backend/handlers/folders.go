package handlers

import (
	"net/http"
	"notable-llm/backend/services"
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
	ctx, id := r.Context(), idParam(r, "id")
	if _, err := a.notebooks.Get(ctx, id); err != nil {
		writeError(w, err)
		return
	}
	var in services.UpdateNotebookInput
	if !decode(w, r, &in) {
		return
	}
	f, err := a.notebooks.Update(ctx, id, in)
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
