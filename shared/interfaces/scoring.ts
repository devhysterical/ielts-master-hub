/** Shared TypeScript interfaces for the scoring module. */

export interface AnswerItem {
  questionId: string;
  answer: string;
}

export interface SubmitAnswersRequest {
  examId: string;
  userId: string;
  answers: AnswerItem[];
}

export interface SubmitAnswersResponse {
  submissionId: string;
  status: "queued" | "processing" | "completed" | "failed";
  message: string;
}

export interface ScoringResult {
  submissionId: string;
  examId: string;
  userId: string;
  totalScore: number;
  maxScore: number;
  percentage: number;
  correctCount: number;
  incorrectList: string[];
}
