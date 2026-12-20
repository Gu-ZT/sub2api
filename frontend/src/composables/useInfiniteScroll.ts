import { watch, nextTick, onUnmounted, type Ref } from 'vue'

export interface InfiniteScrollTriggerOptions {
  /** Whether more pages are available and automatic loading should be active */
  enabled: Ref<boolean>
  /** Whether any fetch (initial load or append) is currently in flight */
  loading: Ref<boolean>
  /** Current number of loaded items (used to guard auto-fill against empty loops) */
  loadedCount: Ref<number>
  /** Optional explicit scroll container ref (null/undefined means auto-detect or window) */
  rootRef?: Ref<HTMLElement | null | undefined>
  /** IntersectionObserver rootMargin (default '240px 0px') */
  rootMargin?: string
  /** Pixel distance from bottom to trigger next page load (default 240) */
  thresholdPx?: number
  /** Callback invoked when the next page should be loaded */
  onLoadMore: () => void
}

/**
 * Merge an incoming page of rows into an existing list while deduplicating by key.
 * Preserves existing row order and avoids Vue duplicate-key warnings on concurrent inserts.
 */
export function mergePaginatedItems<T>(
  existing: T[],
  incoming: T[],
  getKey?: (item: T) => string | number | undefined | null
): T[] {
  if (!incoming || incoming.length === 0) return existing
  if (!existing || existing.length === 0) return [...incoming]

  const resolveKey = (item: T): string | number | undefined => {
    if (getKey) {
      const k = getKey(item)
      return k === null || k === undefined ? undefined : k
    }
    if (item && typeof item === 'object' && 'id' in (item as Record<string, unknown>)) {
      const id = (item as Record<string, unknown>).id
      if (typeof id === 'string' || typeof id === 'number') {
        return id
      }
    }
    return undefined
  }

  const seen = new Set<string | number>()
  for (const item of existing) {
    const key = resolveKey(item)
    if (key !== undefined) seen.add(key)
  }

  const merged = existing.slice()
  for (const item of incoming) {
    const key = resolveKey(item)
    if (key !== undefined) {
      if (seen.has(key)) continue
      seen.add(key)
    }
    merged.push(item)
  }
  return merged
}

/**
 * Determine whether additional server pages remain to be fetched.
 */
export function hasMorePages(
  page: number,
  pages: number,
  loadedCount: number,
  total: number,
  lastBatchSize?: number
): boolean {
  if (lastBatchSize === 0) return false
  if (total > 0 && loadedCount >= total) return false
  if (pages > 0) return page < pages
  return total > 0 && loadedCount < total
}

/**
 * Walk up ancestors to find the nearest vertically scrollable element.
 * Returns null if the viewport (window) should be used.
 */
export function findScrollContainer(el: HTMLElement | null): HTMLElement | null {
  if (typeof window === 'undefined' || !el) return null
  let current: HTMLElement | null = el.parentElement
  while (current && current !== document.body && current !== document.documentElement) {
    const style = window.getComputedStyle(current)
    const overflowY = style.overflowY
    if (overflowY === 'auto' || overflowY === 'scroll' || overflowY === 'overlay') {
      return current
    }
    current = current.parentElement
  }
  return null
}

/**
 * Attach IntersectionObserver + rAF-throttled scroll fallback to a sentinel element
 * so infinite scrolling works cleanly inside flex containers, modals, and window scroll.
 */
