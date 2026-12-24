package handlers

import (
	"net/http"
	"notable-llm/backend/services"
)

func (a *API) ListDataSourceFolders(w http.ResponseWriter, r *http.Request) {
	groups, err := a.groups.List(r.Context(), idParam(r, "fid"))
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOK(w, groups)
}

func (a *API) CreateDataSourceFolder(w http.ResponseWriter, r *http.Request) {
	var in services.CreateGroupInput
	if !decode(w, r, &in) {
		return
	}
	g, err := a.groups.Create(r.Context(), idParam(r, "fid"), in)
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOK(w, g)
}

func (a *API) UpdateDataSourceFolder(w http.ResponseWriter, r *http.Request) {
	ctx, id := r.Context(), idParam(r, "id")
	// A missing group is reported before a malformed body, as before.
	if _, err := a.groups.Get(ctx, id); err != nil {
		writeError(w, err)
		return
	}
	var in services.UpdateGroupInput
	if !decode(w, r, &in) {
		return
	}
	g, err := a.groups.Update(ctx, id, in)
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOK(w, g)
}

func (a *API) DeleteDataSourceFolder(w http.ResponseWriter, r *http.Request) {
	cascade := r.URL.Query().Get("cascade") == "true"
	if err := a.groups.Delete(r.Context(), idParam(r, "id"), cascade); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
