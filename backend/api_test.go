package main

// Characterisation tests: they record what the REST API does today, quirks
// included, so the layering refactor can prove it changed nothing. A test
// marked "QUIRK" pins behaviour we intend to fix later; the fix commit changes
// that test on purpose.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"notable-llm/backend/db"
	"notable-llm/backend/store"
	"strings"
	"testing"

	"gorm.io/gorm"
)

// ---- test harness ----------------------------------------------------------

type api struct {
	t   *testing.T
	srv http.Handler
	dir string
	db  *gorm.DB
}

func newAPI(t *testing.T) *api {
	t.Helper()
	dir := t.TempDir()
	gdb, err := db.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := gdb.DB(); err == nil {
			sqlDB.Close()
		}
	})
	return &api{t: t, srv: newRouter(newServices(gdb).api(), nil, filepath.Join(dir, "no-static"), false), dir: dir, db: gdb}
}

// do sends a request and returns the status code and raw body.
func (a *api) do(method, path string, body any) (int, []byte) {
	a.t.Helper()
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			a.t.Fatal(err)
		}
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, r)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	a.srv.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

// doRaw sends body exactly as given, for testing malformed requests.
func (a *api) doRaw(method, path, body string) (int, []byte) {
	a.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	a.srv.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

// json sends a request, checks the status and decodes the body into out.
func (a *api) json(method, path string, body any, wantStatus int, out any) {
	a.t.Helper()
	code, raw := a.do(method, path, body)
	if code != wantStatus {
		a.t.Fatalf("%s %s: status %d, want %d; body: %s", method, path, code, wantStatus, raw)
	}
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			a.t.Fatalf("%s %s: decode %q: %v", method, path, raw, err)
		}
	}
}

type obj = map[string]any

func num(v any) int { return int(v.(float64)) }

// writeBank writes a question bank in the import format and returns its path.
// Each question i has topic topics[i % len(topics)] and option B correct.
func (a *api) writeBank(name string, n int, topics ...string) string {
	a.t.Helper()
	if len(topics) == 0 {
		topics = []string{"General"}
	}
	qs := make([]obj, n)
	for i := range qs {
		qs[i] = obj{
			"id":          fmt.Sprintf("%s-%d", name, i),
			"question":    fmt.Sprintf("%s question %d?", name, i),
			"options":     []string{"opt A", "opt B", "opt C", "opt D"},
			"correct":     1,
			"explanation": "because B",
			"topic":       topics[i%len(topics)],
		}
	}
	b, _ := json.Marshal(qs)
	p := filepath.Join(a.dir, name+".json")
	if err := os.WriteFile(p, b, 0o644); err != nil {
		a.t.Fatal(err)
	}
	return p
}

func (a *api) folder(name string) int {
	var f obj
	a.json("POST", "/api/folders", obj{"name": name}, 200, &f)
	return num(f["id"])
}

func (a *api) importBank(fid int, name string, n int, topics ...string) obj {
	var ds obj
	a.json("POST", fmt.Sprintf("/api/folders/%d/datasources/import", fid),
		obj{"name": name, "file_path": a.writeBank(name, n, topics...)}, 200, &ds)
	return ds
}

func (a *api) questions(query string) []obj {
	var qs []obj
	a.json("GET", "/api/questions?"+query, nil, 200, &qs)
	return qs
}

// topicID returns the id of the top-level topic called name.
func (a *api) topicID(name string) int {
	a.t.Helper()
	var topics []obj
	a.json("GET", "/api/topics", nil, 200, &topics)
	for _, tp := range topics {
		if tp["name"] == name && tp["parent_id"] == nil {
			return num(tp["id"])
		}
	}
	a.t.Fatalf("no topic %q in %v", name, topics)
	return 0
}

func ids(items []obj, key string) []int {
	out := make([]int, len(items))
	for i, it := range items {
		out[i] = num(it[key])
	}
	return out
}

// correctChoice / wrongChoice return a choice id from a question with choices.
func correctChoice(q obj) int { return pickChoice(q, true) }
func wrongChoice(q obj) int   { return pickChoice(q, false) }
func pickChoice(q obj, correct bool) int {
	for _, c := range q["choices"].([]any) {
		c := c.(obj)
		if c["is_correct"].(bool) == correct {
			return num(c["id"])
		}
	}
	panic("no matching choice")
}

// ---- folders (notebooks) ---------------------------------------------------

func TestFolders_CreateListUpdate(t *testing.T) {
	a := newAPI(t)
	var f obj
	a.json("POST", "/api/folders", obj{"name": "GCP", "description": "d", "color": "#fff"}, 200, &f)
	if f["name"] != "GCP" || f["color"] != "#fff" || f["parent_id"] != nil || f["created_at"] == nil {
		t.Fatalf("unexpected folder: %v", f)
	}
	id := num(f["id"])
	second := a.folder("Second")

	var list []obj
	a.json("GET", "/api/folders", nil, 200, &list)
	if got := ids(list, "id"); len(got) != 2 || got[0] != second || got[1] != id {
		t.Fatalf("list order (newest first) = %v", got)
	}

	var upd obj
	a.json("PUT", fmt.Sprintf("/api/folders/%d", id), obj{"name": "GCP ACE", "parent_id": second}, 200, &upd)
	if upd["name"] != "GCP ACE" || num(upd["parent_id"]) != second || upd["color"] != "#fff" {
		t.Fatalf("update result: %v", upd)
	}
}

