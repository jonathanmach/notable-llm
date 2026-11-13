package handlers

import (
	"errors"
	"net/http"
	"quiz-app/backend/services"
	"strconv"
	"strings"
)

// parseIDList parses "1,2,3", skipping anything that isn't a positive integer.
func parseIDList(s string) []uint {
	if s == "" {
		return nil
	}
	var ids []uint
	for _, p := range strings.Split(s, ",") {
		if id, err := strconv.Atoi(strings.TrimSpace(p)); err == nil && id > 0 {
			ids = append(ids, uint(id))
		}
	}
	return ids
}

func (a *API) ListDataSources(w http.ResponseWriter, r *http.Request) {
	sources, err := a.sources.List(r.Context(), idParam(r, "fid"))
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOK(w, sources)
}

func (a *API) ImportDataSource(w http.ResponseWriter, r *http.Request) {
	var in services.ImportSourceInput
	if !decode(w, r, &in) {
		return
	}
	ds, err := a.sources.ImportFile(r.Context(), idParam(r, "fid"), in)
	var invalid *services.ValidationError
	switch {
	case errors.As(err, &invalid):
		writeError(w, err)
	case err != nil:
		// File and JSON problems are reported as 500 with the reason, as
		// before. (They are really bad input; Phase 1 step 5 revisits this.)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	default:
		jsonOK(w, ds)
	}
}

func (a *API) UpdateDataSource(w http.ResponseWriter, r *http.Request) {
	ctx, id := r.Context(), idParam(r, "id")
	if _, err := a.sources.Get(ctx, id); err != nil {
		writeError(w, err)
		return
	}
	var in services.UpdateSourceInput
	if !decode(w, r, &in) {
		return
	}
	ds, err := a.sources.Update(ctx, id, in)
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOK(w, ds)
}

func (a *API) DeleteDataSource(w http.ResponseWriter, r *http.Request) {
	if err := a.sources.Delete(r.Context(), idParam(r, "id")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) ListQuestions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	in := services.QuestionQuery{
		SourceIDs:   parseIDList(q.Get("datasource")),
		GroupIDs:    parseIDList(q.Get("datasource_folder")),
		WrongOnly:   q.Get("wrong_only") == "true",
		FlaggedOnly: q.Get("flagged_only") == "true",
		Combinator:  strings.ToLower(q.Get("filter_combinator")),
	}
	// topic may repeat (?topic=A&topic=B) to match any of several topics.
	for _, t := range q["topic"] {
		if t != "" {
			in.Topics = append(in.Topics, t)
		}
	}
	if f := q.Get("folder"); f != "" {
		// An unparsable notebook id matches nothing, as before.
		id, _ := strconv.ParseUint(f, 10, 0)
		nb := uint(id)
		in.NotebookID = &nb
	}
	in.Limit, _ = strconv.Atoi(q.Get("limit"))

	questions, err := a.questions.List(r.Context(), in)
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOK(w, questions)
}

func (a *API) ListTopics(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	topics, err := a.questions.Topics(r.Context(), parseIDList(q.Get("datasource")), parseIDList(q.Get("datasource_folder")))
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOK(w, topics)
}
