<script setup lang="ts">
import { computed, ref, nextTick } from 'vue'
import { useQuery, useQueries, useMutation, useQueryClient } from '@tanstack/vue-query'
import { SlidersHorizontal, Plus, ChevronRight } from 'lucide-vue-next'
import { api, type ActiveAttempt, type Folder } from '../api/client'
import { TAB_COLORS, tabStyle } from '../lib/colors'
import { childFolders } from '../lib/tree'
import { initial, modeLabel, plural } from '../lib/format'

const qc = useQueryClient()

const { data: foldersData, isLoading } = useQuery({ queryKey: ['folders'], queryFn: api.getFolders })
const folders = computed(() => foldersData.value ?? [])
const topLevel = computed(() => childFolders(folders.value, null))

// In-progress quizzes live per folder; gather them for the desk.
const activeQueries = useQueries({
  queries: computed(() =>
    folders.value.map(f => ({
      queryKey: ['active-attempts', f.id],
      queryFn: () => api.getActiveAttempts(f.id),
    })),
  ),
})
const sourceQueries = useQueries({
  queries: computed(() =>
    topLevel.value.map(f => ({
      queryKey: ['datasources', f.id],
      queryFn: () => api.getDataSources(f.id),
    })),
  ),
})

interface DeskItem { attempt: ActiveAttempt; folder: Folder }
const desk = computed<DeskItem[]>(() => {
  const items: DeskItem[] = []
  activeQueries.value.forEach((q, i) => {
    const folder = folders.value[i]
    if (!folder) return
    for (const a of q.data ?? []) items.push({ attempt: a, folder })
  })
  return items.sort((a, b) => b.attempt.started_at.localeCompare(a.attempt.started_at))
})
const mainItem = computed(() => desk.value[0])
const otherItems = computed(() => desk.value.slice(1, 4))

const quizTitle = (it: DeskItem) => `${it.attempt.quiz_name || 'Quick quiz'}, ${it.folder.name}`
const toGo = (a: ActiveAttempt) => Math.max(0, a.total - a.answered)

function folderMeta(f: Folder, i: number): string {
  const sources = sourceQueries.value[i]?.data
  const parts: string[] = []
  if (sources) parts.push(plural(sources.length, 'source'))
  const subs = childFolders(folders.value, f.id).length
  if (subs) parts.push(plural(subs, 'sub-notebook'))
  return parts.join(' · ') || f.description || ''
}

// ── New notebook ────────────────────────────────
const creating = ref(false)
const nameInput = ref<HTMLInputElement | null>(null)
const form = ref({ name: '', description: '', color: TAB_COLORS[0], parent_id: null as number | null })

async function startCreate() {
  form.value = { name: '', description: '', color: TAB_COLORS[folders.value.length % TAB_COLORS.length], parent_id: null }
  creating.value = true
  await nextTick()
  nameInput.value?.focus()
}

const createMut = useMutation({
  mutationFn: () => api.createFolder({ ...form.value, name: form.value.name.trim() }),
  onSuccess: () => {
    qc.invalidateQueries({ queryKey: ['folders'] })
    creating.value = false
  },
})
</script>