func TestFolders_UpdateIsPartial(t *testing.T) {
	// The UI renames with {name} only and moves to the top level with
	// {"parent_id": null}. A missing field must keep its value; an explicit
	// null must clear it.
	a := newAPI(t)
	parent := a.folder("parent")
	var f obj
	a.json("POST", "/api/folders", obj{"name": "child", "description": "keep me", "color": "#abc", "parent_id": parent}, 200, &f)
	p := fmt.Sprintf("/api/folders/%d", num(f["id"]))

	a.json("PUT", p, obj{"name": "renamed"}, 200, &f)
	if f["name"] != "renamed" || num(f["parent_id"]) != parent || f["description"] != "keep me" || f["color"] != "#abc" {
		t.Fatalf("rename changed other fields: %v", f)
	}
	a.json("PUT", p, obj{"parent_id": nil}, 200, &f)
	if f["parent_id"] != nil || f["name"] != "renamed" {
		t.Fatalf("move to top level: %v", f)
	}
	var list []obj
	a.json("GET", "/api/folders", nil, 200, &list)
	for _, it := range list {
		if num(it["id"]) == num(f["id"]) && it["parent_id"] != nil {
			t.Fatalf("parent_id not cleared in DB: %v", it)
		}
	}
}

func TestFolders_UpdateRejectsMalformedBody(t *testing.T) {
	a := newAPI(t)
	var f obj
	a.json("POST", "/api/folders", obj{"name": "keep", "color": "#abc"}, 200, &f)
	p := fmt.Sprintf("/api/folders/%d", num(f["id"]))
	// Valid JSON up to "name", then cut off: must not be half-applied.
	if code, _ := a.doRaw("PUT", p, `{"name": "changed", "color": `); code != 400 {
		t.Fatalf("malformed body: %d, want 400", code)
	}
	var list []obj
	a.json("GET", "/api/folders", nil, 200, &list)
	if list[0]["name"] != "keep" || list[0]["color"] != "#abc" {
		t.Fatalf("notebook changed by a rejected request: %v", list[0])
	}
	if code, _ := a.doRaw("PUT", "/api/folders/999", `{"name":`); code != 404 {
		t.Errorf("missing notebook with malformed body: %d, want 404", code)
	}
}

func TestFolders_UpdateErrors(t *testing.T) {
	a := newAPI(t)
	parent := a.folder("parent")
	child := a.folder("child")
	a.json("PUT", fmt.Sprintf("/api/folders/%d", child), obj{"parent_id": parent}, 200, nil)

	if code, _ := a.do("PUT", "/api/folders/999", obj{"name": "x"}); code != 404 {
		t.Errorf("missing folder: %d, want 404", code)
	}
	if code, _ := a.do("PUT", fmt.Sprintf("/api/folders/%d", parent), obj{"parent_id": parent}); code != 400 {
		t.Errorf("own parent: %d, want 400", code)
	}
	if code, _ := a.do("PUT", fmt.Sprintf("/api/folders/%d", parent), obj{"parent_id": child}); code != 400 {
		t.Errorf("cycle: %d, want 400", code)
	}
	if code, _ := a.do("PUT", fmt.Sprintf("/api/folders/%d", child), obj{"parent_id": 999}); code != 400 {
		t.Errorf("missing parent: %d, want 400", code)
	}
}

func TestFolders_CreateIgnoresClientIDAndTime(t *testing.T) {
	a := newAPI(t)
	var f obj
	a.json("POST", "/api/folders", obj{"id": 42, "name": "chosen id", "created_at": "2001-01-01T00:00:00Z"}, 200, &f)
	if num(f["id"]) == 42 {
		t.Fatalf("client chose the id")
	}
	if f["created_at"] == "2001-01-01T00:00:00Z" {
		t.Fatalf("client chose created_at")
	}
}

func TestFolders_DeleteCascades(t *testing.T) {
	a := newAPI(t)
	root := a.folder("root")
	sub := a.folder("sub")
	a.json("PUT", fmt.Sprintf("/api/folders/%d", sub), obj{"parent_id": root}, 200, nil)
	other := a.folder("other")
	ds := a.importBank(sub, "bank", 3)
	a.importBank(other, "keep", 2)

	qs := a.questions(fmt.Sprintf("datasource=%d", num(ds["id"])))
	var att obj
	a.json("POST", fmt.Sprintf("/api/folders/%d/attempts", sub), obj{"mode": "practice", "question_ids": ids(qs, "id")}, 200, &att)

	if code, _ := a.do("DELETE", fmt.Sprintf("/api/folders/%d", root), nil); code != 204 {
		t.Fatalf("delete: %d", code)
	}
	var list []obj
	a.json("GET", "/api/folders", nil, 200, &list)
	if got := ids(list, "id"); len(got) != 1 || got[0] != other {
		t.Fatalf("folders left = %v, want only %d", got, other)
	}
	if n := len(a.questions("")); n != 2 {
		t.Fatalf("questions left = %d, want 2 (other folder's)", n)
	}
	if code, _ := a.do("GET", fmt.Sprintf("/api/attempts/%d", num(att["id"])), nil); code != 404 {
		t.Fatalf("attempt still there: %d", code)
	}
}

// ---- data source groups ----------------------------------------------------

