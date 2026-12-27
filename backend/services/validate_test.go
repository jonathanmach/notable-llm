package services

import (
	"strings"
	"testing"
)

func good() QuestionInput {
	return QuestionInput{
		ID:          "q1",
		Question:    "Which service runs containers without managing servers?",
		Options:     []string{"Compute Engine", "Cloud Run", "Cloud SQL", "Bigtable"},
		Correct:     1,
		Explanation: "Cloud Run is serverless containers.",
		Topic:       "Compute",
	}
}

func TestValidateQuestions(t *testing.T) {
	cases := []struct {
		name   string
		edit   func(q *QuestionInput)
		fields []string // fields expected to be reported, in order
	}{
		{"valid", func(q *QuestionInput) {}, nil},
		{"no id is fine", func(q *QuestionInput) { q.ID = "" }, nil},
		{"a parent topic is fine", func(q *QuestionInput) { q.ParentTopic = "Architecture" }, nil},
		{"two options is enough", func(q *QuestionInput) { q.Options = q.Options[:2] }, nil},
		{"empty question", func(q *QuestionInput) { q.Question = "  " }, []string{"question"}},
		{"empty explanation", func(q *QuestionInput) { q.Explanation = "" }, []string{"explanation"}},
		{"empty topic", func(q *QuestionInput) { q.Topic = "" }, []string{"topic"}},
		{"one option", func(q *QuestionInput) { q.Options = q.Options[:1]; q.Correct = 0 }, []string{"options"}},
		{"seven options", func(q *QuestionInput) { q.Options = append(q.Options, "e", "f", "g") }, []string{"options"}},
		{"correct too high", func(q *QuestionInput) { q.Correct = 4 }, []string{"correct"}},
		{"correct negative", func(q *QuestionInput) { q.Correct = -1 }, []string{"correct"}},
		{"empty option", func(q *QuestionInput) { q.Options[2] = " " }, []string{"options[2]"}},
		{"repeated option", func(q *QuestionInput) { q.Options[3] = " cloud  RUN" }, []string{"options[3]"}},
		{"question too long", func(q *QuestionInput) { q.Question = strings.Repeat("x", maxQuestionLen+1) }, []string{"question"}},
		{"parent topic too long", func(q *QuestionInput) { q.ParentTopic = strings.Repeat("x", maxTopicLen+1) }, []string{"parent_topic"}},
		{"several problems at once", func(q *QuestionInput) { q.Topic = ""; q.Correct = 9 }, []string{"topic", "correct"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			q := good()
			c.edit(&q)
			problems := ValidateQuestions([]QuestionInput{q})
			var got []string
			for _, p := range problems {
				got = append(got, p.Field)
				if p.Index != 0 || p.ID != q.ID {
					t.Errorf("problem %+v doesn't point at the question", p)
				}
			}
			if strings.Join(got, ",") != strings.Join(c.fields, ",") {
				t.Errorf("fields = %v, want %v (%v)", got, c.fields, problems)
			}
		})
	}
}

func TestValidateQuestions_List(t *testing.T) {
	a, b, c := good(), good(), good()
	b.ID, b.Question = "q2", "Second question?"
	c.ID, c.Question = "q1", "Third question?" // repeats a's id
	problems := ValidateQuestions([]QuestionInput{a, b, c})
	if len(problems) != 1 || problems[0].Index != 2 || problems[0].Field != "id" {
		t.Fatalf("duplicate id: %+v", problems)
	}
	if got := problems[0].String(); got != `question 3 (id "q1"), id: same id as question 1` {
		t.Errorf("String() = %q", got)
	}

	tooMany := make([]QuestionInput, MaxQuestionsPerCall+1)
	if p := ValidateQuestions(tooMany); len(p) != 1 || p[0].Field != "questions" {
		t.Errorf("too many: %+v", p)
	}
}

func TestValidateQuestions_RepeatedText(t *testing.T) {
	a, b := good(), good()
	b.ID, b.Question = "q2", "  which SERVICE runs containers without managing servers? "
	problems := ValidateQuestions([]QuestionInput{a, b})
	if len(problems) != 1 || problems[0].Index != 1 || problems[0].Message != "same text as question 1" {
		t.Fatalf("problems: %v", problems)
	}
}
