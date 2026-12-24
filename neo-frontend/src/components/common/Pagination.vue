<template>
  <div
    class="flex items-center justify-between border-t border-gray-200/80 bg-[var(--dsh-surface,#fff)] px-4 py-3 dark:border-dark-700/80 sm:px-6"
  >
    <!-- Mobile pagination -->
    <div class="flex flex-1 items-center justify-between sm:hidden">
      <Button
        variant="secondary"
        size="sm"
        :disabled="page <= 1"
        @click="goToPage(page - 1)"
      >
        {{ t('pagination.previous') }}
      </Button>
      <span class="text-sm text-gray-700 dark:text-gray-300">
        {{
          totalIsLowerBound
            ? t('pagination.pageOfAtLeast', { page, total: totalPages })
            : t('pagination.pageOf', { page, total: totalPages })
        }}
      </span>
      <Button
        variant="secondary"
        size="sm"
        :disabled="page >= totalPages"
        @click="goToPage(page + 1)"
      >
        {{ t('pagination.next') }}
      </Button>
    </div>

    <!-- Desktop pagination -->
    <div class="hidden sm:flex sm:flex-1 sm:items-center sm:justify-between sm:gap-4">
      <div class="flex flex-wrap items-center gap-4">
        <p class="text-sm text-gray-600 dark:text-gray-300">
          {{ t('pagination.showing') }}
          <span class="font-medium text-gray-900 dark:text-white">{{ fromItem }}</span>
          {{ t('pagination.to') }}
          <span class="font-medium text-gray-900 dark:text-white">{{ toItem }}</span>
          {{ totalIsLowerBound ? t('pagination.ofAtLeast') : t('pagination.of') }}
          <span class="font-medium text-gray-900 dark:text-white">{{ total }}</span>
          {{ t('pagination.results') }}
        </p>

        <div v-if="showPageSizeSelector" class="flex items-center gap-2">
          <span class="text-sm text-gray-600 dark:text-gray-300">{{ t('pagination.perPage') }}:</span>
          <div class="page-size-select w-20">
            <Select
              :model-value="pageSize"
              :options="pageSizeSelectOptions"
              @update:model-value="handlePageSizeChange"
            />
          </div>
        </div>

        <div v-if="showJump" class="flex items-center gap-2">
          <span class="text-sm text-gray-600 dark:text-gray-300">{{ t('pagination.jumpTo') }}</span>
          <input
            v-model="jumpPage"
            type="number"
            min="1"
            :max="totalPages"
            class="input w-20 text-sm"
            :placeholder="t('pagination.jumpPlaceholder')"
            @keyup.enter="submitJump"
          />
          <Button variant="ghost" size="sm" @click="submitJump">
            {{ t('pagination.jumpAction') }}
          </Button>
        </div>
      </div>

      <DshPagination
        :total="Math.max(total, 0)"
        :current="page"
        :page-size="pageSize"
        :show-total="false"
        :show-page-size="false"
        :show-jumper="false"
        @change="goToPage"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Button, Pagination as DshPagination } from '@dsh-plugin/dsh-ui-components-vue'
import Select from './Select.vue'
import { getConfiguredTablePageSizeOptions, normalizeTablePageSize } from '@/utils/tablePreferences'
import { setPersistedPageSize } from '@/composables/usePersistedPageSize'

const { t } = useI18n()

interface Props {
  total: number
  totalIsLowerBound?: boolean
  page: number
  pageSize: number
  pageSizeOptions?: number[]
  showPageSizeSelector?: boolean
  showJump?: boolean
}

interface Emits {
  (e: 'update:page', page: number): void
  (e: 'update:pageSize', pageSize: number): void
}

const props = withDefaults(defineProps<Props>(), {
  totalIsLowerBound: false,
  pageSizeOptions: () => getConfiguredTablePageSizeOptions(),
  showPageSizeSelector: true,
  showJump: false
})

const emit = defineEmits<Emits>()

const totalPages = computed(() => Math.max(1, Math.ceil(props.total / props.pageSize)))

const fromItem = computed(() => {
  if (props.total === 0) return 0
  return (props.page - 1) * props.pageSize + 1
})

const toItem = computed(() => {
  const to = props.page * props.pageSize
  return to > props.total ? props.total : to
})

const pageSizeSelectOptions = computed(() => {
  const options = Array.from(
    new Set([
      ...getConfiguredTablePageSizeOptions(),
      normalizeTablePageSize(props.pageSize)
    ])
  ).sort((a, b) => a - b)

  return options.map((size) => ({
    value: size,
    label: String(size)
  }))
})

const jumpPage = ref('')

const goToPage = (newPage: number) => {
  if (newPage >= 1 && newPage <= totalPages.value && newPage !== props.page) {
    emit('update:page', newPage)
  }
}

const handlePageSizeChange = (value: string | number | boolean | null) => {
  if (value === null || typeof value === 'boolean') return
  const newPageSize = normalizeTablePageSize(typeof value === 'string' ? parseInt(value, 10) : value)
  setPersistedPageSize(newPageSize)
  emit('update:pageSize', newPageSize)
}

const submitJump = () => {
  const value = String(jumpPage.value).trim()
  if (!value) return
  const pageNum = Number.parseInt(value, 10)
  if (Number.isNaN(pageNum)) return
  const nextPage = Math.min(Math.max(pageNum, 1), totalPages.value)
  jumpPage.value = ''
  goToPage(nextPage)
}
</script>

<style scoped>
.page-size-select :deep(.select-trigger) {
  @apply px-3 py-1.5 text-sm;
}
</style>
