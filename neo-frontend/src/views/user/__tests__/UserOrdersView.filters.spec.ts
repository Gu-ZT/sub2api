import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import UserOrdersView from '../UserOrdersView.vue'
import Select from '@/components/common/Select.vue'

const api = vi.hoisted(() => ({ getMyOrders: vi.fn(), getRefundEligibleProviders: vi.fn() }))
vi.mock('@/api/payment', () => ({ paymentAPI: api }))
vi.mock('@/stores', () => ({ useAppStore: () => ({ showError: vi.fn() }) }))
vi.mock('vue-router', () => ({ useRouter: () => ({ push: vi.fn() }) }))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key })
}))
enableAutoUnmount(afterEach)

const OrderTableStub = {
  name: 'OrderTable',
  props: ['orders', 'loading', 'loadingMore', 'hasMore', 'total'],
  emits: ['load-more'],
  template: '<button data-test="load-more" @click="$emit(\'load-more\')">more</button>'
}

beforeEach(() => {
  vi.clearAllMocks()
  api.getMyOrders.mockImplementation(async ({ page }: { page: number }) => ({
    data: { items: [{ id: page }], total: 100 }
  }))
  api.getRefundEligibleProviders.mockResolvedValue({ data: { provider_instance_ids: [] } })
})

async function openOrders() {
  const wrapper = mount(UserOrdersView, {
    global: { stubs: {
      AppLayout: { template: '<div><slot /></div>' },
      OrderTable: OrderTableStub, BaseDialog: true, Icon: true, teleport: true
    } }
  })
  await flushPromises()
  await wrapper.get('[data-test="load-more"]').trigger('click')
  await flushPromises()
  return wrapper
}

describe('order status filtering', () => {
  it('loads the first page with the selected status', async () => {
    const wrapper = await openOrders()
    expect(api.getMyOrders).toHaveBeenLastCalledWith({ page: 2, page_size: 20, status: undefined })
    const select = wrapper.getComponent(Select)
    await select.get('button').trigger('click')
    await select.findAll('[role="option"]').find(option => option.text() === 'payment.status.pending')!.trigger('click')
    await flushPromises()
    expect(api.getMyOrders).toHaveBeenLastCalledWith({ page: 1, page_size: 20, status: 'PENDING' })
    expect(api.getMyOrders).toHaveBeenCalledTimes(3)
  })

  it('reloads from the first page on manual refresh', async () => {
    const wrapper = await openOrders()
    await wrapper.get('[title="common.refresh"]').trigger('click')
    await flushPromises()
    expect(api.getMyOrders).toHaveBeenLastCalledWith({ page: 1, page_size: 20, status: undefined })
  })
})
