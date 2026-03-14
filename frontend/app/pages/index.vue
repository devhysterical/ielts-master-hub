<template>
  <div class="min-h-screen flex items-center justify-center text-slate-700">
    Redirecting to exam...
  </div>
</template>

<script setup lang="ts">
definePageMeta({
  layout: false,
});

await navigateTo("/exam/reading", { replace: true });
</script>