func TestGroups_CreateListUpdate(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	otherFid := a.folder("other")
	var g1, g2 obj
	a.json("POST", fmt.Sprintf("/api/folders/%d/datasource-folders", fid), obj{"name": "Ch 1"}, 200, &g1)
	a.json("POST", fmt.Sprintf("/api/folders/%d/datasource-folders", fid), obj{"name": "Sub", "parent_id": g1["id"]}, 200, &g2)
	if num(g2["parent_id"]) != num(g1["id"]) || num(g2["folder_id"]) != fid {
		t.Fatalf("g2 = %v", g2)
	}

	var list []obj
	a.json("GET", fmt.Sprintf("/api/folders/%d/datasource-folders", fid), nil, 200, &list)
	if got := ids(list, "id"); len(got) != 2 || got[0] != num(g1["id"]) {
		t.Fatalf("list (id asc) = %v", got)
	}

	// parent from another notebook is rejected
	var foreign obj
	a.json("POST", fmt.Sprintf("/api/folders/%d/datasource-folders", otherFid), obj{"name": "F"}, 200, &foreign)
	if code, _ := a.do("POST", fmt.Sprintf("/api/folders/%d/datasource-folders", fid), obj{"name": "x", "parent_id": foreign["id"]}); code != 400 {
		t.Errorf("foreign parent: %d, want 400", code)
	}

	g1p := fmt.Sprintf("/api/datasource-folders/%d", num(g1["id"]))
	g2p := fmt.Sprintf("/api/datasource-folders/%d", num(g2["id"]))
	var upd obj
	a.json("PATCH", g1p, obj{"name": "Chapter 1"}, 200, &upd)
	if upd["name"] != "Chapter 1" {
		t.Fatalf("rename: %v", upd)
	}
	if code, _ := a.do("PATCH", g1p, obj{"parent_id": g1["id"]}); code != 400 {
		t.Errorf("own parent: %d", code)
	}
	if code, _ := a.do("PATCH", g1p, obj{"parent_id": g2["id"]}); code != 400 {
		t.Errorf("cycle: %d", code)
	}
	a.json("PATCH", g2p, obj{"parent_id": nil}, 200, &upd)
	if upd["parent_id"] != nil {
		t.Fatalf("clear parent: %v", upd)
	}
	if code, _ := a.do("PATCH", "/api/datasource-folders/999", obj{"name": "x"}); code != 404 {
		t.Errorf("missing: %d", code)
	}
}

func TestGroups_DeleteNonEmpty(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	var g obj
	a.json("POST", fmt.Sprintf("/api/folders/%d/datasource-folders", fid), obj{"name": "G"}, 200, &g)
	ds := a.importBank(fid, "bank", 2)
	a.json("PATCH", fmt.Sprintf("/api/datasources/%d", num(ds["id"])), obj{"data_source_folder_id": g["id"]}, 200, nil)

	gp := fmt.Sprintf("/api/datasource-folders/%d", num(g["id"]))
	var conflict obj
	a.json("DELETE", gp, nil, 409, &conflict)
	if conflict["error"] != "folder not empty" || num(conflict["datasource_count"]) != 1 || num(conflict["child_folder_count"]) != 0 {
		t.Fatalf("409 body: %v", conflict)
	}
	if code, _ := a.do("DELETE", gp+"?cascade=true", nil); code != 204 {
		t.Fatalf("cascade delete: %d", code)
	}
	if n := len(a.questions("")); n != 0 {
		t.Fatalf("questions left: %d", n)
	}
	if code, _ := a.do("DELETE", gp, nil); code != 404 {
		t.Fatalf("delete missing: %d", code)
	}
}

// ---- data sources and questions --------------------------------------------

func TestSources_ImportAndList(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	ds := a.importBank(fid, "bank", 3, "IAM", "VPC")
	if num(ds["question_count"]) != 3 || ds["format"] != "json" || ds["name"] != "bank" {
		t.Fatalf("import result: %v", ds)
	}

	var list []obj
	a.json("GET", fmt.Sprintf("/api/folders/%d/datasources", fid), nil, 200, &list)
	if len(list) != 1 || num(list[0]["id"]) != num(ds["id"]) {
		t.Fatalf("list: %v", list)
	}

	qs := a.questions(fmt.Sprintf("datasource=%d", num(ds["id"])))
	if len(qs) != 3 {
		t.Fatalf("questions: %d", len(qs))
	}
	q := qs[0]
	if q["type"] != "mcq" || q["explanation"] != "because B" || q["external_id"] != "bank-0" {
		t.Fatalf("question: %v", q)
	}
	choices := q["choices"].([]any)
	labels := ""
	for _, c := range choices {
		c := c.(obj)
		labels += c["label"].(string)
		if c["is_correct"].(bool) != (c["label"] == "B") {
			t.Fatalf("choice %v correctness wrong", c)
		}
	}
	if labels != "ABCD" {
		t.Fatalf("labels = %s", labels)
	}
}

func TestSources_ImportErrors(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	imp := fmt.Sprintf("/api/folders/%d/datasources/import", fid)
	if code, body := a.do("POST", imp, obj{"name": "x", "file_path": "/nope.json"}); code != 400 || !strings.Contains(string(body), "cannot open file") {
		t.Errorf("missing file: %d %q, want 400 'cannot open file'", code, body)
	}
	bad := filepath.Join(a.dir, "bad.json")
	os.WriteFile(bad, []byte(`[{"question": "unterminated`), 0o644)
	if code, body := a.do("POST", imp, obj{"name": "x", "file_path": bad}); code != 400 || !strings.Contains(string(body), "invalid JSON") {
		t.Errorf("invalid JSON: %d %q, want 400 'invalid JSON'", code, body)
	}
	var sources []obj
	a.json("GET", fmt.Sprintf("/api/folders/%d/datasources", fid), nil, 200, &sources)
	if len(sources) != 0 {
		t.Errorf("failed imports left sources behind: %v", sources)
	}
	other := a.folder("other")
	var g obj
	a.json("POST", fmt.Sprintf("/api/folders/%d/datasource-folders", other), obj{"name": "G"}, 200, &g)
	if code, _ := a.do("POST", fmt.Sprintf("/api/folders/%d/datasources/import", fid), obj{"name": "x", "file_path": a.writeBank("b", 1), "parent_id": g["id"]}); code != 400 {
		t.Errorf("foreign group: %d, want 400", code)
	}
}

