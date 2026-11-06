<script setup lang="ts">
defineProps<{ label: string; hint?: string }>()
const on = defineModel<boolean>({ required: true })
</script>

<template>
  <button
    type="button"
    role="switch"
    :aria-checked="on"
    class="w-full flex items-center justify-between gap-3 min-h-[56px] py-1 border-0 border-t border-solid border-hair bg-transparent text-left text-base"
    @click="on = !on"
  >
    <span class="flex flex-col gap-px">
      <span>{{ label }}</span>
      <span v-if="hint" class="text-[13px] muted">{{ hint }}</span>
    </span>
    <span
      class="relative w-[46px] h-[26px] rounded-full shrink-0 transition-colors"
      :style="{ background: on ? 'var(--accent)' : 'var(--track)' }"
      aria-hidden="true"
    >
      <span
        class="absolute top-[3px] w-5 h-5 rounded-full bg-white shadow transition-[left]"
        :style="{ left: on ? '23px' : '3px' }"
      />
    </span>
  </button>
</template>
