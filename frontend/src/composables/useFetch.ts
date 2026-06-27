// Small composable to handle loading / error / data state for an async loader.
import { ref, type Ref } from 'vue'

export function useFetch<T>(loader: () => Promise<T>) {
  const data: Ref<T | null> = ref(null) as Ref<T | null>
  const error = ref<string | null>(null)
  const loading = ref(false)

  const load = async () => {
    error.value = null
    const pending = loader()

    // Only show the loading state if the data isn't already available
    // (e.g. served synchronously from the cache). This prevents the
    // "Loading…" flash that made every navigation look like a reload.
    let settled = false
    pending.finally(() => {
      settled = true
    })
    queueMicrotask(() => {
      if (!settled) loading.value = true
    })

    try {
      data.value = await pending
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Something went wrong'
    } finally {
      loading.value = false
    }
  }

  load()

  return { data, error, loading, reload: load }
}
