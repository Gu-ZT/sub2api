import { computed, ref, reactive, onUnmounted, toRaw, type Ref } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import type { BasePaginationResponse, FetchOptions } from '@/types'
import { getPersistedPageSize, setPersistedPageSize } from './usePersistedPageSize'
import { hasMorePages, mergePaginatedItems } from './useInfiniteScroll'

interface PaginationState {
  page: number
  page_size: number
  total: number
  pages: number
}

interface TableLoaderOptions<T, P> {
  fetchFn: (page: number, pageSize: number, params: P, options?: FetchOptions) => Promise<BasePaginationResponse<T>>
  initialParams?: P
  pageSize?: number
  debounceMs?: number
  getItemKey?: (item: T) => string | number | undefined | null
}

/**
 * 通用表格数据加载 Composable
 * 统一处理无限滚动懒加载（及兼容分页）、筛选、搜索防抖和请求取消
 */
export function useTableLoader<T, P extends Record<string, any>>(options: TableLoaderOptions<T, P>) {
  const { fetchFn, initialParams, pageSize, debounceMs = 300, getItemKey } = options

  const items = ref<T[]>([]) as Ref<T[]>
  const loading = ref(false)
  const loadingMore = ref(false)
  const noMoreFromEmptyBatch = ref(false)
  const params = reactive<P>({ ...(initialParams || {}) } as P)
  const pagination = reactive<PaginationState>({
    page: 1,
    page_size: pageSize ?? getPersistedPageSize(),
    total: 0,
    pages: 0
  })

  const hasMore = computed(() =>
    !noMoreFromEmptyBatch.value
    && hasMorePages(pagination.page, pagination.pages, items.value.length, pagination.total)
  )

  let abortController: AbortController | null = null

  const isAbortError = (error: any) => {
    return error?.name === 'AbortError' || error?.code === 'ERR_CANCELED' || error?.name === 'CanceledError'
  }

  const load = async (loadOptions?: { append?: boolean }) => {
    const append = loadOptions?.append === true
    if (append && (loading.value || loadingMore.value || !hasMore.value)) {
      return
    }

    if (!append) {
      if (abortController) {
        abortController.abort()
      }
      loadingMore.value = false
      noMoreFromEmptyBatch.value = false
    }

    const currentController = new AbortController()
    abortController = currentController
    const targetPage = append ? pagination.page + 1 : pagination.page

    if (append) {
      loadingMore.value = true
    } else {
      loading.value = true
    }

    try {
      const response = await fetchFn(
        targetPage,
        pagination.page_size,
        toRaw(params) as P,
        { signal: currentController.signal }
      )

      if (abortController !== currentController || currentController.signal.aborted) {
        return
      }

      const incoming = response.items || []
      if (append) {
        if (incoming.length === 0) {
          noMoreFromEmptyBatch.value = true
        } else {
          items.value = mergePaginatedItems(items.value, incoming, getItemKey)
          pagination.page = targetPage
        }
      } else {
        items.value = incoming
      }
      pagination.total = response.total || 0
      pagination.pages = response.pages || 0
    } catch (error) {
      if (!isAbortError(error)) {
        console.error('Table load error:', error)
        throw error
      }
    } finally {
      if (abortController === currentController) {
        loading.value = false
        loadingMore.value = false
      }
    }
  }

  const loadMore = () => load({ append: true })

  const reload = () => {
    pagination.page = 1
    noMoreFromEmptyBatch.value = false
    return load({ append: false })
  }

  const debouncedReload = useDebounceFn(reload, debounceMs)

  const handlePageChange = (page: number) => {
    // 确保页码在有效范围内
    const validPage = Math.max(1, Math.min(page, pagination.pages || 1))
    pagination.page = validPage
    load()
  }

  const handlePageSizeChange = (size: number) => {
    pagination.page_size = size
    pagination.page = 1
    noMoreFromEmptyBatch.value = false
    setPersistedPageSize(size)
    load()
  }

  onUnmounted(() => {
    abortController?.abort()
  })

  return {
    items,
    loading,
    loadingMore,
    hasMore,
    params,
    pagination,
    load,
    loadMore,
    reload,
    debouncedReload,
    handlePageChange,
    handlePageSizeChange
  }
}
