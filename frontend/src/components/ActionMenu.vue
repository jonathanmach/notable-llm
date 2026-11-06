<script setup lang="ts">
import { ref, onBeforeUnmount, watch, type Component } from 'vue'
import { MoreHorizontal } from 'lucide-vue-next'

export interface MenuItem { label: string; icon?: Component; danger?: boolean; onSelect: () => void }

withDefaults(defineProps<{ items: MenuItem[]; label: string; bare?: boolean }>(), { bare: false })

const open = ref(false)
const root = ref<HTMLElement | null>(null)

function onDocClick(e: MouseEvent) {
  if (root.value && !root.value.contains(e.target as Node)) open.value = false
}
function onKey(e: KeyboardEvent) {
  if (e.key === 'Escape') open.value = false
}
watch(open, o => {
  if (o) {
    document.addEventListener('click', onDocClick, true)
    document.addEventListener('keydown', onKey)
  } else {
    document.removeEventListener('click', onDocClick, true)
    document.removeEventListener('keydown', onKey)
  }
})
onBeforeUnmount(() => { open.value = false })

function select(item: MenuItem) {
  open.value = false
  item.onSelect()
}
</script>

<template>
  <div ref="root" class="relative">
    <button
      type="button"
      :class="bare ? 'icon-btn-bare' : 'icon-btn'"
      :aria-label="label"
      aria-haspopup="menu"
      :aria-expanded="open"
      @click="open = !open"
    >
      <MoreHorizontal :size="20" />
    </button>
    <div
      v-if="open"
      role="menu"
      class="absolute right-0 top-12 z-30 min-w-[200px] card card-lift py-1 overflow-hidden"
    >
      <button
        v-for="item in items"
        :key="item.label"
        role="menuitem"
        type="button"
        class="w-full flex items-center gap-3 px-4 min-h-[46px] border-0 bg-transparent text-left text-[15px] font-semibold hover:bg-card-sunk"
        :class="item.danger ? 'text-pen-red' : 'text-ink'"
        @click="select(item)"
      >
        <component :is="item.icon" v-if="item.icon" :size="16" />
        {{ item.label }}
      </button>
    </div>
  </div>
</template>
