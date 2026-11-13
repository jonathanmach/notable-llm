package main

import (
	"errors"
	"fmt"
	"testing"

	"gorm.io/gorm"
)

// Rollback tests: a write that fails part way through a multi-step operation
// must leave the database exactly as it was before the request.

var errInjected = errors.New("injected failure")

// failWrites makes every create or delete on table fail until the test ends.
// GORM runs these callbacks for writes made inside transactions too, so the
// failure lands in the middle of the operation under test.
func (a *api) failWrites(table string) {
	a.t.Helper()
	fail := func(tx *gorm.DB) {
		if tx.Statement.Table == table {
			tx.AddError(errInjected)
		}
	}
	name := "test:fail:" + table
	cb := a.db.Callback()
	if err := cb.Create().Before("gorm:create").Register(name, fail); err != nil {
		a.t.Fatal(err)
	}
	if err := cb.Delete().Before("gorm:delete").Register(name, fail); err != nil {
		a.t.Fatal(err)
	}
	a.t.Cleanup(func() {
		_ = cb.Create().Remove(name)
		_ = cb.Delete().Remove(name)
	})
}

// count returns the number of rows in table.
func (a *api) count(table string) int64 {
	a.t.Helper()
	var n int64
	if err := a.db.Table(table).Count(&n).Error; err != nil {
		a.t.Fatal(err)
	}
	return n
}

// counts snapshots the row count of every table the tests touch.
func (a *api) counts() map[string]int64 {
	out := map[string]int64{}
	for _, t := range []string{"folders", "data_source_folders", "data_sources", "questions", "choices",
		"quizzes", "quiz_questions", "attempts", "attempt_qs", "responses", "flagged_questions"} {
		out[t] = a.count(t)
	}
	return out
}

func (a *api) assertUnchanged(before map[string]int64) {
	a.t.Helper()
	for table, n := range a.counts() {
		if n != before[table] {
			a.t.Errorf("%s: %d rows, want %d (partial write was not rolled back)", table, n, before[table])
		}
	}
}

func TestTx_NotebookDeleteRollsBack(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	a.json("POST", fmt.Sprintf("/api/folders/%d/datasource-folders", fid), obj{"name": "G"}, 200, nil)
	a.importBank(fid, "bank", 3)
	qs := a.questions(fmt.Sprintf("folder=%d", fid))
	a.json("POST", fmt.Sprintf("/api/folders/%d/quizzes", fid), obj{"name": "q", "mode": "exam", "question_ids": ids(qs, "id")}, 200, nil)
	var att obj
	a.json("POST", fmt.Sprintf("/api/folders/%d/attempts", fid), obj{"mode": "practice", "question_ids": ids(qs, "id")}, 200, &att)
	before := a.counts()

	// Sources and quizzes are deleted before attempts, so this fails late.
	a.failWrites("attempts")
	if code, _ := a.do("DELETE", fmt.Sprintf("/api/folders/%d", fid), nil); code != 500 {
		t.Fatalf("delete with failing write: %d, want 500", code)
	}
	a.assertUnchanged(before)
}

func TestTx_GroupDeleteRollsBack(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	var g obj
	a.json("POST", fmt.Sprintf("/api/folders/%d/datasource-folders", fid), obj{"name": "G"}, 200, &g)
	ds := a.importBank(fid, "bank", 2)
	a.json("PATCH", fmt.Sprintf("/api/datasources/%d", num(ds["id"])), obj{"data_source_folder_id": g["id"]}, 200, nil)
	before := a.counts()

	// The source and its questions go first, then the group itself.
	a.failWrites("data_source_folders")
	if code, _ := a.do("DELETE", fmt.Sprintf("/api/datasource-folders/%d?cascade=true", num(g["id"])), nil); code != 500 {
		t.Fatalf("delete with failing write: %d, want 500", code)
	}
	a.assertUnchanged(before)
}

func TestTx_ImportRollsBack(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	path := a.writeBank("bank", 3)
	before := a.counts()

	// The source and first question are inserted before the first choice.
	a.failWrites("choices")
	code, _ := a.do("POST", fmt.Sprintf("/api/folders/%d/datasources/import", fid), obj{"name": "bank", "file_path": path})
	if code < 400 {
		t.Fatalf("import with failing write: %d, want an error", code)
	}
	a.assertUnchanged(before)
}

func TestTx_QuizCreateRollsBack(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	a.importBank(fid, "bank", 2)
	qs := a.questions(fmt.Sprintf("folder=%d", fid))
	before := a.counts()

	a.failWrites("quiz_questions")
	code, _ := a.do("POST", fmt.Sprintf("/api/folders/%d/quizzes", fid), obj{"name": "q", "mode": "exam", "question_ids": ids(qs, "id")})
	if code < 400 {
		t.Fatalf("create with failing write: %d, want an error", code)
	}
	a.assertUnchanged(before)
}

func TestTx_AttemptCreateRollsBack(t *testing.T) {
	a := newAPI(t)
	fid := a.folder("nb")
	a.importBank(fid, "bank", 2)
	qs := a.questions(fmt.Sprintf("folder=%d", fid))
	before := a.counts()

	a.failWrites("attempt_qs")
	code, _ := a.do("POST", fmt.Sprintf("/api/folders/%d/attempts", fid), obj{"mode": "practice", "question_ids": ids(qs, "id")})
	if code < 400 {
		t.Fatalf("start with failing write: %d, want an error", code)
	}
	a.assertUnchanged(before)
}
