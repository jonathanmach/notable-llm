package handlers

import (
	"context"
	"encoding/json"
	"math/rand"
	"net/http"
	"quiz-app/backend/db"
	"quiz-app/backend/models"
	"quiz-app/backend/store"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

// expandDataSourceFolders returns the ids of every source inside the given
// groups. Temporary: used until attempts move to the service layer.
func expandDataSourceFolders(ids []int) []uint {
	var groupIDs []uint
	for _, v := range ids {
		if v > 0 {
			groupIDs = append(groupIDs, uint(v))
		}
	}
	out, _ := store.New(db.DB).Groups.SourceIDsUnder(context.Background(), groupIDs)
	return out
}

// AttemptDetail is the full payload returned when loading an attempt.
type AttemptDetail struct {
	Attempt   models.Attempt           `json:"attempt"`
	Questions []models.Question        `json:"questions"`
	Responses []models.Response        `json:"responses"`
	Flagged   []models.FlaggedQuestion `json:"flagged"`
}

func buildAttemptDetail(attemptID uint) (*AttemptDetail, error) {
	var attempt models.Attempt
	if err := db.DB.First(&attempt, attemptID).Error; err != nil {
		return nil, err
	}

	var aqs []models.AttemptQ
	db.DB.Where("attempt_id = ?", attemptID).Order("position").Find(&aqs)

	qids := make([]uint, len(aqs))
	for i, aq := range aqs {
		qids[i] = aq.QuestionID
	}

	var questions []models.Question
	if len(qids) > 0 {
		db.DB.Preload("Choices").Where("id IN ?", qids).Find(&questions)
		qmap := make(map[uint]models.Question, len(questions))
		for _, q := range questions {
			qmap[q.ID] = q
		}
		ordered := make([]models.Question, 0, len(qids))
		for _, id := range qids {
			if q, ok := qmap[id]; ok {
				ordered = append(ordered, q)
			}
		}
		questions = ordered
	}

	var responses []models.Response
	db.DB.Where("attempt_id = ?", attemptID).Find(&responses)

	var flagged []models.FlaggedQuestion
	db.DB.Where("attempt_id = ?", attemptID).Find(&flagged)

	return &AttemptDetail{Attempt: attempt, Questions: questions, Responses: responses, Flagged: flagged}, nil
}

func createAttempt(folderID uint, quizID *uint, mode string, qids []uint) (*models.Attempt, error) {
	attempt := models.Attempt{
		FolderID:  folderID,
		QuizID:    quizID,
		Mode:      mode,
		StartedAt: time.Now(),
		Total:     len(qids),
	}
	if err := db.DB.Create(&attempt).Error; err != nil {
		return nil, err
	}
	for i, qid := range qids {
		db.DB.Create(&models.AttemptQ{AttemptID: attempt.ID, QuestionID: qid, Position: i})
	}
	return &attempt, nil
}

// PlayQuiz starts a new attempt from a saved quiz in canonical order.
func PlayQuiz(w http.ResponseWriter, r *http.Request) {
	quizID, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var body struct {
		Mode string `json:"mode"`
	}
	json.NewDecoder(r.Body).Decode(&body)

	var quiz models.Quiz
	if err := db.DB.First(&quiz, quizID).Error; err != nil {
		http.Error(w, "quiz not found", http.StatusNotFound)
		return
	}

	var qq []models.QuizQuestion
	db.DB.Where("quiz_id = ?", quizID).Order("position").Find(&qq)
	qids := make([]uint, len(qq))
	for i, q := range qq {
		qids[i] = q.QuestionID
	}

	mode := body.Mode
	if mode == "" {
		mode = quiz.Mode
	}

	qid := uint(quizID)
	attempt, err := createAttempt(quiz.FolderID, &qid, mode, qids)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonOK(w, attempt)
}

// RetakeQuiz creates a new attempt with the same questions shuffled.
func RetakeQuiz(w http.ResponseWriter, r *http.Request) {
	quizID, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var body struct {
		Mode string `json:"mode"`
	}
	json.NewDecoder(r.Body).Decode(&body)

	var quiz models.Quiz
	if err := db.DB.First(&quiz, quizID).Error; err != nil {
		http.Error(w, "quiz not found", http.StatusNotFound)
		return
	}

	var qq []models.QuizQuestion
	db.DB.Where("quiz_id = ?", quizID).Find(&qq)
	qids := make([]uint, len(qq))
	for i, q := range qq {
		qids[i] = q.QuestionID
	}
	rand.Shuffle(len(qids), func(i, j int) { qids[i], qids[j] = qids[j], qids[i] })

	mode := body.Mode
	if mode == "" {
		mode = quiz.Mode
	}

	qid := uint(quizID)
	attempt, err := createAttempt(quiz.FolderID, &qid, mode, qids)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonOK(w, attempt)
}

// StartEphemeralAttempt creates an unnamed attempt. If explicit question_ids
// are given they are used as-is; otherwise it picks `count` questions from the
// folder at random, prioritizing ones the user hasn't answered yet, honoring
// optional datasource/topic/wrong-only filters.
func StartEphemeralAttempt(w http.ResponseWriter, r *http.Request) {
	folderID, _ := strconv.Atoi(chi.URLParam(r, "fid"))
	var body struct {
		Mode              string   `json:"mode"`
		QuestionIDs       []uint   `json:"question_ids"`
		Count             int      `json:"count"`
		Datasources       []uint   `json:"datasources"`
		DatasourceFolders []uint   `json:"datasource_folders"`
		Topic             string   `json:"topic"`
		Topics            []string `json:"topics"`
		WrongOnly         bool     `json:"wrong_only"`
		FlaggedOnly       bool     `json:"flagged_only"`
		FilterCombinator  string   `json:"filter_combinator"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	datasources := body.Datasources
	if len(body.DatasourceFolders) > 0 {
		ids := make([]int, len(body.DatasourceFolders))
		for i, v := range body.DatasourceFolders {
			ids[i] = int(v)
		}
		datasources = append(datasources, expandDataSourceFolders(ids)...)
	}

	topics := body.Topics
	if body.Topic != "" {
		topics = append(topics, body.Topic)
	}

	qids := body.QuestionIDs
	if len(qids) == 0 {
		qids = selectRandomQuestions(uint(folderID), body.Count, datasources, topics, body.WrongOnly, body.FlaggedOnly, body.FilterCombinator)
	}
	if len(qids) == 0 {
		http.Error(w, "no questions available", http.StatusBadRequest)
		return
	}

	attempt, err := createAttempt(uint(folderID), nil, body.Mode, qids)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonOK(w, attempt)
}

// selectRandomQuestions returns up to `count` question IDs for a folder, with
// questions without recorded answers ordered before previously answered
// questions and random ordering within each group.
func selectRandomQuestions(folderID uint, count int, datasources []uint, topics []string, wrongOnly bool, flaggedOnly bool, combinator string) []uint {
	if count == 0 {
		count = 10
	}
	if combinator != "or" {
		combinator = "and"
	}
	q := db.DB.Model(&models.Question{}).
		Joins("JOIN data_sources ds ON ds.id = questions.data_source_id").
		Where("ds.folder_id = ?", folderID)
	if len(datasources) > 0 {
		q = q.Where("questions.data_source_id IN ?", datasources)
	}
	if len(topics) > 0 {
		q = q.Where("questions.topic IN ?", topics)
	}
	wrongSQL := `questions.id IN (
		SELECT DISTINCT r.question_id FROM responses r WHERE r.is_correct = 0
	)`
	flaggedSQL := `(questions.flagged = ? OR questions.id IN (
		SELECT DISTINCT fq.question_id FROM flagged_questions fq
		JOIN attempts a ON a.id = fq.attempt_id
		WHERE a.folder_id = ?
	))`
	switch {
	case wrongOnly && flaggedOnly && combinator == "or":
		q = q.Where("(("+wrongSQL+") OR "+flaggedSQL+")", true, folderID)
	case wrongOnly && flaggedOnly:
		q = q.Where(wrongSQL).Where(flaggedSQL, true, folderID)
	case wrongOnly:
		q = q.Where(wrongSQL)
	case flaggedOnly:
		q = q.Where(flaggedSQL, true, folderID)
	}
	// Unanswered (NOT IN responses -> 0) sorts before answered (1); RANDOM()
	// shuffles within each group so the same unseen set isn't always first.
	q = q.Order(`(questions.id IN (SELECT DISTINCT question_id FROM responses)) ASC`).
		Order("RANDOM()")

	if count > 0 {
		q = q.Limit(count)
	}

	var qids []uint
	q.Pluck("questions.id", &qids)
	return qids
}

// GetAttempt returns full attempt detail (questions + existing responses) for resume.
func GetAttempt(w http.ResponseWriter, r *http.Request) {
	attemptID, _ := strconv.Atoi(chi.URLParam(r, "id"))
	detail, err := buildAttemptDetail(uint(attemptID))
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	jsonOK(w, detail)
}

// ListActiveAttempts returns incomplete attempts for a folder (for resume).
func ListActiveAttempts(w http.ResponseWriter, r *http.Request) {
	folderID, _ := strconv.Atoi(chi.URLParam(r, "fid"))
	var attempts []models.Attempt
	db.DB.Where("folder_id = ? AND completed_at IS NULL", folderID).
		Order("started_at desc").Find(&attempts)

	type activeAttempt struct {
		models.Attempt
		Answered int    `json:"answered"`
		QuizName string `json:"quiz_name,omitempty"`
	}

	result := make([]activeAttempt, 0, len(attempts))
	for _, a := range attempts {
		var answered int64
		db.DB.Model(&models.Response{}).Where("attempt_id = ?", a.ID).Count(&answered)
		aa := activeAttempt{Attempt: a, Answered: int(answered)}
		if a.QuizID != nil {
			var quiz models.Quiz
			db.DB.First(&quiz, a.QuizID)
			aa.QuizName = quiz.Name
		}
		result = append(result, aa)
	}
	jsonOK(w, result)
}

// DeleteAttempt abandons an attempt, removing its responses and question
// links along with the attempt itself.
func DeleteAttempt(w http.ResponseWriter, r *http.Request) {
	attemptID, _ := strconv.Atoi(chi.URLParam(r, "id"))
	db.DB.Where("attempt_id = ?", attemptID).Delete(&models.Response{})
	db.DB.Where("attempt_id = ?", attemptID).Delete(&models.AttemptQ{})
	db.DB.Where("attempt_id = ?", attemptID).Delete(&models.FlaggedQuestion{})
	db.DB.Delete(&models.Attempt{}, attemptID)
	w.WriteHeader(http.StatusNoContent)
}

func SubmitResponse(w http.ResponseWriter, r *http.Request) {
	attemptID, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var body struct {
		QuestionID uint `json:"question_id"`
		ChoiceID   uint `json:"choice_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	// Idempotent: if already answered, return existing response.
	var existing models.Response
	if err := db.DB.Where("attempt_id = ? AND question_id = ?", attemptID, body.QuestionID).First(&existing).Error; err == nil {
		var question models.Question
		db.DB.Preload("Choices").First(&question, body.QuestionID)
		jsonOK(w, map[string]any{"response": existing, "question": question})
		return
	}

	var choice models.Choice
	if err := db.DB.First(&choice, body.ChoiceID).Error; err != nil {
		http.Error(w, "choice not found", http.StatusNotFound)
		return
	}

	resp := models.Response{
		AttemptID:  uint(attemptID),
		QuestionID: body.QuestionID,
		ChoiceID:   body.ChoiceID,
		IsCorrect:  choice.IsCorrect,
		AnsweredAt: time.Now(),
	}
	db.DB.Create(&resp)

	var question models.Question
	db.DB.Preload("Choices").First(&question, body.QuestionID)
	jsonOK(w, map[string]any{"response": resp, "question": question})
}

func CompleteAttempt(w http.ResponseWriter, r *http.Request) {
	attemptID, _ := strconv.Atoi(chi.URLParam(r, "id"))

	var attempt models.Attempt
	if err := db.DB.First(&attempt, attemptID).Error; err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	var score int64
	db.DB.Model(&models.Response{}).
		Where("attempt_id = ? AND is_correct = 1", attemptID).Count(&score)

	now := time.Now()
	attempt.CompletedAt = &now
	attempt.Score = int(score)
	db.DB.Save(&attempt)

	detail, _ := buildAttemptDetail(uint(attemptID))
	jsonOK(w, detail)
}
