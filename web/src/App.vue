<script setup lang="ts">
import { onMounted, ref } from 'vue'

type Result = { status: string; dropped?: number }
const loading = ref(false)
const live = ref<Result | null>(null)
const logging = ref<Result | null>(null)
const error = ref('')
async function request(path: string): Promise<Result> {
  const response = await fetch(path, { cache: 'no-store', signal: AbortSignal.timeout(5000) })
  if (!response.ok && response.status !== 503) throw new Error('Request failed')
  const data: unknown = await response.json()
  if (typeof data !== 'object' || data === null || !('status' in data) || typeof data.status !== 'string') throw new Error('Invalid response')
  return { status: data.status, ...('dropped' in data && typeof data.dropped === 'number' ? { dropped: data.dropped } : {}) }
}
async function refresh() {
  if (loading.value) return
  loading.value = true
  error.value = ''
  live.value = null
  logging.value = null
  try {
    const results = await Promise.all([request('/health/live'), request('/health/logging')])
    live.value = results[0]
    logging.value = results[1]
  } catch {
    error.value = 'Unable to retrieve service status.'
  } finally {
    loading.value = false
  }
}
onMounted(refresh)
</script>

<template>
  <main class="mx-auto max-w-3xl px-6 py-10">
    <header class="flex items-center justify-between border-b border-slate-200 pb-5">
      <h1 class="text-xl font-semibold">Netrix</h1>
      <button class="rounded-md border border-slate-300 bg-white px-4 py-2 text-sm disabled:opacity-50" :disabled="loading" @click="refresh">
        {{ loading ? 'Checking…' : 'Refresh' }}
      </button>
    </header>
    <section class="mt-8" aria-labelledby="status-title">
      <h2 id="status-title" class="mb-4 text-base font-semibold">Service status</h2>
      <p v-if="error" role="alert" class="mb-4 text-red-700">{{ error }}</p>
      <div class="grid gap-3 sm:grid-cols-2" aria-live="polite">
        <article class="rounded-lg border border-slate-200 bg-white p-5">
          <h3 class="text-sm text-slate-600">HTTP liveness</h3>
          <p class="mt-2 text-lg font-medium">{{ live?.status ?? 'Unavailable' }}</p>
        </article>
        <article class="rounded-lg border border-slate-200 bg-white p-5">
          <h3 class="text-sm text-slate-600">Logging</h3>
          <p class="mt-2 text-lg font-medium">{{ logging?.status ?? 'Unavailable' }}</p>
          <p v-if="logging?.dropped !== undefined" class="mt-2 text-sm">Dropped events: {{ logging.dropped }}</p>
        </article>
      </div>
      <p class="mt-5 text-sm text-slate-600">Development foundation. Service liveness is not production readiness.</p>
    </section>
  </main>
</template>
