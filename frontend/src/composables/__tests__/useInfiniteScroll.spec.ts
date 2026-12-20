import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { defineComponent, h, nextTick, ref } from 'vue'
import { mount } from '@vue/test-utils'
import {
  mergePaginatedItems,
  hasMorePages,
  useInfiniteScrollTrigger,
} from '@/composables/useInfiniteScroll'

describe('mergePaginatedItems', () => {
  it('appends new items and deduplicates by id while preserving order', () => {
    const existing = [
      { id: 1, name: 'a' },
      { id: 2, name: 'b' },
    ]
    const incoming = [
      { id: 2, name: 'b-dup' },
      { id: 3, name: 'c' },
    ]
    const merged = mergePaginatedItems(existing, incoming)
    expect(merged).toEqual([
      { id: 1, name: 'a' },
      { id: 2, name: 'b' },
      { id: 3, name: 'c' },
    ])
  })

  it('supports a custom getKey selector', () => {
    const existing = [{ user_id: 10, email: 'a@test.com' }]
    const incoming = [
      { user_id: 10, email: 'a-dup@test.com' },
      { user_id: 20, email: 'b@test.com' },
    ]
    expect(mergePaginatedItems(existing, incoming, (row) => row.user_id)).toEqual([
      { user_id: 10, email: 'a@test.com' },
      { user_id: 20, email: 'b@test.com' },
    ])
  })

  it('returns existing when incoming is empty and copies incoming when existing is empty', () => {
    const existing = [{ id: 1 }]
    expect(mergePaginatedItems(existing, [])).toBe(existing)

    const incoming = [{ id: 2 }]
    const result = mergePaginatedItems([], incoming)
    expect(result).toEqual(incoming)
    expect(result).not.toBe(incoming)
  })
})

describe('hasMorePages', () => {
  it('stops when lastBatchSize is 0', () => {
    expect(hasMorePages(1, 5, 20, 100, 0)).toBe(false)
  })

  it('stops when loadedCount reaches total', () => {
    expect(hasMorePages(2, 5, 100, 100)).toBe(false)
    expect(hasMorePages(2, 5, 105, 100)).toBe(false)
  })

  it('uses pages when pages > 0 and falls back to total otherwise', () => {
    expect(hasMorePages(1, 3, 20, 60)).toBe(true)
    expect(hasMorePages(3, 3, 40, 60)).toBe(false)
    expect(hasMorePages(1, 0, 20, 50)).toBe(true)
    expect(hasMorePages(1, 0, 50, 50)).toBe(false)
    expect(hasMorePages(1, 0, 0, 0)).toBe(false)
  })
})

describe('useInfiniteScrollTrigger', () => {
  let observeMock: ReturnType<typeof vi.fn>
  let disconnectMock: ReturnType<typeof vi.fn>
  let observerCallback: ((entries: Array<{ isIntersecting: boolean }>) => void) | null = null

  beforeEach(() => {
    observeMock = vi.fn()
    disconnectMock = vi.fn()
    observerCallback = null

    class MockIntersectionObserver {
      constructor(cb: (entries: Array<{ isIntersecting: boolean }>) => void) {
        observerCallback = cb
      }
      observe = observeMock
      disconnect = disconnectMock
      unobserve = vi.fn()
    }

    vi.stubGlobal('IntersectionObserver', MockIntersectionObserver)
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('triggers onLoadMore when IntersectionObserver reports intersecting', async () => {
    const onLoadMore = vi.fn()
    const enabled = ref(true)
    const loading = ref(false)
    const loadedCount = ref(10)

    const Comp = defineComponent({
      setup() {
        const sentinelRef = ref<HTMLElement | null>(null)
        const rootRef = ref<HTMLElement | null>(null)
        useInfiniteScrollTrigger(sentinelRef, {
          enabled,
          loading,
          loadedCount,
          rootRef,
          onLoadMore,
        })
        return () =>
          h('div', { ref: rootRef }, [h('div', { ref: sentinelRef, 'data-test': 'sentinel' })])
      },
    })

    const wrapper = mount(Comp)
    await nextTick()
    const rootEl = wrapper.element as HTMLElement
    const sentinelEl = wrapper.get('[data-test="sentinel"]').element as HTMLElement
    vi.spyOn(rootEl, 'getBoundingClientRect').mockReturnValue({
      top: 0,
      bottom: 500,
      height: 500,
      left: 0,
      right: 500,
      width: 500,
      x: 0,
      y: 0,
      toJSON: () => ({}),
    })
    vi.spyOn(sentinelEl, 'getBoundingClientRect').mockReturnValue({
      top: 480,
      bottom: 520,
      height: 40,
      left: 0,
      right: 500,
      width: 500,
      x: 0,
      y: 480,
      toJSON: () => ({}),
    })

    expect(observeMock).toHaveBeenCalledWith(sentinelEl)
    observerCallback?.([{ isIntersecting: true }])
    expect(onLoadMore).toHaveBeenCalledTimes(1)

    // Should not fire while loading
    loading.value = true
    observerCallback?.([{ isIntersecting: true }])
    expect(onLoadMore).toHaveBeenCalledTimes(1)

    wrapper.unmount()
    expect(disconnectMock).toHaveBeenCalled()
  })

  it('guards auto-fill so repeated non-growing responses do not loop forever', async () => {
    const onLoadMore = vi.fn()
    const enabled = ref(true)
    const loading = ref(false)
    const loadedCount = ref(5)

    const Comp = defineComponent({
      setup() {
        const sentinelRef = ref<HTMLElement | null>(null)
        const rootRef = ref<HTMLElement | null>(null)
        useInfiniteScrollTrigger(sentinelRef, {
          enabled,
          loading,
          loadedCount,
          rootRef,
          onLoadMore,
        })
        return () =>
          h('div', { ref: rootRef }, [h('div', { ref: sentinelRef, 'data-test': 'sentinel' })])
      },
    })

    const wrapper = mount(Comp)
    await nextTick()
    const rootEl = wrapper.element as HTMLElement
    const sentinelEl = wrapper.get('[data-test="sentinel"]').element as HTMLElement
    vi.spyOn(rootEl, 'getBoundingClientRect').mockReturnValue({
      top: 0,
      bottom: 600,
      height: 600,
      left: 0,
      right: 500,
      width: 500,
      x: 0,
      y: 0,
      toJSON: () => ({}),
    })
    vi.spyOn(sentinelEl, 'getBoundingClientRect').mockReturnValue({
      top: 200,
      bottom: 240,
      height: 40,
      left: 0,
      right: 500,
      width: 500,
      x: 0,
      y: 200,
      toJSON: () => ({}),
    })

    // First loading -> idle cycle triggers auto-fill once for loadedCount=5
    loading.value = true
    await nextTick()
    loading.value = false
    await nextTick()
    await nextTick()
    expect(onLoadMore).toHaveBeenCalledTimes(1)

    // Second loading -> idle cycle with unchanged loadedCount=5 must NOT loop
    loading.value = true
    await nextTick()
    loading.value = false
    await nextTick()
    await nextTick()
    expect(onLoadMore).toHaveBeenCalledTimes(1)

    // Resetting list to 0 clears the guard
    loadedCount.value = 0
    await nextTick()
    loadedCount.value = 5
    await nextTick()
    await nextTick()
    expect(onLoadMore).toHaveBeenCalledTimes(2)

    wrapper.unmount()
  })
})
