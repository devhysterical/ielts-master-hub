<template>
  <div class="reading-passage">
    <div class="passage-header">
      <span class="passage-label">Reading Passage {{ passageNumber }}</span>
      <h2 class="passage-title">{{ title }}</h2>
    </div>

    <div class="passage-content">
      <div
        v-for="(paragraph, index) in paragraphs"
        :key="index"
        class="paragraph">
        <p class="leading-7 text-navy-700">{{ paragraph }}</p>
      </div>
    </div>
  </div>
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
  @apply h-full overflow-y-auto px-8 py-6;
}

.passage-header {
  @apply mb-6 pb-4 border-b border-slate-200;
}

.passage-label {
  @apply text-xs font-semibold uppercase tracking-widest text-accent-primary mb-1 block;
}

.passage-title {
  @apply text-xl font-bold text-navy-900;
}

.passage-content {
  @apply space-y-4;
}

.paragraph {
  @apply text-[15px];
}
</style>
