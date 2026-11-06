<script setup lang="ts">
import type { RouteLocationRaw } from 'vue-router'
import { ChevronLeft, X } from 'lucide-vue-next'

withDefaults(defineProps<{ to: RouteLocationRaw; label: string; close?: boolean }>(), { close: false })
</script>

<template>
  <RouterLink :to="to" :aria-label="label" class="icon-btn">
    <X v-if="close" :size="18" :stroke-width="2.2" />
    <ChevronLeft v-else :size="20" :stroke-width="2" />
  </RouterLink>
</template>
