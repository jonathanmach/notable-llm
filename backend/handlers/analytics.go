package handlers

import "net/http"

func (a *API) GetFolderAnalytics(w http.ResponseWriter, r *http.Request) {
	report, err := a.analytics.ForNotebook(r.Context(), idParam(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOK(w, report)
}