func TestSources_ImportRejectsBadQuestions(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	qs := []obj{
		{"id": "ok", "question": "Fine?", "options": []string{"a", "b"}, "correct": 0, "explanation": "e", "topic": "t"},
		{"id": "bad", "question": "Broken?", "options": []string{"a", "b"}, "correct": 2, "explanation": "e", "topic": ""},
	}
	b, _ := json.Marshal(qs)
	path := filepath.Join(a.dir, "mixed.json")
	os.WriteFile(path, b, 0o644)

	code, body := a.do("POST", fmt.Sprintf("/api/folders/%d/datasources/import", fid), obj{"name": "mixed", "file_path": path})
	if code != 400 {
		t.Fatalf("status %d, want 400; body %s", code, body)
	}
	for _, want := range []string{"2 problems, nothing was saved", `question 2 (id "bad"), topic: is empty`, `question 2 (id "bad"), correct: is 2`} {
		if !strings.Contains(string(body), want) {
			t.Errorf("body %q lacks %q", body, want)
		}
	}
	if n := len(a.questions("")); n != 0 {
		t.Errorf("%d questions stored, want none", n)
	}
}

func TestTopics_UnderAParent(t *testing.T) {
	a := newAPI(t)
	fid, other := a.folder("nb"), a.folder("other")
	q := func(id, topic, parent string) obj {
		return obj{"id": id, "question": id + "?", "options": []string{"a", "b"}, "correct": 0, "explanation": "e", "topic": topic, "parent_topic": parent}
	}
	load := func(fid int, name string, qs ...obj) {
		b, _ := json.Marshal(qs)
		path := filepath.Join(a.dir, name+".json")
		os.WriteFile(path, b, 0o644)
		a.json("POST", fmt.Sprintf("/api/folders/%d/datasources/import", fid), obj{"name": name, "file_path": path}, 200, nil)
	}
	load(fid, "one", q("sd-cache", "Caching", "System Design"), q("sd-ids", "IDs", "System Design"),
		q("be-cache", "Caching", "Back-end"), q("sd", "System Design", ""), q("loose", "Git", ""))
	load(other, "two", q("sd-cache-2", " Caching ", "System Design"))

	// Both notebooks use the same topics, and each question carries its parent.
	topic := map[any]obj{}
	for _, q := range a.questions("") {
		topic[q["external_id"]] = q["topic"].(obj)
	}
	if topic["sd-cache"]["id"] != topic["sd-cache-2"]["id"] || topic["sd-cache"]["id"] == topic["be-cache"]["id"] {
		t.Errorf("Caching should be one topic per parent: %v", topic)
	}
	if topic["sd-cache"]["parent_id"] != topic["sd"]["id"] || topic["sd-cache"]["parent"].(obj)["name"] != "System Design" {
		t.Errorf("parent: %v", topic["sd-cache"])
	}
	if topic["loose"]["parent_id"] != nil || topic["loose"]["parent"] != nil {
		t.Errorf("top-level topic: %v", topic["loose"])
	}
	for id, want := range map[string]bool{"sd": true, "sd-cache": false, "loose": false} {
		if topic[id]["has_subtopics"] != want {
			t.Errorf("%s: has_subtopics = %v, want %v", id, topic[id]["has_subtopics"], want)
		}
	}

	// The topic list has the parents too, with only their own questions counted.
	var list []obj
	a.json("GET", "/api/topics", nil, 200, &list)
	counts := map[string]int{}
	for _, tp := range list {
		counts[fmt.Sprint(tp["name"], " in ", tp["parent_id"])] = num(tp["question_count"])
		if isArea := tp["name"] == "System Design" || tp["name"] == "Back-end"; tp["has_subtopics"] != isArea {
			t.Errorf("%v: has_subtopics = %v, want %v", tp["name"], tp["has_subtopics"], isArea)
		}
	}
	in := func(name string, parent any) string { return fmt.Sprint(name, " in ", parent) }
	want := map[string]int{
		in("System Design", nil): 1, in("Back-end", nil): 0, in("Git", nil): 1,
		in("Caching", topic["sd"]["id"]): 2, in("IDs", topic["sd"]["id"]): 1, in("Caching", topic["be-cache"]["parent_id"]): 1,
	}
	if fmt.Sprint(counts) != fmt.Sprint(want) {
		t.Errorf("topics = %v, want %v", counts, want)
	}

	// Picking the area's id gets the area's own questions only.
	var att obj
	var detail struct {
		Questions []obj `json:"questions"`
	}
	a.json("POST", fmt.Sprintf("/api/folders/%d/attempts", fid), obj{"mode": "practice", "topics": []any{topic["sd"]["id"]}}, 200, &att)
	a.json("GET", fmt.Sprintf("/api/attempts/%d", num(att["id"])), nil, 200, &detail)
	if len(detail.Questions) != 1 || detail.Questions[0]["external_id"] != "sd" || detail.Questions[0]["topic"].(obj)["has_subtopics"] != true {
		t.Fatalf("quiz on System Design itself: %v", detail.Questions)
	}

	// A quiz on one Caching gets that one only, from this notebook only.
	a.json("POST", fmt.Sprintf("/api/folders/%d/attempts", fid), obj{"mode": "practice", "topics": []any{topic["sd-cache"]["id"]}}, 200, &att)
	a.json("GET", fmt.Sprintf("/api/attempts/%d", num(att["id"])), nil, 200, &detail)
	if len(detail.Questions) != 1 || detail.Questions[0]["external_id"] != "sd-cache" ||
		detail.Questions[0]["topic"].(obj)["parent"].(obj)["name"] != "System Design" {
		t.Fatalf("quiz on System Design > Caching: %v", detail.Questions)
	}

	// Results are kept apart too.
	ap := fmt.Sprintf("/api/attempts/%d", num(att["id"]))
	a.json("POST", ap+"/responses", obj{"question_id": detail.Questions[0]["id"], "choice_id": correctChoice(detail.Questions[0])}, 200, nil)
	a.json("PATCH", ap+"/complete", nil, 200, nil)
	var an struct {
		WeakTopics []obj `json:"weak_topics"`
	}
	a.json("GET", fmt.Sprintf("/api/folders/%d/analytics", fid), nil, 200, &an)
	if len(an.WeakTopics) != 1 || an.WeakTopics[0]["topic_id"] != topic["sd-cache"]["id"] ||
		an.WeakTopics[0]["topic"] != "Caching" || an.WeakTopics[0]["parent_topic"] != "System Design" ||
		an.WeakTopics[0]["has_subtopics"] != false {
		t.Errorf("weak_topics: %v", an.WeakTopics)
	}
}

