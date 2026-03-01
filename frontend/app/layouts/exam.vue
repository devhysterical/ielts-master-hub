<template>
  <div class="exam-layout">
    <header class="exam-header">
      <div
        class="flex items-center justify-between max-w-screen-2xl mx-auto px-6 h-full">
        <div class="flex items-center gap-3">
          <h1 class="text-lg font-bold text-white tracking-wide">
            IELTS Master Hub
          </h1>
          <span
            class="px-2.5 py-0.5 bg-blue-500/20 text-blue-300 text-xs font-medium rounded-full uppercase tracking-wider">
            Reading Test
          </span>
        </div>
        <div id="exam-timer" class="flex items-center gap-2 text-slate-300">
          <svg
            class="w-5 h-5"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24">
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
          <span class="font-mono text-sm font-semibold">60:00</span>
        </div>
      </div>
    </header>

    <main class="exam-body">
      <slot />
    </main>
  </div>
</template>

<script setup lang="ts"></script>

<style scoped>
.exam-layout {
  @apply min-h-screen flex flex-col bg-slate-100;
}

.exam-header {
  @apply h-14 bg-navy-800 border-b border-navy-700 flex-shrink-0 sticky top-0 z-50;
}

.exam-body {
  @apply flex-1 flex overflow-hidden;
  height: calc(100vh - 3.5rem);
}
</style>