export function useInfiniteScrollTrigger(
  sentinelRef: Ref<HTMLElement | null>,
  options: InfiniteScrollTriggerOptions
) {
  const thresholdPx = options.thresholdPx ?? 240
  const rootMargin = options.rootMargin ?? `${thresholdPx}px 0px`

  let observer: IntersectionObserver | null = null
  let scrollTarget: HTMLElement | Window | null = null
  let rafId: number | null = null
  let lastAutoFillCount = -1

  const canTrigger = () => options.enabled.value && !options.loading.value

  const isSentinelNearBottom = (sentinel: HTMLElement, root: HTMLElement | null): boolean => {
    const sentinelRect = sentinel.getBoundingClientRect()
    if (root) {
      const rootRect = root.getBoundingClientRect()
      if (rootRect.height <= 0) return false
      return sentinelRect.top <= rootRect.bottom + thresholdPx
    }
    const viewportHeight = window.innerHeight || document.documentElement.clientHeight || 0
    if (viewportHeight <= 0) return false
    return sentinelRect.top <= viewportHeight + thresholdPx
  }

  const isScrollContainerNearBottom = (root: HTMLElement | null): boolean => {
    if (root) {
      if (root.clientHeight <= 0) return false
      return root.scrollHeight - root.scrollTop - root.clientHeight <= thresholdPx
    }
    const doc = document.documentElement
    const scrollTop = window.scrollY || doc.scrollTop || 0
    const viewportHeight = window.innerHeight || doc.clientHeight || 0
    if (viewportHeight <= 0) return false
    return doc.scrollHeight - scrollTop - viewportHeight <= thresholdPx
  }

  const maybeLoadMore = (fromAutoFill = false) => {
    if (!canTrigger()) return
    const sentinel = sentinelRef.value
    const root = resolveRoot()
    if (!sentinel) return

    const near = isSentinelNearBottom(sentinel, root) || isScrollContainerNearBottom(root)
    if (!near) return

    if (fromAutoFill) {
      // Prevent repeated auto-fill requests if a response didn't grow the list.
      if (options.loadedCount.value === lastAutoFillCount) return
      lastAutoFillCount = options.loadedCount.value
    }
    options.onLoadMore()
  }

  const resolveRoot = (): HTMLElement | null => {
    if (options.rootRef && options.rootRef.value !== undefined) {
      return options.rootRef.value
    }
    return findScrollContainer(sentinelRef.value)
  }

  const onScroll = () => {
    if (rafId !== null) return
    rafId = window.requestAnimationFrame(() => {
      rafId = null
      maybeLoadMore(false)
    })
  }

  const detach = () => {
    if (observer) {
      observer.disconnect()
      observer = null
    }
    if (scrollTarget) {
      scrollTarget.removeEventListener('scroll', onScroll)
      scrollTarget = null
    }
    if (rafId !== null && typeof window !== 'undefined') {
      window.cancelAnimationFrame(rafId)
      rafId = null
    }
  }

  const attach = () => {
    detach()
    if (typeof window === 'undefined') return
    const sentinel = sentinelRef.value
    if (!sentinel) return

    const root = resolveRoot()

    if (typeof IntersectionObserver !== 'undefined') {
      observer = new IntersectionObserver(
        (entries) => {
          if (entries.some((entry) => entry.isIntersecting)) {
            maybeLoadMore(false)
          }
        },
        { root, rootMargin, threshold: 0 }
      )
      observer.observe(sentinel)
    }

    scrollTarget = root ?? window
    scrollTarget.addEventListener('scroll', onScroll, { passive: true })
  }

  watch(
    [sentinelRef, () => options.rootRef?.value ?? undefined],
    async () => {
      await nextTick()
      attach()
    },
    { immediate: true, flush: 'post' }
  )

  watch(
    [options.loading, options.loadedCount, options.enabled],
    async ([isLoading, count, isEnabled], [wasLoading, prevCount]) => {
      if (count < prevCount || count === 0) {
        // List was reset (filter/search/sort change): allow auto-fill again.
        lastAutoFillCount = -1
      }
      if (!isEnabled || isLoading) return
      await nextTick()
      attach()
      if (wasLoading && !isLoading) {
        maybeLoadMore(true)
      } else if (count > prevCount) {
        maybeLoadMore(true)
      }
    },
    { flush: 'post' }
  )

  onUnmounted(() => {
    detach()
  })

  return {
    detach,
    attach,
    checkNow: () => maybeLoadMore(false)
  }
}
