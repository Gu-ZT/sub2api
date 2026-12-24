import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { defineComponent, h, nextTick, ref } from 'vue'
import { mount } from '@vue/test-utils'
import {
  mergePaginatedItems,
  hasMorePages,
  isElementVerticallyScrollable,
  useInfiniteScrollTrigger,
} from '@/composables/useInfiniteScroll'

function makeRect(top: number, bottom: number, width = 500, height = bottom - top): DOMRect {
  return {
    top,
    bottom,
    height,
    left: 0,
    right: width,
    width,
    x: 0,
    y: top,
    toJSON: () => ({}),
  } as DOMRect
}

function makeVerticallyScrollable(el: HTMLElement, clientHeight = 500, scrollHeight = 1200) {
  el.style.overflowY = 'auto'
  Object.defineProperty(el, 'clientHeight', { value: clientHeight, configurable: true })
  Object.defineProperty(el, 'scrollHeight', { value: scrollHeight, configurable: true })
}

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

describe('isElementVerticallyScrollable', () => {
  it('returns true only when overflowY allows scrolling and scrollHeight exceeds clientHeight', () => {
    const el = document.createElement('div')
    document.body.appendChild(el)

    el.style.overflowY = 'auto'
    Object.defineProperty(el, 'clientHeight', { value: 600, configurable: true })
    Object.defineProperty(el, 'scrollHeight', { value: 600, configurable: true })
    expect(isElementVerticallyScrollable(el)).toBe(false)

    Object.defineProperty(el, 'scrollHeight', { value: 1200, configurable: true })
    expect(isElementVerticallyScrollable(el)).toBe(true)

    el.style.overflowY = 'visible'
    expect(isElementVerticallyScrollable(el)).toBe(false)

    el.remove()
  })
})