func TestTopics_TwoLevelsAtMost(t *testing.T) {
	a := newAPI(t)
	topics := store.New(a.db).Topics
	ctx := context.Background()

	area, err := topics.FindOrCreate(ctx, nil, "System Design")
	if err != nil {
		t.Fatal(err)
	}
	storage, err := topics.FindOrCreate(ctx, area, "Storage")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := topics.FindOrCreate(ctx, storage, "Caching"); !errors.Is(err, store.ErrTopicTooDeep) {
		t.Errorf("third level: err = %v, want ErrTopicTooDeep", err)
	}
	if n := a.count("topics"); n != 2 {
		t.Errorf("%d topics, want 2: the refused one must not be saved", n)
	}

	// An import can't get there either: a parent_topic is always at the top
	// level, so this is another Storage, not the one in System Design.
	fid := a.folder("nb")
	path := filepath.Join(a.dir, "deep.json")
	os.WriteFile(path, []byte(`[{"question": "q?", "options": ["a", "b"], "correct": 0, "explanation": "e", "topic": "Caching", "parent_topic": "Storage"}]`), 0o644)
	a.json("POST", fmt.Sprintf("/api/folders/%d/datasources/import", fid), obj{"name": "deep", "file_path": path}, 200, nil)
	got := a.questions("")[0]["topic"].(obj)["parent"].(obj)
	if got["name"] != "Storage" || got["parent_id"] != nil || num(got["id"]) == int(storage.ID) {
		t.Errorf("imported under %v, want a Storage at the top level", got)
	}
}

func TestTopics_AreaOnlyWhileItsTopicsHaveQuestions(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	load := func(name, topic, parent string) (source int) {
		b, _ := json.Marshal([]obj{{"question": name + "?", "options": []string{"a", "b"}, "correct": 0, "explanation": "e", "topic": topic, "parent_topic": parent}})
		path := filepath.Join(a.dir, name+".json")
		os.WriteFile(path, b, 0o644)
		var ds obj
		a.json("POST", fmt.Sprintf("/api/folders/%d/datasources/import", fid), obj{"name": name, "file_path": path}, 200, &ds)
		return num(ds["id"])
	}
	iam := load("iam", "IAM", "")
	roles := load("roles", "IAM Roles", "IAM")

	// Answer IAM's own question, so that it's in the analytics.
	var att obj
	a.json("POST", fmt.Sprintf("/api/folders/%d/attempts", fid), obj{"mode": "practice", "datasources": []int{iam}}, 200, &att)
	ap := fmt.Sprintf("/api/attempts/%d", num(att["id"]))
	var detail struct {
		Questions []obj `json:"questions"`
	}
	a.json("GET", ap, nil, 200, &detail)
	a.json("POST", ap+"/responses", obj{"question_id": detail.Questions[0]["id"], "choice_id": correctChoice(detail.Questions[0])}, 200, nil)
	a.json("PATCH", ap+"/complete", nil, 200, nil)

	check := func(want bool) {
		t.Helper()
		// Also true when only IAM's own source is listed: topics are the same everywhere.
		var list []obj
		a.json("GET", fmt.Sprintf("/api/topics?datasource=%d", iam), nil, 200, &list)
		if len(list) != 1 || list[0]["name"] != "IAM" || list[0]["has_subtopics"] != want {
			t.Errorf("topics = %v, want only IAM with has_subtopics = %v", list, want)
		}
		var an struct {
			WeakTopics []obj `json:"weak_topics"`
		}
		a.json("GET", fmt.Sprintf("/api/folders/%d/analytics", fid), nil, 200, &an)
		if len(an.WeakTopics) != 1 || an.WeakTopics[0]["has_subtopics"] != want {
			t.Errorf("weak_topics = %v, want has_subtopics = %v", an.WeakTopics, want)
		}
	}
	check(true)
	a.json("DELETE", fmt.Sprintf("/api/datasources/%d", roles), nil, 204, nil)
	check(false)
}