<template>
  <main class="page gap-6!">
    <header class="flex justify-between items-end pt-1">
      <h1 class="m-0 text-[32px] font-extrabold tracking-tight leading-none">Study desk</h1>
      <RouterLink to="/settings" class="icon-btn" aria-label="Settings">
        <SlidersHorizontal :size="20" :stroke-width="1.8" />
      </RouterLink>
    </header>

    <!-- The quiz still on the desk -->
    <section v-if="mainItem" class="card card-lift ruled bg-position-[0_58px] px-[18px] pb-[18px] -rotate-[0.6deg] flex flex-col">
      <div class="h-[58px] border-b-2 border-rule flex items-center justify-between gap-3">
        <span class="text-[15px] font-semibold muted">Still on the desk</span>
        <span class="hand text-[22px] font-bold text-rule -rotate-[4deg]">{{ toGo(mainItem.attempt) }} to go!</span>
      </div>
      <h2 class="m-0 pt-1.5 text-[21px] font-bold leading-8">{{ quizTitle(mainItem) }}</h2>
      <p class="m-0 text-base leading-8 muted">
        {{ mainItem.attempt.answered }} of {{ mainItem.attempt.total }} answered in {{ modeLabel(mainItem.attempt.mode).toLowerCase() }} mode
      </p>
      <RouterLink :to="`/attempts/${mainItem.attempt.id}`" class="btn btn-primary mt-3.5 text-[17px]">Pick it back up</RouterLink>
    </section>

    <RouterLink
      v-for="(it, i) in otherItems"
      :key="it.attempt.id"
      :to="`/attempts/${it.attempt.id}`"
      class="card flex items-center gap-3 px-4 py-3.5 no-underline text-ink hover:text-ink -mt-3"
      :class="i % 2 ? '-rotate-[0.4deg]' : 'rotate-[0.5deg]'"
    >
      <span class="w-1.5 h-[34px] rounded-[3px] shrink-0" :style="{ background: tabStyle(it.folder.color).background }" />
      <span class="flex-1 min-w-0 flex flex-col gap-0.5">
        <span class="text-base font-bold truncate">{{ quizTitle(it) }}</span>
        <span class="text-sm muted">{{ it.attempt.answered }} of {{ it.attempt.total }} answered</span>
      </span>
      <span class="text-[15px] font-bold text-accent">Resume</span>
    </RouterLink>

    <section class="flex flex-col gap-4">
      <div class="flex justify-between items-center">
        <h2 class="section-title">Notebooks</h2>
        <button type="button" class="btn-sm inline-flex items-center gap-1.5" @click="startCreate">
          <Plus :size="16" :stroke-width="2.4" /> Add notebook
        </button>
      </div>

      <form v-if="creating" class="card p-4 flex flex-col gap-3" @submit.prevent="form.name.trim() && createMut.mutate()">
        <h3 class="card-head -mt-2">New notebook</h3>
        <div>
          <label class="field-label" for="nb-name">Name</label>
          <input id="nb-name" ref="nameInput" v-model="form.name" class="input" placeholder="e.g. Google Associate Cloud Engineer" />
        </div>
        <div>
          <label class="field-label" for="nb-desc">Description (optional)</label>
          <input id="nb-desc" v-model="form.description" class="input" />
        </div>
        <div>
          <label class="field-label" for="nb-parent">Inside</label>
          <select id="nb-parent" v-model="form.parent_id" class="input">
            <option :value="null">Nothing, keep it on the desk</option>
            <option v-for="f in folders" :key="f.id" :value="f.id">{{ f.name }}</option>
          </select>
        </div>
        <fieldset class="border-0 p-0 m-0">
          <legend class="field-label">Tab colour</legend>
          <div class="flex gap-2.5 flex-wrap">
            <button
              v-for="c in TAB_COLORS"
              :key="c"
              type="button"
              class="w-11 h-11 rounded-lg border-2 flex items-center justify-center"
              :style="{ background: c, borderColor: form.color === c ? 'var(--ink)' : 'transparent' }"
              :aria-label="`Tab colour ${c}`"
              :aria-pressed="form.color === c"
              @click="form.color = c"
            />
          </div>
        </fieldset>
        <p v-if="createMut.error.value" class="m-0 text-sm text-pen-red">{{ createMut.error.value.message }}</p>
        <div class="grid grid-cols-2 gap-2">
          <button type="button" class="btn btn-outline" @click="creating = false">Cancel</button>
          <button type="submit" class="btn btn-primary" :disabled="!form.name.trim() || createMut.isPending.value">
            {{ createMut.isPending.value ? 'Adding…' : 'Add notebook' }}
          </button>
        </div>
      </form>

      <RouterLink
        v-for="(f, i) in topLevel"
        :key="f.id"
        :to="`/folders/${f.id}`"
        class="relative flex flex-col pt-3.5 mb-2 no-underline text-ink hover:text-ink"
      >
        <span class="nb-tab" :style="tabStyle(f.color)">{{ initial(f.name) }}</span>
        <span class="card card-stack p-4 flex justify-between items-center gap-3">
          <span class="flex flex-col gap-1 min-w-0">
            <span class="text-lg font-bold leading-tight">{{ f.name }}</span>
            <span v-if="folderMeta(f, i)" class="text-sm muted">{{ folderMeta(f, i) }}</span>
          </span>
          <ChevronRight :size="18" class="muted shrink-0" />
        </span>
      </RouterLink>

      <div v-if="!isLoading && !folders.length && !creating" class="text-center py-10 flex flex-col items-center gap-3">
        <p class="hand text-2xl m-0">The desk is empty.</p>
        <p class="m-0 muted">Add a notebook, then import some questions into it.</p>
      </div>
    </section>
  </main>
</template>
