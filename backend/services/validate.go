package services

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Limits on question content. Set well above the longest content in the
// question bank on 2026-11-13 (question 801, explanation 3936, option 394,
// topic 35 characters; largest file 50 questions).
const (
	MaxQuestionsPerCall = 500
	maxQuestionLen      = 2000
	maxExplanationLen   = 8000
	maxOptionLen        = 1000
	maxTopicLen         = 100
	maxCategoryLen      = 100
	maxIDLen            = 200
	minOptions          = 2
	maxOptions          = 6 // labels A–F
)

// ValidateQuestions checks every question against the rules and returns all
// problems found, so a caller can fix them in one go. No problems means the
// list can be stored as-is.
func ValidateQuestions(items []QuestionInput) []Problem {
	var out []Problem
	if len(items) > MaxQuestionsPerCall {
		return []Problem{{Index: MaxQuestionsPerCall, Field: "questions",
			Message: fmt.Sprintf("at most %d questions per call, got %d", MaxQuestionsPerCall, len(items))}}
	}
	seenIDs := map[string]int{}
	seenTexts := map[string]int{}
	for i, q := range items {
		add := func(field, format string, args ...any) {
			out = append(out, Problem{Index: i, ID: q.ID, Field: field, Message: fmt.Sprintf(format, args...)})
		}

		if q.ID != "" {
			if first, dup := seenIDs[q.ID]; dup {
				add("id", "same id as question %d", first+1)
			} else {
				seenIDs[q.ID] = i
			}
			tooLong(add, "id", q.ID, maxIDLen)
		}
		required(add, "question", q.Question, maxQuestionLen)
		if key := normalise(q.Question); key != "" {
			if first, dup := seenTexts[key]; dup {
				add("question", "same text as question %d", first+1)
			} else {
				seenTexts[key] = i
			}
		}
		required(add, "explanation", q.Explanation, maxExplanationLen)
		required(add, "topic", q.Topic, maxTopicLen)
		tooLong(add, "category", q.Category, maxCategoryLen)

		n := len(q.Options)
		if n < minOptions || n > maxOptions {
			add("options", "needs %d to %d options, got %d", minOptions, maxOptions, n)
		}
		seenOpts := map[string]int{}
		for j, opt := range q.Options {
			field := fmt.Sprintf("options[%d]", j)
			key := normalise(opt)
			if key == "" {
				add(field, "is empty")
				continue
			}
			tooLong(add, field, opt, maxOptionLen)
			if first, dup := seenOpts[key]; dup {
				add(field, "same text as options[%d]", first)
			} else {
				seenOpts[key] = j
			}
		}
		if n > 0 && (q.Correct < 0 || q.Correct >= n) {
			add("correct", "is %d but must be an index into options (0 to %d)", q.Correct, n-1)
		}
	}
	return out
}

func required(add func(string, string, ...any), field, value string, max int) {
	if strings.TrimSpace(value) == "" {
		add(field, "is empty")
		return
	}
	tooLong(add, field, value, max)
}

func tooLong(add func(string, string, ...any), field, value string, max int) {
	if n := utf8.RuneCountInString(value); n > max {
		add(field, "is %d characters, the limit is %d", n, max)
	}
}

// normalise lower-cases s and collapses runs of whitespace, so "Cloud  Run"
// and "cloud run" count as the same text.
func normalise(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}