func TestSources_ImportTwiceMakesTwoSources(t *testing.T) {
	// Each import creates a new source; duplicates are only detected within
	// a source. To add to an existing source, use AddQuestions.
	a := newAPI(t)
	fid := a.folder("nb")
	a.importBank(fid, "bank", 2)
	a.importBank(fid, "bank", 2)
	if n := len(a.questions("")); n != 4 {
		t.Fatalf("questions = %d, want 4", n)
	}
}

func TestSources_UpdateAndDelete(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	ds := a.importBank(fid, "bank", 2)
	dsp := fmt.Sprintf("/api/datasources/%d", num(ds["id"]))
	var g obj
	a.json("POST", fmt.Sprintf("/api/folders/%d/datasource-folders", fid), obj{"name": "G"}, 200, &g)

	var upd obj
	a.json("PATCH", dsp, obj{"name": "renamed", "description": "d", "data_source_folder_id": g["id"]}, 200, &upd)
	if upd["name"] != "renamed" || upd["description"] != "d" || num(upd["data_source_folder_id"]) != num(g["id"]) {
		t.Fatalf("update: %v", upd)
	}
	a.json("PATCH", dsp, obj{"data_source_folder_id": nil}, 200, &upd)
	if upd["data_source_folder_id"] != nil {
		t.Fatalf("clear group: %v", upd)
	}
	if code, _ := a.do("PATCH", "/api/datasources/999", obj{"name": "x"}); code != 404 {
		t.Errorf("missing: %d", code)
	}
	other := a.folder("other")
	var og obj
	a.json("POST", fmt.Sprintf("/api/folders/%d/datasource-folders", other), obj{"name": "OG"}, 200, &og)
	if code, _ := a.do("PATCH", dsp, obj{"data_source_folder_id": og["id"]}); code != 400 {
		t.Errorf("foreign group: %d", code)
	}

	if code, _ := a.do("DELETE", dsp, nil); code != 204 {
		t.Fatalf("delete: %d", code)
	}
	if n := len(a.questions("")); n != 0 {
		t.Fatalf("questions left: %d", n)
	}
}

func TestQuestions_FiltersAndTopics(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	other := a.folder("other")
	ds1 := a.importBank(fid, "one", 4, "IAM", "VPC")
	ds2 := a.importBank(fid, "two", 2, "GKE")
	a.importBank(other, "three", 3, "IAM")
	var g obj
	a.json("POST", fmt.Sprintf("/api/folders/%d/datasource-folders", fid), obj{"name": "G"}, 200, &g)
	a.json("PATCH", fmt.Sprintf("/api/datasources/%d", num(ds2["id"])), obj{"data_source_folder_id": g["id"]}, 200, nil)

	iam, gke := a.topicID("IAM"), a.topicID("GKE")
	cases := map[string]int{
		"": 9,
		fmt.Sprintf("datasource=%d", num(ds1["id"])):                    4,
		fmt.Sprintf("datasource=%d,%d", num(ds1["id"]), num(ds2["id"])): 6,
		fmt.Sprintf("datasource_folder=%d", num(g["id"])):               2,
		fmt.Sprintf("folder=%d", fid):                                   6,
		fmt.Sprintf("folder=%d&topic=%d", fid, iam):                     2,
		fmt.Sprintf("folder=%d&topic=%d&topic=%d", fid, iam, gke):       4,
		fmt.Sprintf("topic=%d", iam):                                    5,
		"topic=IAM":                                                     0, // ids, not names
		"limit=3":                                                       3,
	}
	for q, want := range cases {
		if got := len(a.questions(q)); got != want {
			t.Errorf("?%s: %d questions, want %d", q, got, want)
		}
	}

	var topics []obj
	a.json("GET", "/api/topics?datasource="+fmt.Sprint(num(ds1["id"])), nil, 200, &topics)
	if len(topics) != 2 {
		t.Errorf("topics for ds1 = %v", topics)
	}
	a.json("GET", "/api/topics?datasource_folder="+fmt.Sprint(num(g["id"])), nil, 200, &topics)
	if len(topics) != 1 || topics[0]["name"] != "GKE" || num(topics[0]["question_count"]) != 2 {
		t.Errorf("topics for group = %v", topics)
	}
	a.json("GET", "/api/topics", nil, 200, &topics)
	if len(topics) != 3 {
		t.Errorf("all topics = %v", topics)
	}
}

func TestQuestions_WrongAndFlaggedFilters(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	a.importBank(fid, "bank", 4)
	qs := a.questions(fmt.Sprintf("folder=%d", fid))
	var att obj
	a.json("POST", fmt.Sprintf("/api/folders/%d/attempts", fid), obj{"mode": "practice", "question_ids": ids(qs, "id")}, 200, &att)
	ap := fmt.Sprintf("/api/attempts/%d", num(att["id"]))
	// q0 wrong, q1 right, q2 flagged, q3 untouched
	a.json("POST", ap+"/responses", obj{"question_id": qs[0]["id"], "choice_id": wrongChoice(qs[0])}, 200, nil)
	a.json("POST", ap+"/responses", obj{"question_id": qs[1]["id"], "choice_id": correctChoice(qs[1])}, 200, nil)
	a.json("POST", ap+"/flagged-questions", obj{"question_id": qs[2]["id"]}, 201, nil)

	f := fmt.Sprintf("folder=%d", fid)
	cases := map[string][]int{
		f + "&wrong_only=true":                                        {num(qs[0]["id"])},
		f + "&flagged_only=true":                                      {num(qs[2]["id"])},
		f + "&wrong_only=true&flagged_only=true":                      {},
		f + "&wrong_only=true&flagged_only=true&filter_combinator=or": {num(qs[0]["id"]), num(qs[2]["id"])},
	}
	for q, want := range cases {
		got := ids(a.questions(q), "id")
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("?%s = %v, want %v", q, got, want)
		}
	}
}

