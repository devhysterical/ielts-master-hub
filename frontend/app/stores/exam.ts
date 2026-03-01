import { defineStore } from "pinia";
import { ref, computed } from "vue";

interface Question {
  id: string;
  text: string;
}

interface ExamState {
  examId: string;
  answers: Record<string, string>;
  isSubmitting: boolean;
  isSubmitted: boolean;
  score: number | null;
  error: string | null;
}

export const useExamStore = defineStore("exam", () => {
  const examId = ref<string>("");
  const answers = ref<Record<string, string>>({});
  const isSubmitting = ref(false);
  const isSubmitted = ref(false);
  const score = ref<number | null>(null);
  const error = ref<string | null>(null);

  const answeredCount = computed(() => {
    return Object.values(answers.value).filter((a) => a.trim().length > 0)
      .length;
  });

  function setExamId(id: string): void {
    examId.value = id;
  }

  function updateAnswer(questionId: string, answer: string): void {
    answers.value[questionId] = answer;
  }

  async function submitAnswers(): Promise<void> {
    const config = useRuntimeConfig();

    isSubmitting.value = true;
    error.value = null;

    try {
      const payload = {
        examId: examId.value,
        userId: "mock-user-001",
        answers: Object.entries(answers.value).map(([questionId, answer]) => ({
          questionId,
          answer,
        })),
      };

      const response = await $fetch<{ submissionId: string }>(
        `${config.public.apiBaseUrl}/api/scoring/submit`,
        {
          method: "POST",
          body: payload,
        },
      );

      isSubmitted.value = true;
      console.log("Submission successful:", response);
    } catch (err: unknown) {
      const message =
        err instanceof Error ? err.message : "Failed to submit answers";
      error.value = message;
      console.error("Submission error:", err);
    } finally {
      isSubmitting.value = false;
    }
  }

  function resetExam(): void {
    examId.value = "";
    answers.value = {};
    isSubmitting.value = false;
    isSubmitted.value = false;
    score.value = null;
    error.value = null;
  }

  return {
    examId,
    answers,
    isSubmitting,
    isSubmitted,
    score,
    error,
    answeredCount,
    setExamId,
    updateAnswer,
    submitAnswers,
    resetExam,
  };
});
