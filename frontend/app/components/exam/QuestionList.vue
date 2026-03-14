<template>
  <section
    class="question-list section-entrance"
    aria-label="Question list panel">
    <div class="question-header">
      <h3 class="question-range">
        Questions {{ startNumber }}–{{ startNumber + questions.length - 1 }}
      </h3>
      <p class="question-instruction">{{ instruction }}</p>
    </div>

    <div class="questions">
      <div
        v-for="(question, index) in questions"
        :key="question.id"
        class="question-item"
        :class="{ answered: answers[question.id] }">
        <div class="question-number">
          <span>{{ startNumber + index }}</span>
        </div>
        <div class="question-body">
          <p class="question-text">{{ question.text }}</p>
          <input
            :id="`question-${question.id}`"
            type="text"
            class="input-field mt-2"
            maxlength="40"
            placeholder="Type your answer..."
            :value="answers[question.id] || ''"
            @input="
              onAnswerChange(
                question.id,
                ($event.target as HTMLInputElement).value,
              )
            " />
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
interface Question {
  id: string;
  text: string;
}

interface Props {
  questions: Question[];
  startNumber: number;
  instruction: string;
  answers: Record<string, string>;
}

defineProps<Props>();

const emit = defineEmits<{
  updateAnswer: [questionId: string, answer: string];
}>();

function onAnswerChange(questionId: string, value: string): void {
  emit("updateAnswer", questionId, value);
}
</script>

<style scoped>
.question-list {
  @apply h-full overflow-y-auto px-4 md:px-8 py-6;
}

.question-header {
  @apply mb-6 pb-4 border-b border-slate-200 sticky top-0 z-10 bg-white/95 backdrop-blur-sm;
}

.question-range {
  @apply text-xs md:text-sm font-semibold uppercase tracking-[0.2em] text-sky-700;
}

.question-instruction {
  @apply text-xs md:text-sm text-slate-600 mt-1;
}

.questions {
  @apply space-y-5;
}

.question-item {
  @apply flex gap-4 p-4 rounded-xl bg-white border border-slate-200
    transition-all duration-200 shadow-sm hover:shadow-md;
}

.question-item.answered {
  @apply border-sky-300 bg-sky-50/50;
}

.question-number {
  @apply flex-shrink-0 w-8 h-8 rounded-full bg-slate-900 text-white
    flex items-center justify-center text-sm font-bold;
}

.question-body {
  @apply flex-1 min-w-0;
}

.question-text {
  @apply text-sm md:text-[15px] text-slate-800 leading-relaxed;
}
</style>
