package scoring

// AnswerItem represents a single question-answer pair.
type AnswerItem struct {
	QuestionID string `json:"questionId"`
	Answer     string `json:"answer"`
}

// ScoringRequest represents the full scoring request from Redis Stream.
type ScoringRequest struct {
	SubmissionID string       `json:"submissionId"`
	ExamID       string       `json:"examId"`
	UserID       string       `json:"userId"`
	Answers      []AnswerItem `json:"answers"`
	SubmittedAt  string       `json:"submittedAt"`
}

// ScoringResult holds the calculated score.
type ScoringResult struct {
	SubmissionID  string  `json:"submissionId"`
	ExamID        string  `json:"examId"`
	UserID        string  `json:"userId"`
	TotalScore    int     `json:"totalScore"`
	MaxScore      int     `json:"maxScore"`
	Percentage    float64 `json:"percentage"`
	CorrectCount  int     `json:"correctCount"`
	IncorrectList []string `json:"incorrectList"`
}

// MockAnswerKey simulates the answer key for an exam.
// In production, this would be fetched from Supabase.
var MockAnswerKey = map[string]string{
	"q1":  "pedagogical",
	"q2":  "real-time",
	"q3":  "retention",
	"q4":  "language",
	"q5":  "vocabulary",
	"q6":  "economic",
	"q7":  "human",
	"q8":  "community",
	"q9":  "complement",
	"q10": "administrative",
}

// Score evaluates submitted answers against the answer key and returns a ScoringResult.
func Score(req ScoringRequest) ScoringResult {
	correctCount := 0
	var incorrectList []string

	for _, item := range req.Answers {
		expected, exists := MockAnswerKey[item.QuestionID]
		if !exists {
			incorrectList = append(incorrectList, item.QuestionID)
			continue
		}

		if normalizeAnswer(item.Answer) == normalizeAnswer(expected) {
			correctCount++
		} else {
			incorrectList = append(incorrectList, item.QuestionID)
		}
	}

	maxScore := len(MockAnswerKey)
	percentage := 0.0
	if maxScore > 0 {
		percentage = float64(correctCount) / float64(maxScore) * 100
	}

	return ScoringResult{
		SubmissionID:  req.SubmissionID,
		ExamID:        req.ExamID,
		UserID:        req.UserID,
		TotalScore:    correctCount,
		MaxScore:      maxScore,
		Percentage:    percentage,
		CorrectCount:  correctCount,
		IncorrectList: incorrectList,
	}
}

// normalizeAnswer lowercases and trims whitespace for fair comparison.
func normalizeAnswer(s string) string {
	// Simple normalization: lowercase and trim
	result := ""
	for _, ch := range s {
		if ch >= 'A' && ch <= 'Z' {
			result += string(ch + 32)
		} else if ch != ' ' || (len(result) > 0 && result[len(result)-1] != ' ') {
			result += string(ch)
		}
	}
	// Trim trailing space
	if len(result) > 0 && result[len(result)-1] == ' ' {
		result = result[:len(result)-1]
	}
	// Trim leading space
	if len(result) > 0 && result[0] == ' ' {
		result = result[1:]
	}
	return result
}
