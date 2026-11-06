<script setup lang="ts">
// A loose hand-drawn ring, as if circled with a red pen.
withDefaults(defineProps<{ width?: number; height?: number }>(), { width: 54, height: 44 })
</script>

<template>
  <svg :width="width" :height="height" viewBox="0 0 56 44" preserveAspectRatio="none" aria-hidden="true">
    <path
      d="M30 4C14 3 4 11 5 22c1 11 14 18 28 17 13-1 19-9 18-19C50 9 38 3 24 6"
      fill="none" stroke="var(--rule)" stroke-width="2.4" stroke-linecap="round"
      vector-effect="non-scaling-stroke"
    />
  </svg>
</template>
