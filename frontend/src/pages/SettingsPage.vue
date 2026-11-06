<script setup lang="ts">
import { ref } from 'vue'
import { Sun, Moon, Monitor, Check } from 'lucide-vue-next'
import BackButton from '../components/BackButton.vue'
import { useTheme, type Theme } from '../composables/useTheme'
import { getServerUrl, setServerUrl } from '../api/client'

const { theme, setTheme } = useTheme()
const THEMES: Array<{ value: Theme; icon: typeof Sun; label: string; desc: string }> = [
  { value: 'light', icon: Sun, label: 'Desk', desc: 'Light, always' },
  { value: 'system', icon: Monitor, label: 'System', desc: 'Match device' },
  { value: 'dark', icon: Moon, label: 'Night', desc: 'Dark, always' },
]

const serverUrl = ref(getServerUrl())
const saved = ref(false)
let timer: number | undefined
function save() {
  setServerUrl(serverUrl.value)
  saved.value = true
  window.clearTimeout(timer)
  timer = window.setTimeout(() => { saved.value = false }, 2000)
}
</script>

<template>
  <main class="page">
    <div class="flex items-center gap-3">
      <BackButton to="/" label="Back to study desk" />
      <h1 class="m-0 text-[26px] font-extrabold tracking-tight">Settings</h1>
    </div>

    <section class="card px-4 pb-4 flex flex-col">
      <h2 class="card-head">Appearance</h2>
      <div class="grid grid-cols-3 gap-2 pt-3.5" role="radiogroup" aria-label="Theme">
        <button
          v-for="t in THEMES" :key="t.value" type="button" role="radio" :aria-checked="theme === t.value"
          class="p-3 min-h-[88px] rounded-lg border-2 bg-card text-left flex flex-col gap-1"
          :style="{ borderColor: theme === t.value ? 'var(--accent)' : 'var(--line)' }"
          @click="setTheme(t.value)"
        >
          <component :is="t.icon" :size="18" :class="theme === t.value ? 'text-accent' : 'muted'" />
          <span class="text-[15px] font-bold"><span :class="{ 'hl-mark': theme === t.value }">{{ t.label }}</span></span>
          <span class="text-[13px] muted">{{ t.desc }}</span>
        </button>
      </div>
    </section>

    <form class="card px-4 pb-4 flex flex-col gap-2" @submit.prevent="save">
      <h2 class="card-head"><label for="server">Backend server</label></h2>
      <div class="flex gap-2 pt-2">
        <input
          id="server" v-model="serverUrl" type="url" class="input flex-1"
          placeholder="http://192.168.x.x:8090" @input="saved = false"
        />
        <button type="submit" class="btn min-h-[46px]! px-4!" :class="saved ? 'btn-outline' : 'btn-primary'">
          <template v-if="saved"><Check :size="16" /> Saved</template>
          <template v-else>Save</template>
        </button>
      </div>
      <p class="m-0 text-sm muted">Needed for the Android app. Leave it empty to use this site's own server.</p>
    </form>
  </main>
</template>