// ---- attempts --------------------------------------------------------------

func TestAttempts_Ephemeral(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	ds := a.importBank(fid, "bank", 6, "IAM", "VPC")
	empty := a.folder("empty")
	qs := a.questions("")
	base := fmt.Sprintf("/api/folders/%d/attempts", fid)

	var att obj
	a.json("POST", base, obj{"mode": "practice", "question_ids": []int{num(qs[1]["id"]), num(qs[0]["id"])}}, 200, &att)
	if num(att["total"]) != 2 || att["mode"] != "practice" {
		t.Fatalf("explicit ids: %v", att)
	}

	a.json("POST", base, obj{"mode": "exam"}, 200, &att)
	if num(att["total"]) != 6 {
		t.Fatalf("default count (10, capped by 6 available): %v", att)
	}
	a.json("POST", base, obj{"mode": "exam", "count": 4}, 200, &att)
	if num(att["total"]) != 4 {
		t.Fatalf("count 4: %v", att)
	}
	a.json("POST", base, obj{"mode": "exam", "count": 10, "topics": []int{a.topicID("IAM")}}, 200, &att)
	if num(att["total"]) != 3 {
		t.Fatalf("topic IAM: %v", att)
	}
	a.json("POST", base, obj{"mode": "exam", "count": 10, "topics": []int{a.topicID("IAM"), a.topicID("VPC")}, "datasources": []int{num(ds["id"])}}, 200, &att)
	if num(att["total"]) != 6 {
		t.Fatalf("topics + datasource: %v", att)
	}
	if code, _ := a.do("POST", fmt.Sprintf("/api/folders/%d/attempts", empty), obj{"mode": "exam"}); code != 400 {
		t.Errorf("no questions: %d, want 400", code)
	}
}

func TestAttempts_EphemeralPrefersUnanswered(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	// 10 questions, 8 answered, pick 2. Random selection would pick only the 2
	// unanswered ones 1 time in 45, so this test reliably catches a regression.
	a.importBank(fid, "bank", 10)
	qs := a.questions("")
	answered, unanswered := qs[:8], qs[8:]
	var first obj
	a.json("POST", fmt.Sprintf("/api/folders/%d/attempts", fid), obj{"mode": "practice", "question_ids": ids(answered, "id")}, 200, &first)
	fp := fmt.Sprintf("/api/attempts/%d", num(first["id"]))
	for _, q := range answered {
		a.json("POST", fp+"/responses", obj{"question_id": q["id"], "choice_id": correctChoice(q)}, 200, nil)
	}

	var att obj
	a.json("POST", fmt.Sprintf("/api/folders/%d/attempts", fid), obj{"mode": "practice", "count": 2}, 200, &att)
	var detail struct {
		Questions []obj `json:"questions"`
	}
	a.json("GET", fmt.Sprintf("/api/attempts/%d", num(att["id"])), nil, 200, &detail)
	want := map[int]bool{num(unanswered[0]["id"]): true, num(unanswered[1]["id"]): true}
	for _, id := range ids(detail.Questions, "id") {
		if !want[id] {
			t.Fatalf("picked answered question %d before unanswered ones", id)
		}
	}
}

func TestAttempts_AnswerCompleteResumeDelete(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	a.importBank(fid, "bank", 3)
	qs := a.questions("")
	var att obj
	a.json("POST", fmt.Sprintf("/api/folders/%d/attempts", fid), obj{"mode": "practice", "question_ids": ids(qs, "id")}, 200, &att)
	ap := fmt.Sprintf("/api/attempts/%d", num(att["id"]))

	var res struct {
		Response obj `json:"response"`
		Question obj `json:"question"`
	}
	a.json("POST", ap+"/responses", obj{"question_id": qs[0]["id"], "choice_id": correctChoice(qs[0])}, 200, &res)
	if res.Response["is_correct"] != true || len(res.Question["choices"].([]any)) != 4 {
		t.Fatalf("correct answer: %+v", res)
	}
	firstID := num(res.Response["id"])
	// answering again is idempotent: the first response is returned
	a.json("POST", ap+"/responses", obj{"question_id": qs[0]["id"], "choice_id": wrongChoice(qs[0])}, 200, &res)
	if num(res.Response["id"]) != firstID || res.Response["is_correct"] != true {
		t.Fatalf("repeat answer: %+v", res)
	}
	a.json("POST", ap+"/responses", obj{"question_id": qs[1]["id"], "choice_id": wrongChoice(qs[1])}, 200, &res)
	if res.Response["is_correct"] != false {
		t.Fatalf("wrong answer: %+v", res)
	}
	if code, _ := a.do("POST", ap+"/responses", obj{"question_id": qs[2]["id"], "choice_id": 9999}); code != 404 {
		t.Errorf("missing choice: %d", code)
	}

	var active []obj
	a.json("GET", fmt.Sprintf("/api/folders/%d/attempts/active", fid), nil, 200, &active)
	if len(active) != 1 || num(active[0]["answered"]) != 2 {
		t.Fatalf("active: %v", active)
	}

	var detail struct {
		Attempt   obj   `json:"attempt"`
		Questions []obj `json:"questions"`
		Responses []obj `json:"responses"`
		Flagged   []obj `json:"flagged"`
	}
	a.json("PATCH", ap+"/complete", nil, 200, &detail)
	if num(detail.Attempt["score"]) != 1 || num(detail.Attempt["total"]) != 3 || detail.Attempt["completed_at"] == nil ||
		len(detail.Questions) != 3 || len(detail.Responses) != 2 || len(detail.Flagged) != 0 {
		t.Fatalf("complete: %+v", detail)
	}
	a.json("GET", fmt.Sprintf("/api/folders/%d/attempts/active", fid), nil, 200, &active)
	if len(active) != 0 {
		t.Fatalf("active after complete: %v", active)
	}
	if code, _ := a.do("PATCH", "/api/attempts/999/complete", nil); code != 404 {
		t.Errorf("complete missing: %d", code)
	}
	if code, _ := a.do("GET", "/api/attempts/999", nil); code != 404 {
		t.Errorf("get missing: %d", code)
	}

	if code, _ := a.do("DELETE", ap, nil); code != 204 {
		t.Fatalf("delete: %d", code)
	}
	if code, _ := a.do("GET", ap, nil); code != 404 {
		t.Fatalf("get after delete: %d", code)
	}
}

