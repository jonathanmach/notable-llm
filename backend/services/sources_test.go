package services

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"notable-llm/backend/db"
	"notable-llm/backend/models"
	"notable-llm/backend/store"
	"testing"
)

// newSources returns a Sources service on a fresh database, with one notebook
// and one empty source in it.
func newSources(t *testing.T) (*Sources, *store.Store, uint) {
	t.Helper()
	gdb, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := gdb.DB(); err == nil {
			sqlDB.Close()
		}
	})
	st := store.New(gdb)
	ctx := context.Background()
	nb := &models.Folder{Name: "nb"}
	if err := st.Folders.Create(ctx, nb); err != nil {
		t.Fatal(err)
	}
	ds := &models.DataSource{FolderID: nb.ID, Name: "src"}
	if err := st.Sources.Create(ctx, ds); err != nil {
		t.Fatal(err)
	}
	return NewSources(st), st, ds.ID
}

func question(id, text string) QuestionInput {
	return QuestionInput{
		ID: id, Question: text, Options: []string{"yes", "no"}, Correct: 0,
		Explanation: "because", Topic: "T",
	}
}

func TestAddQuestions_AddsAndCounts(t *testing.T) {
	s, st, src := newSources(t)
	ctx := context.Background()
	res, err := s.AddQuestions(ctx, src, []QuestionInput{question("a", "First?"), question("", "Second?")}, false)
	if err != nil {
		t.Fatal(err)
	}
	if res.Added != 2 || len(res.AddedIDs) != 2 || len(res.Skipped) != 0 || res.QuestionCount != 2 {
		t.Fatalf("result: %+v", res)
	}
	ds, _ := st.Sources.Get(ctx, src)
	if ds.QuestionCount != 2 {
		t.Errorf("source question_count = %d, want 2", ds.QuestionCount)
	}
	qs, _ := st.Questions.WithChoices(ctx, res.AddedIDs)
	byText := map[string]models.Question{}
	for _, q := range qs {
		byText[q.Content] = q
	}
	if q := byText["First?"]; q.ExternalID == nil || *q.ExternalID != "a" || len(q.Choices) != 2 || !q.Choices[0].IsCorrect {
		t.Errorf("first question stored wrong: %+v", q)
	}
	if q := byText["Second?"]; q.ExternalID != nil {
		t.Errorf("question without id got external_id %q", *q.ExternalID)
	}
}

func TestAddQuestions_SameBatchTwiceAddsNothing(t *testing.T) {
	s, _, src := newSources(t)
	ctx := context.Background()
	batch := []QuestionInput{question("a", "First?"), question("", "Second?")}
	if _, err := s.AddQuestions(ctx, src, batch, false); err != nil {
		t.Fatal(err)
	}
	res, err := s.AddQuestions(ctx, src, batch, false)
	if err != nil {
		t.Fatal(err)
	}
	if res.Added != 0 || len(res.Skipped) != 2 || res.QuestionCount != 2 {
		t.Fatalf("second call: %+v", res)
	}
	if r := res.Skipped[0].Reason; r != "a question with this id is already in the source" {
		t.Errorf("skip by id: %q", r)
	}
	if r := res.Skipped[1].Reason; r != "a question with the same text is already in the source" {
		t.Errorf("skip by text: %q", r)
	}
}

func TestAddQuestions_MatchesTextIgnoringCaseAndSpacing(t *testing.T) {
	s, _, src := newSources(t)
	ctx := context.Background()
	// An old question with no stored id, like the ones imported before ids
	// were kept, then the same question again with an id and different case.
	if _, err := s.AddQuestions(ctx, src, []QuestionInput{question("", "What is  IAM?")}, false); err != nil {
		t.Fatal(err)
	}
	res, err := s.AddQuestions(ctx, src, []QuestionInput{question("new-id", "what is iam?"), question("", "Something else?")}, false)
	if err != nil {
		t.Fatal(err)
	}
	if res.Added != 1 || len(res.Skipped) != 1 || res.Skipped[0].Index != 0 || res.Skipped[0].ID != "new-id" {
		t.Fatalf("result: %+v", res)
	}
}

func TestAddQuestions_DryRunSavesNothing(t *testing.T) {
	s, st, src := newSources(t)
	ctx := context.Background()
	s.AddQuestions(ctx, src, []QuestionInput{question("a", "First?")}, false)
	res, err := s.AddQuestions(ctx, src, []QuestionInput{question("a", "First?"), question("b", "New?")}, true)
	if err != nil {
		t.Fatal(err)
	}
	if !res.DryRun || res.Added != 1 || len(res.AddedIDs) != 0 || len(res.Skipped) != 1 || res.QuestionCount != 2 {
		t.Fatalf("dry run: %+v", res)
	}
	if n, _ := st.Questions.Count(ctx, src); n != 1 {
		t.Errorf("dry run stored questions: %d in source, want 1", n)
	}
}

func TestAddQuestions_InvalidSavesNothing(t *testing.T) {
	s, st, src := newSources(t)
	ctx := context.Background()
	bad := question("b", "Bad?")
	bad.Correct = 5
	_, err := s.AddQuestions(ctx, src, []QuestionInput{question("a", "Good?"), bad, question("c", "good?")}, false)
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("err = %v, want ValidationError", err)
	}
	got := fmt.Sprint(ve.Problems)
	if len(ve.Problems) != 2 || ve.Problems[0].Index != 1 || ve.Problems[0].Field != "correct" ||
		ve.Problems[1].Index != 2 || ve.Problems[1].Message != "same text as question 1" {
		t.Errorf("problems: %s", got)
	}
	if n, _ := st.Questions.Count(ctx, src); n != 0 {
		t.Errorf("%d questions stored, want 0", n)
	}
}

func TestAddQuestions_UnknownSource(t *testing.T) {
	s, _, _ := newSources(t)
	_, err := s.AddQuestions(context.Background(), 999, []QuestionInput{question("a", "Q?")}, false)
	if !errors.Is(err, ErrNotFound) || err.Error() != "source not found" {
		t.Fatalf("err = %v, want 'source not found'", err)
	}
}
