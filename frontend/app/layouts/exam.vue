<template>
  <div class="exam-layout">
    <header class="exam-header">
      <div class="header-shell">
        <div class="flex items-center gap-3 min-w-0">
          <div class="brand-mark" aria-hidden="true">IM</div>
          <div class="min-w-0">
            <p class="platform-label">IELTS Master Hub</p>
            <h1 class="exam-title">Academic Reading Examination</h1>
          </div>
        </div>

        <div class="exam-meta">
          <div class="meta-pill">Section 1 of 3</div>
          <div id="exam-timer" class="timer-pill">
            <svg
              class="w-4 h-4"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
              aria-hidden="true">
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            <span class="font-mono text-sm font-semibold">60:00</span>
          </div>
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
  @apply min-h-screen flex flex-col;
}

.exam-header {
  @apply bg-slate-950 border-b border-slate-800/70 flex-shrink-0 sticky top-0 z-50;
}

.exam-body {
  @apply flex-1 flex overflow-hidden;
  height: calc(100vh - 3.5rem);
}

.header-shell {
  @apply h-14 max-w-screen-2xl mx-auto px-4 md:px-6 flex items-center justify-between gap-4;
}

.brand-mark {
  @apply w-8 h-8 rounded-md bg-sky-700 text-white text-xs font-bold
    flex items-center justify-center tracking-wider;
}

.platform-label {
  @apply text-[11px] uppercase tracking-[0.16em] text-slate-400;
}

.exam-title {
  @apply text-base md:text-lg text-white leading-tight whitespace-nowrap overflow-hidden text-ellipsis;
}

.exam-meta {
  @apply flex items-center gap-2;
}

.meta-pill {
  @apply hidden md:flex px-2.5 py-1 rounded-full bg-slate-800 text-slate-300 text-xs tracking-wide;
}

.timer-pill {
  @apply inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full
    bg-slate-900 text-slate-200 border border-slate-700;
}
</style>
