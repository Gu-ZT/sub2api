import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import InfiniteScrollFooter from '@/components/common/InfiniteScrollFooter.vue'
import DataTable from '@/components/common/DataTable.vue'

vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

describe('InfiniteScrollFooter', () => {
  it('hides when loading initial page or when no rows are loaded', () => {
    const empty = mount(InfiniteScrollFooter, {
      props: { loading: false, loadedCount: 0, hasMore: true, total: 10 },
    })
    expect(empty.find('[data-test="infinite-scroll-footer"]').exists()).toBe(false)

    const initialLoading = mount(InfiniteScrollFooter, {
      props: { loading: true, loadedCount: 5, hasMore: true, total: 10 },
    })
    expect(initialLoading.find('[data-test="infinite-scroll-footer"]').exists()).toBe(false)
  })

  it('shows load-more button when hasMore is true and emits loadMore on click', async () => {
    const wrapper = mount(InfiniteScrollFooter, {
      props: { loading: false, loadingMore: false, hasMore: true, loadedCount: 20, total: 50 },
    })
    const btn = wrapper.get('[data-test="infinite-load-more"]')
    await btn.trigger('click')
    expect(wrapper.emitted('loadMore')).toHaveLength(1)
  })

  it('shows loading spinner when loadingMore is true', () => {
    const wrapper = mount(InfiniteScrollFooter, {
      props: { loading: false, loadingMore: true, hasMore: true, loadedCount: 20, total: 50 },
    })
    expect(wrapper.text()).toContain('pagination.loadingMore')
    expect(wrapper.find('[data-test="infinite-load-more"]').exists()).toBe(false)
  })

  it('shows all-loaded state when hasMore is false', () => {
    const wrapper = mount(InfiniteScrollFooter, {
      props: { loading: false, loadingMore: false, hasMore: false, loadedCount: 20, total: 20 },
    })
    expect(wrapper.find('[data-test="infinite-all-loaded"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('pagination.allLoaded')
  })
})

describe('DataTable infinite scroll integration', () => {
  const columns = [{ key: 'name', label: 'Name' }]
  const rows = [
    { id: 1, name: 'Row 1' },
    { id: 2, name: 'Row 2' },
  ]

  it('does not render InfiniteScrollFooter when infinite scroll props are omitted', () => {
    const wrapper = mount(DataTable, {
      props: { columns, data: rows, rowKey: 'id' },
    })
    expect(wrapper.find('[data-test="infinite-scroll-footer"]').exists()).toBe(false)
  })

  it('renders InfiniteScrollFooter and forwards loadMore event when hasMore is provided', async () => {
    const wrapper = mount(DataTable, {
      props: { columns, data: rows, rowKey: 'id', hasMore: true, loadingMore: false, total: 10 },
    })
    const btn = wrapper.get('[data-test="infinite-load-more"]')
    await btn.trigger('click')
    expect(wrapper.emitted('loadMore')).toHaveLength(1)
  })
})
