<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{ text: string; inline?: boolean }>(), { inline: false })

const isBullet = (l: string) => /^-\s*\S/.test(l)
const isNumbered = (l: string) => /^\d+[.)]\s+\S/.test(l)
const imageUrl = (l: string) => l.match(/^\[Image:\s*(.+?)\]$/)?.[1]

type Block =
  | { kind: 'ul'; items: string[] }
  | { kind: 'ol'; items: string[] }
  | { kind: 'img'; url: string }
  | { kind: 'p'; text: string }

const blocks = computed<Block[]>(() =>
  props.text
    .split(/\n{2,}/)
    .map(b => b.trim())
    .filter(Boolean)
    .map((block): Block => {
      const lines = block.split('\n').map(l => l.trim()).filter(Boolean)
      if (lines.length && lines.every(isBullet)) return { kind: 'ul', items: lines.map(l => l.replace(/^-\s*/, '')) }
      if (lines.length && lines.every(isNumbered)) return { kind: 'ol', items: lines.map(l => l.replace(/^\d+[.)]\s+/, '')) }
      const url = lines.length === 1 ? imageUrl(lines[0]) : undefined
      if (url) return { kind: 'img', url }
      return { kind: 'p', text: lines.join(' ') }
    }),
)

// A single plain paragraph renders as a <span> when inline (e.g. inside a button).
const plainInline = computed(() => {
  const only = blocks.value.length === 1 ? blocks.value[0] : undefined
  return props.inline && only?.kind === 'p' ? only.text : null
})
</script>

<template>
  <span v-if="plainInline !== null">{{ plainInline }}</span>
  <div v-else>
    <template v-for="(b, i) in blocks" :key="i">
      <component
        :is="b.kind" v-if="b.kind === 'ul' || b.kind === 'ol'"
        class="space-y-1 pl-5" :class="[b.kind === 'ul' ? 'list-disc' : 'list-decimal', { 'mt-2': i > 0 }]"
      >
        <li v-for="(item, j) in b.items" :key="j">{{ item }}</li>
      </component>
      <p v-else-if="b.kind === 'img'" class="m-0" :class="{ 'mt-3': i > 0 }">
        <a :href="b.url" target="_blank" rel="noreferrer" class="font-semibold underline">Open image</a>
      </p>
      <p v-else class="m-0" :class="{ 'mt-3': i > 0 }">{{ b.text }}</p>
    </template>
  </div>
</template>
