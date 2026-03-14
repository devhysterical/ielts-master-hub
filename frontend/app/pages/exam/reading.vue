<template>
  <NuxtLayout name="exam">
    <div class="split-view">
      <section class="left-panel" aria-label="Passage panel">
        <ExamReadingPassage
          :passage-number="1"
          :title="passageTitle"
          :paragraphs="passageParagraphs" />
      </section>

      <div class="divider" aria-hidden="true" />

      <section class="right-panel" aria-label="Questions panel">
        <div class="status-bar">
          <div class="status-card">
            <p class="status-label">Completion</p>
            <p class="status-value">
              {{ examStore.answeredCount }} / {{ questions.length }} answered
            </p>
          </div>
          <div class="status-card">
            <p class="status-label">Question Set</p>
            <p class="status-value">Sentence Completion</p>
          </div>
        </div>

        <ExamQuestionList
          :questions="questions"
          :start-number="1"
          instruction="Complete the sentences below. Write NO MORE THAN TWO WORDS from the passage for each answer."
          :answers="examStore.answers"
          @update-answer="examStore.updateAnswer" />

        <div class="submit-section">
          <div class="flex items-center justify-between">
            <span class="text-sm text-slate-600">
              Ensure every response follows IELTS answer-length requirements.
            </span>
            <button
              id="submit-answers-btn"
              class="btn-primary"
              :disabled="examStore.isSubmitting || examStore.isSubmitted"
              @click="examStore.submitAnswers">
              <template v-if="examStore.isSubmitting">
                <svg
                  class="animate-spin -ml-1 mr-2 h-4 w-4 text-white"
                  fill="none"
                  viewBox="0 0 24 24">
                  <circle
                    class="opacity-25"
                    cx="12"
                    cy="12"
                    r="10"
                    stroke="currentColor"
                    stroke-width="4" />
                  <path
                    class="opacity-75"
                    fill="currentColor"
                    d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
                </svg>
                Submitting...
              </template>
              <template v-else-if="examStore.isSubmitted">
                ✓ Submitted
              </template>
              <template v-else> Submit Answers </template>
            </button>
          </div>

          <p v-if="examStore.error" class="mt-2 text-sm text-red-500">
            {{ examStore.error }}
          </p>
        </div>
      </section>
    </div>
  </NuxtLayout>
</template>

<script setup lang="ts">
import { useExamStore } from "~/stores/exam";

definePageMeta({
  layout: false,
});

const examStore = useExamStore();

onMounted(() => {
  examStore.setExamId("reading-exam-001");
});

const passageTitle =
  "The Impact of Artificial Intelligence on Modern Education";

const passageParagraphs = [
  "Artificial intelligence has fundamentally transformed the landscape of modern education, introducing unprecedented opportunities for personalized learning. Educational institutions worldwide are increasingly adopting AI-powered tools to enhance the teaching and learning experience, marking a significant departure from traditional pedagogical approaches.",
  "One of the most notable applications of AI in education is the development of adaptive learning platforms. These systems analyze individual student performance data in real-time, adjusting the difficulty and nature of content to match each learner's pace and style. Research conducted by the Stanford AI Lab has demonstrated that students using adaptive platforms show a 30% improvement in knowledge retention compared to those following conventional curricula.",
  "The integration of natural language processing (NLP) technology has also revolutionized language education. AI-powered language tutors can now provide instant feedback on pronunciation, grammar, and vocabulary usage, offering learners a level of individualized attention that was previously available only through one-on-one human tutoring. This democratization of language learning has made quality education accessible to students regardless of their geographic location or economic circumstances.",
  "However, the rapid adoption of AI in education has not been without controversy. Critics argue that over-reliance on technology may diminish the crucial human elements of teaching — empathy, mentorship, and the ability to inspire. A 2024 study published in the Journal of Educational Psychology found that while AI tools improved test scores, students reported feeling less connected to their learning community.",
  "Despite these concerns, proponents maintain that AI should be viewed as a complement to, rather than a replacement for, human educators. The most effective implementations of AI in education are those that free teachers from administrative burdens, allowing them to focus on the interpersonal aspects of education that technology cannot replicate. As the field continues to evolve, finding the optimal balance between technological efficiency and human connection remains the central challenge.",
];

const questions = [
  {
    id: "q1",
    text: "AI-powered tools represent a significant departure from traditional ______ approaches.",
  },
  {
    id: "q2",
    text: "Adaptive learning platforms analyze student performance data in ______.",
  },
  {
    id: "q3",
    text: "Students using adaptive platforms show a 30% improvement in knowledge ______.",
  },
  { id: "q4", text: "NLP technology has revolutionized ______ education." },
  {
    id: "q5",
    text: "AI language tutors can provide instant feedback on pronunciation, grammar, and ______ usage.",
  },
  {
    id: "q6",
    text: "Quality education has been made accessible regardless of geographic location or ______ circumstances.",
  },
  {
    id: "q7",
    text: "Critics argue that over-reliance on technology may diminish the ______ elements of teaching.",
  },
  {
    id: "q8",
    text: "A study found that students reported feeling less connected to their learning ______.",
  },
  { id: "q9", text: "AI should be viewed as a ______ to human educators." },
  {
    id: "q10",
    text: "The most effective AI implementations free teachers from ______ burdens.",
  },
];
</script>

<style scoped>
.split-view {
  @apply flex w-full h-full;
}

.left-panel {
  @apply w-full lg:w-1/2 bg-slate-50 border-r border-slate-200 overflow-hidden;
}

.divider {
  @apply hidden lg:block w-1 bg-slate-300 cursor-col-resize hover:bg-sky-600
    transition-colors duration-200 flex-shrink-0;
}

.right-panel {
  @apply w-full lg:w-1/2 bg-white overflow-hidden flex flex-col;
}

.submit-section {
  @apply flex-shrink-0 px-4 md:px-8 py-4 bg-white border-t border-slate-200;
}

.status-bar {
  @apply grid grid-cols-1 md:grid-cols-2 gap-3 px-4 md:px-8 pt-4;
}

.status-card {
  @apply rounded-lg border border-slate-200 bg-slate-50 px-4 py-3;
}

.status-label {
  @apply text-[11px] uppercase tracking-[0.16em] text-slate-500;
}

.status-value {
  @apply text-sm font-semibold text-slate-800 mt-0.5;
}

@media (max-width: 1023px) {
  .split-view {
    @apply flex-col;
  }
}
</style>