describe('useInfiniteScrollTrigger', () => {
  let observeMock: ReturnType<typeof vi.fn>
  let disconnectMock: ReturnType<typeof vi.fn>
  let observerConstructorCalls: Array<{ root: Element | Document | null | undefined }>
  let observerCallback: ((entries: Array<{ isIntersecting: boolean }>) => void) | null = null
  let originalInnerHeight: number
  let originalRAF: typeof window.requestAnimationFrame
  let originalCAF: typeof window.cancelAnimationFrame

  beforeEach(() => {
    observeMock = vi.fn()
    disconnectMock = vi.fn()
    observerConstructorCalls = []
    observerCallback = null
    originalInnerHeight = window.innerHeight
    originalRAF = window.requestAnimationFrame
    originalCAF = window.cancelAnimationFrame

    Object.defineProperty(window, 'innerHeight', { value: 900, configurable: true })
    window.requestAnimationFrame = (cb: FrameRequestCallback) => {
      cb(0)
      return 1
    }
    window.cancelAnimationFrame = vi.fn()

    class MockIntersectionObserver {
      constructor(
        cb: (entries: Array<{ isIntersecting: boolean }>) => void,
        opts?: IntersectionObserverInit
      ) {
        observerCallback = cb
        observerConstructorCalls.push({ root: opts?.root })
      }
      observe = observeMock
      disconnect = disconnectMock
      unobserve = vi.fn()
    }

    vi.stubGlobal('IntersectionObserver', MockIntersectionObserver)
  })

  afterEach(() => {
    Object.defineProperty(window, 'innerHeight', { value: originalInnerHeight, configurable: true })
    window.requestAnimationFrame = originalRAF
    window.cancelAnimationFrame = originalCAF
    vi.unstubAllGlobals()
  })

  it('triggers onLoadMore when IntersectionObserver reports intersecting inside a scrollable root', async () => {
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
    const rootEl = wrapper.element as HTMLElement
    const sentinelEl = wrapper.get('[data-test="sentinel"]').element as HTMLElement
    makeVerticallyScrollable(rootEl, 500, 1200)
    vi.spyOn(rootEl, 'getBoundingClientRect').mockReturnValue(makeRect(0, 500))
    vi.spyOn(sentinelEl, 'getBoundingClientRect').mockReturnValue(makeRect(480, 520))

    // Wait for watch flush after layout properties are attached.
    loadedCount.value = 11
    await nextTick()
    await nextTick()
    expect(observerConstructorCalls.at(-1)?.root).toBe(rootEl)
    expect(observeMock).toHaveBeenCalledWith(sentinelEl)

    // Consume initial IO attach callback (browser delivers initial state after observe)
    observerCallback?.([{ isIntersecting: false }])
    onLoadMore.mockClear()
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
    const rootEl = wrapper.element as HTMLElement
    const sentinelEl = wrapper.get('[data-test="sentinel"]').element as HTMLElement
    makeVerticallyScrollable(rootEl, 600, 1200)
    vi.spyOn(rootEl, 'getBoundingClientRect').mockReturnValue(makeRect(0, 600))
    vi.spyOn(sentinelEl, 'getBoundingClientRect').mockReturnValue(makeRect(200, 240))
    await nextTick()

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

  it('falls back to window scroll when explicit rootRef is unbounded (UsageView scenario)', async () => {
    const onLoadMore = vi.fn()
    const enabled = ref(true)
    const loading = ref(false)
    const loadedCount = ref(20)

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
    const rootEl = wrapper.element as HTMLElement
    const sentinelEl = wrapper.get('[data-test="sentinel"]').element as HTMLElement
    // Unbounded wrapper: overflowY=auto but clientHeight === scrollHeight
    rootEl.style.overflowY = 'auto'
    Object.defineProperty(rootEl, 'clientHeight', { value: 1400, configurable: true })
    Object.defineProperty(rootEl, 'scrollHeight', { value: 1400, configurable: true })
    vi.spyOn(rootEl, 'getBoundingClientRect').mockReturnValue(makeRect(0, 1400))
    const sentinelRectSpy = vi.spyOn(sentinelEl, 'getBoundingClientRect').mockReturnValue(makeRect(2000, 2040))

    await nextTick()
    await nextTick()
    expect(observerConstructorCalls.at(-1)?.root).toBeNull()

    // Finishing initial load must NOT trigger onLoadMore while sentinel is far below viewport
    loading.value = true
    await nextTick()
    loading.value = false
    await nextTick()
    await nextTick()
    expect(onLoadMore).not.toHaveBeenCalled()

    // Even if IO reports intersecting on initial attach, geometry check blocks premature load
    observerCallback?.([{ isIntersecting: true }])
    expect(onLoadMore).not.toHaveBeenCalled()

    // User scrolls down so sentinel enters viewport threshold
    sentinelRectSpy.mockReturnValue(makeRect(850, 890))
    window.dispatchEvent(new Event('scroll'))
    expect(onLoadMore).toHaveBeenCalledTimes(1)

    wrapper.unmount()
  })

  it('ignores hidden sentinel with zero bounding rect (v-show="false" tab)', async () => {
    const onLoadMore = vi.fn()
    const enabled = ref(true)
    const loading = ref(false)
    const loadedCount = ref(10)

    const Comp = defineComponent({
      setup() {
        const sentinelRef = ref<HTMLElement | null>(null)
        useInfiniteScrollTrigger(sentinelRef, {
          enabled,
          loading,
          loadedCount,
          onLoadMore,
        })
        return () => h('div', { ref: sentinelRef, 'data-test': 'sentinel' })
      },
    })

    const wrapper = mount(Comp)
    const sentinelEl = wrapper.get('[data-test="sentinel"]').element as HTMLElement
    vi.spyOn(sentinelEl, 'getBoundingClientRect').mockReturnValue(makeRect(0, 0, 0, 0))
    await nextTick()

    loading.value = true
    await nextTick()
    loading.value = false
    await nextTick()
    await nextTick()
    observerCallback?.([{ isIntersecting: true }])
    window.dispatchEvent(new Event('scroll'))

    expect(onLoadMore).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('caps consecutive auto-fills until user scrolls and avoids recreating IO on each batch', async () => {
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
    const rootEl = wrapper.element as HTMLElement
    const sentinelEl = wrapper.get('[data-test="sentinel"]').element as HTMLElement
    makeVerticallyScrollable(rootEl, 600, 1200)
    vi.spyOn(rootEl, 'getBoundingClientRect').mockReturnValue(makeRect(0, 600))
    vi.spyOn(sentinelEl, 'getBoundingClientRect').mockReturnValue(makeRect(200, 240))
    await nextTick()
    await nextTick()

    const ioCountBeforeBatches = observerConstructorCalls.length

    // Growing loadedCount 4 times in a row should auto-fill at most MAX_CONSECUTIVE_AUTO_FILLS (2) times
    loadedCount.value = 20
    await nextTick()
    await nextTick()
    loadedCount.value = 30
    await nextTick()
    await nextTick()
    loadedCount.value = 40
    await nextTick()
    await nextTick()
    loadedCount.value = 50
    await nextTick()
    await nextTick()

    expect(onLoadMore).toHaveBeenCalledTimes(2)
    // IO should NOT be recreated just because loadedCount grew with the same root & sentinel
    expect(observerConstructorCalls.length).toBe(ioCountBeforeBatches)

    // Real scroll resets the auto-fill budget
    rootEl.dispatchEvent(new Event('scroll'))
    expect(onLoadMore).toHaveBeenCalledTimes(3)

    wrapper.unmount()
  })
})