// ---- flags -----------------------------------------------------------------

func TestFlags(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	a.importBank(fid, "bank", 2)
	qs := a.questions("")
	var att obj
	a.json("POST", fmt.Sprintf("/api/folders/%d/attempts", fid), obj{"mode": "practice", "question_ids": ids(qs, "id")}, 200, &att)
	fp := fmt.Sprintf("/api/attempts/%d/flagged-questions", num(att["id"]))

	var f1, f2 obj
	a.json("POST", fp, obj{"question_id": qs[0]["id"]}, 201, &f1)
	a.json("POST", fp, obj{"question_id": qs[0]["id"]}, 201, &f2)
	if num(f1["id"]) != num(f2["id"]) {
		t.Fatalf("flagging twice made two flags: %v %v", f1, f2)
	}
	var detail struct {
		Flagged []obj `json:"flagged"`
	}
	a.json("GET", fmt.Sprintf("/api/attempts/%d", num(att["id"])), nil, 200, &detail)
	if len(detail.Flagged) != 1 {
		t.Fatalf("flagged: %v", detail.Flagged)
	}
	if code, _ := a.do("DELETE", fmt.Sprintf("%s/%d", fp, num(qs[0]["id"])), nil); code != 204 {
		t.Fatalf("unflag: %d", code)
	}
	a.json("GET", fmt.Sprintf("/api/attempts/%d", num(att["id"])), nil, 200, &detail)
	if len(detail.Flagged) != 0 {
		t.Fatalf("flagged after delete: %v", detail.Flagged)
	}
}

// ---- analytics -------------------------------------------------------------

func TestAnalytics_Empty(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	var an map[string][]any
	a.json("GET", fmt.Sprintf("/api/folders/%d/analytics", fid), nil, 200, &an)
	for _, k := range []string{"score_over_time", "weak_topics", "history", "due_for_review"} {
		if v, ok := an[k]; !ok || v == nil || len(v) != 0 {
			t.Errorf("%s = %v, want []", k, v)
		}
	}
}

func TestAnalytics_AfterAttempts(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	a.importBank(fid, "bank", 2, "IAM", "VPC") // q0 IAM, q1 VPC
	qs := a.questions("")

	// two completed attempts, each: IAM wrong, VPC right
	run := func(path string, body obj) {
		var att obj
		a.json("POST", path, body, 200, &att)
		ap := fmt.Sprintf("/api/attempts/%d", num(att["id"]))
		a.json("POST", ap+"/responses", obj{"question_id": qs[0]["id"], "choice_id": wrongChoice(qs[0])}, 200, nil)
		a.json("POST", ap+"/responses", obj{"question_id": qs[1]["id"], "choice_id": correctChoice(qs[1])}, 200, nil)
		a.json("PATCH", ap+"/complete", nil, 200, nil)
	}
	run(fmt.Sprintf("/api/folders/%d/attempts", fid), obj{"mode": "exam", "question_ids": ids(qs, "id")})
	run(fmt.Sprintf("/api/folders/%d/attempts", fid), obj{"mode": "practice", "question_ids": ids(qs, "id")})

	var an struct {
		ScoreOverTime []obj `json:"score_over_time"`
		WeakTopics    []obj `json:"weak_topics"`
		History       []obj `json:"history"`
		DueForReview  []obj `json:"due_for_review"`
	}
	a.json("GET", fmt.Sprintf("/api/folders/%d/analytics", fid), nil, 200, &an)

	if len(an.ScoreOverTime) != 2 || an.ScoreOverTime[0]["pct"] != 50.0 || num(an.ScoreOverTime[0]["score"]) != 1 {
		t.Errorf("score_over_time: %v", an.ScoreOverTime)
	}
	if len(an.History) != 2 || an.History[0]["mode"] != "exam" || an.History[1]["mode"] != "practice" {
		t.Errorf("history: %v", an.History)
	}
	if len(an.WeakTopics) != 2 || an.WeakTopics[0]["topic"] != "IAM" || num(an.WeakTopics[0]["wrong"]) != 2 ||
		num(an.WeakTopics[0]["total"]) != 2 || an.WeakTopics[0]["wrong_pct"] != 100.0 || num(an.WeakTopics[1]["wrong"]) != 0 {
		t.Errorf("weak_topics: %v", an.WeakTopics)
	}
	// IAM question was wrong twice and never right → due for review
	if len(an.DueForReview) != 1 || num(an.DueForReview[0]["id"]) != num(qs[0]["id"]) || an.DueForReview[0]["topic"] != "IAM" {
		t.Errorf("due_for_review: %v", an.DueForReview)
	}
}
