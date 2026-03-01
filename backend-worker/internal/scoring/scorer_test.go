package scoring

import (
	"testing"
)

func TestScore_AllCorrect(t *testing.T) {
	req := ScoringRequest{
		SubmissionID: "sub-001",
		ExamID:       "exam-001",
		UserID:       "user-001",
		Answers: []AnswerItem{
			{QuestionID: "q1", Answer: "pedagogical"},
			{QuestionID: "q2", Answer: "real-time"},
			{QuestionID: "q3", Answer: "retention"},
			{QuestionID: "q4", Answer: "language"},
			{QuestionID: "q5", Answer: "vocabulary"},
			{QuestionID: "q6", Answer: "economic"},
			{QuestionID: "q7", Answer: "human"},
			{QuestionID: "q8", Answer: "community"},
			{QuestionID: "q9", Answer: "complement"},
			{QuestionID: "q10", Answer: "administrative"},
		},
	}

	result := Score(req)

	if result.TotalScore != 10 {
		t.Errorf("expected TotalScore=10, got %d", result.TotalScore)
	}
	if result.MaxScore != 10 {
		t.Errorf("expected MaxScore=10, got %d", result.MaxScore)
	}
	if result.Percentage != 100.0 {
		t.Errorf("expected Percentage=100.0, got %.2f", result.Percentage)
	}
	if len(result.IncorrectList) != 0 {
		t.Errorf("expected no incorrect answers, got %v", result.IncorrectList)
	}
}

func TestScore_PartialCorrect(t *testing.T) {
	req := ScoringRequest{
		SubmissionID: "sub-002",
		ExamID:       "exam-001",
		UserID:       "user-002",
		Answers: []AnswerItem{
			{QuestionID: "q1", Answer: "pedagogical"},
			{QuestionID: "q2", Answer: "wrong answer"},
			{QuestionID: "q3", Answer: "retention"},
			{QuestionID: "q4", Answer: "wrong"},
		},
	}

	result := Score(req)

	if result.CorrectCount != 2 {
		t.Errorf("expected CorrectCount=2, got %d", result.CorrectCount)
	}
	if len(result.IncorrectList) != 2 {
		t.Errorf("expected 2 incorrect, got %d", len(result.IncorrectList))
	}
}

func TestScore_CaseInsensitive(t *testing.T) {
	req := ScoringRequest{
		SubmissionID: "sub-003",
		ExamID:       "exam-001",
		UserID:       "user-003",
		Answers: []AnswerItem{
			{QuestionID: "q1", Answer: "Pedagogical"},
			{QuestionID: "q2", Answer: "REAL-TIME"},
			{QuestionID: "q7", Answer: "  Human  "},
		},
	}

	result := Score(req)

	if result.CorrectCount != 3 {
		t.Errorf("expected CorrectCount=3 (case-insensitive), got %d", result.CorrectCount)
	}
}

func TestScore_EmptyAnswers(t *testing.T) {
	req := ScoringRequest{
		SubmissionID: "sub-004",
		ExamID:       "exam-001",
		UserID:       "user-004",
		Answers:      []AnswerItem{},
	}

	result := Score(req)

	if result.TotalScore != 0 {
		t.Errorf("expected TotalScore=0, got %d", result.TotalScore)
	}
	if result.Percentage != 0.0 {
		t.Errorf("expected Percentage=0.0, got %.2f", result.Percentage)
	}
}

func TestScore_UnknownQuestion(t *testing.T) {
	req := ScoringRequest{
		SubmissionID: "sub-005",
		ExamID:       "exam-001",
		UserID:       "user-005",
		Answers: []AnswerItem{
			{QuestionID: "q999", Answer: "something"},
		},
	}

	result := Score(req)

	if result.CorrectCount != 0 {
		t.Errorf("expected CorrectCount=0 for unknown question, got %d", result.CorrectCount)
	}
	if len(result.IncorrectList) != 1 || result.IncorrectList[0] != "q999" {
		t.Errorf("expected q999 in incorrect list, got %v", result.IncorrectList)
	}
}

func TestNormalizeAnswer(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Hello", "hello"},
		{"  spaces  ", "spaces"},
		{"UPPER CASE", "upper case"},
		{"", ""},
		{"already lowercase", "already lowercase"},
	}

	for _, tc := range tests {
		got := normalizeAnswer(tc.input)
		if got != tc.expected {
			t.Errorf("normalizeAnswer(%q) = %q, want %q", tc.input, got, tc.expected)
		}
	}
}
