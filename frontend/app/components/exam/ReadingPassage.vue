<template>
  <section
    class="reading-passage section-entrance"
    aria-label="Reading passage panel">
    <div class="passage-header">
      <span class="passage-label">Passage {{ passageNumber }}</span>
      <h2 class="passage-title">{{ title }}</h2>
      <p class="passage-subtitle">
        Read the passage carefully before answering the questions in the right
        panel.
      </p>
    </div>

    <div class="passage-content">
      <div
        v-for="(paragraph, index) in paragraphs"
        :key="index"
        class="paragraph">
        <p class="paragraph-index" aria-hidden="true">{{ index + 1 }}</p>
        <p class="paragraph-text">{{ paragraph }}</p>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
interface Props {
  passageNumber: number;
  title: string;
  paragraphs: string[];
}

defineProps<Props>();
</script>

<style scoped>
.reading-passage {
  @apply h-full overflow-y-auto px-4 md:px-8 py-6;
}

.passage-header {
  @apply mb-6 pb-4 border-b border-slate-200 sticky top-0 z-10
    bg-slate-50/95 backdrop-blur-sm;
}

.passage-label {
  @apply text-xs font-semibold uppercase tracking-[0.2em] text-sky-700 mb-1 block;
}

.passage-title {
  @apply text-2xl font-bold text-slate-900 leading-tight;
}

.passage-subtitle {
  @apply mt-2 text-sm text-slate-600;
}

.passage-content {
  @apply space-y-4;
}

.paragraph {
  @apply grid grid-cols-[2rem_1fr] gap-3 text-[15px] md:text-base;
}

.paragraph-index {
  @apply text-xs md:text-sm font-semibold text-slate-400 pt-0.5;
}

.paragraph-text {
  @apply leading-7 text-slate-800;
}
</style>
