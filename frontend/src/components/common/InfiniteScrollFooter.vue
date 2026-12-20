<template>
  <div
    v-if="!loading && loadedCount > 0"
    ref="sentinelRef"
    class="flex items-center justify-center gap-2 border-t border-gray-100 px-4 py-3 text-xs text-gray-500 dark:border-dark-700/70 dark:text-dark-400"
    data-test="infinite-scroll-footer"
  >
    <template v-if="loadingMore">
      <svg class="h-3.5 w-3.5 animate-spin text-primary-500" fill="none" viewBox="0 0 24 24" aria-hidden="true">
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
        <path
          class="opacity-75"
          fill="currentColor"
          d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
        />
      </svg>
      <span>{{ t('pagination.loadingMore') }}</span>
    </template>

    <template v-else-if="hasMore">
      <span>{{ t('pagination.loadedOfTotal', { loaded: loadedCount, total: displayTotal }) }}</span>
      <button
        type="button"
        class="rounded px-2 py-0.5 font-medium text-primary-600 transition-colors hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20"
        data-test="infinite-load-more"
        @click="emit('loadMore')"
      >
        {{ t('pagination.loadMore') }}
      </button>
    </template>

    <span v-else data-test="infinite-all-loaded">
      {{ t('pagination.allLoaded', { total: displayTotal }) }}
    </span>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useInfiniteScrollTrigger } from '@/composables/useInfiniteScroll'

interface Props {
  loading?: boolean
  loadingMore?: boolean
  hasMore?: boolean
  loadedCount: number
  total?: number
  scrollRoot?: HTMLElement | null
}

const props = withDefaults(defineProps<Props>(), {
  loading: false,
  loadingMore: false,
  hasMore: false,
  total: undefined,
  scrollRoot: undefined
})

const emit = defineEmits<{
  loadMore: []
}>()

const { t } = useI18n()
const sentinelRef = ref<HTMLElement | null>(null)

const displayTotal = computed(() =>
  props.total !== undefined && props.total > 0 ? Math.max(props.total, props.loadedCount) : props.loadedCount
)
const triggerEnabled = computed(() => props.hasMore && !props.loading && props.loadedCount > 0)
const anyLoading = computed(() => props.loading || props.loadingMore)

useInfiniteScrollTrigger(sentinelRef, {
  enabled: triggerEnabled,
  loading: anyLoading,
  loadedCount: toRef(props, 'loadedCount'),
  rootRef: toRef(props, 'scrollRoot'),
  onLoadMore: () => emit('loadMore')
})
</script>
