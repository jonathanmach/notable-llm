<script setup lang="ts">
// Visual checkbox square. The surrounding <button aria-pressed> carries the semantics.
defineProps<{ state: 'on' | 'off' | 'partial' }>()
</script>

<template>
  <span
    class="w-[22px] h-[22px] rounded-[5px] border-2 flex items-center justify-center shrink-0"
    :style="state === 'off'
      ? { borderColor: 'var(--box)', background: 'var(--card)' }
      : { borderColor: 'var(--accent)', background: 'var(--accent)' }"
    aria-hidden="true"
  >
    <svg v-if="state === 'on'" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="var(--on-accent)" stroke-width="3.4" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12l5 5 9-10" /></svg>
    <svg v-else-if="state === 'partial'" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="var(--on-accent)" stroke-width="3.4" stroke-linecap="round"><path d="M6 12h12" /></svg>
  </span>
</template>
