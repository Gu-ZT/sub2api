<template>
  <AppLayout>
    <div class="space-y-6">
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 class="text-2xl font-bold text-gray-900 dark:text-white">{{ t('activity.title') }}</h1>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ t('activity.subtitle') }}</p>
        </div>
        <button
          type="button"
          class="btn btn-secondary"
          :disabled="loading"
          @click="loadActivities"
        >
          <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
        </button>
      </div>

      <!-- 筛选栏 -->
      <div class="flex flex-wrap items-center gap-3">
        <div class="w-40">
          <Select v-model="phaseFilter" :options="phaseFilterOptions" :searchable="false" />
        </div>
        <div class="w-40">
          <Select v-model="typeFilter" :options="typeFilterOptions" :searchable="false" />
        </div>
      </div>

      <!-- 加载状态 -->
      <div v-if="loading" class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        <div
          v-for="i in 3"
          :key="i"
          class="card h-52 animate-pulse p-5"
        >
          <div class="h-5 w-24 rounded bg-gray-200 dark:bg-dark-700"></div>
          <div class="mt-4 h-6 w-3/4 rounded bg-gray-200 dark:bg-dark-700"></div>
          <div class="mt-3 h-4 w-full rounded bg-gray-200 dark:bg-dark-700"></div>
          <div class="mt-8 h-2.5 w-full rounded bg-gray-200 dark:bg-dark-700"></div>
        </div>
      </div>

      <!-- 空状态 -->
      <div v-else-if="filteredActivities.length === 0" class="card py-16">
        <EmptyState
          :title="t('activity.empty.title')"
          :description="t('activity.empty.description')"
        />
      </div>

      <!-- 活动卡片网格 -->
      <div v-else class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        <button
          v-for="item in filteredActivities"
          :key="item.id"
          type="button"
          class="card group flex flex-col justify-between p-5 text-left transition-all duration-200 hover:-translate-y-0.5 hover:border-primary-400 hover:shadow-md dark:hover:border-primary-500"
          @click="openDetail(item)"
        >
          <div class="w-full space-y-3">
            <div class="flex items-center justify-between gap-2">
              <span :class="['badge', typeBadgeClass(item.type)]">
                {{ t(`activity.types.${item.type}`) }}
              </span>
              <span :class="['badge', phaseBadgeClass(getPhase(item))]">
                {{ t(`activity.phase.${getPhase(item)}`) }}
              </span>
            </div>

            <div>
              <h2 class="line-clamp-1 text-lg font-semibold text-gray-900 group-hover:text-primary-600 dark:text-white dark:group-hover:text-primary-400">
                {{ item.name }}
              </h2>
              <p v-if="item.description" class="mt-1.5 line-clamp-2 text-sm text-gray-600 dark:text-gray-400">
                {{ item.description }}
              </p>
            </div>

            <div class="flex flex-wrap items-center gap-2 text-xs text-gray-500 dark:text-gray-400">
              <span class="rounded-md bg-gray-100 px-2 py-0.5 font-medium text-gray-700 dark:bg-dark-700 dark:text-gray-200">
                {{ cardHighlight(item) }}
              </span>
              <span
                v-for="g in item.groups.slice(0, 2)"
                :key="g.id"
                class="inline-flex items-center gap-1 rounded-md border border-gray-200 px-2 py-0.5 dark:border-dark-600"
              >
                <PlatformIcon :platform="g.platform" size="xs" />
                <span>{{ g.name }}</span>
              </span>
              <span v-if="item.groups.length > 2" class="text-xs text-gray-400">
                +{{ item.groups.length - 2 }}
              </span>
            </div>
          </div>

          <!-- 时间进度条 -->
          <div class="mt-5 w-full space-y-1.5">
            <div class="flex items-center justify-between text-xs text-gray-500 dark:text-gray-400">
              <span>{{ formatTimeHint(item) }}</span>
              <span>{{ getProgress(item) }}%</span>
            </div>
            <div class="h-2 w-full overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
              <div
                class="h-full rounded-full transition-all duration-300"
                :class="progressBarClass(getPhase(item))"
                :style="{ width: `${getProgress(item)}%` }"
              ></div>
            </div>
            <div class="flex items-center justify-between text-[11px] text-gray-400 dark:text-gray-500">
              <span>{{ formatDateTime(item.starts_at) }}</span>
              <span>{{ formatDateTime(item.ends_at) }}</span>
            </div>
          </div>
        </button>
      </div>
    </div>

    <!-- 活动详情弹窗 -->
    <BaseDialog
      :show="detailVisible"
      :title="activeDetail?.name || t('activity.title')"
      width="normal"
      :close-on-click-outside="true"
      @close="closeDetail"
    >
      <div v-if="detailLoading" class="flex justify-center py-12">
        <LoadingSpinner />
      </div>
      <div v-else-if="activeDetail" class="space-y-5">
        <div class="flex flex-wrap items-center gap-2">
          <span :class="['badge', typeBadgeClass(activeDetail.type)]">
            {{ t(`activity.types.${activeDetail.type}`) }}
          </span>
          <span :class="['badge', phaseBadgeClass(getPhase(activeDetail))]">
            {{ t(`activity.phase.${getPhase(activeDetail)}`) }}
          </span>
        </div>

        <p v-if="activeDetail.description" class="whitespace-pre-line text-sm leading-6 text-gray-700 dark:text-gray-300">
          {{ activeDetail.description }}
        </p>

        <!-- 时间进度 -->
        <div class="rounded-xl border border-gray-200 p-4 dark:border-dark-600">
          <div class="mb-2 flex items-center justify-between text-xs font-medium text-gray-600 dark:text-gray-300">
            <span>{{ formatTimeHint(activeDetail) }}</span>
            <span>{{ t('activity.time.progress', { percent: getProgress(activeDetail) }) }}</span>
          </div>
          <div class="h-2.5 w-full overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
            <div
              class="h-full rounded-full transition-all"
              :class="progressBarClass(getPhase(activeDetail))"
              :style="{ width: `${getProgress(activeDetail)}%` }"
            ></div>
          </div>
          <div class="mt-2 flex items-center justify-between text-xs text-gray-400 dark:text-gray-500">
            <span>{{ formatDateTime(activeDetail.starts_at) }}</span>
            <span>{{ formatDateTime(activeDetail.ends_at) }}</span>
          </div>
        </div>

        <!-- 参与分组 -->
        <div>
          <h3 class="mb-2 text-sm font-semibold text-gray-900 dark:text-white">
            {{ t('activity.detail.groups') }}
          </h3>
          <div class="flex flex-wrap gap-2">
            <div
              v-for="g in activeDetail.groups"
              :key="g.id"
              class="inline-flex items-center gap-1.5 rounded-lg border border-gray-200 bg-gray-50 px-2.5 py-1 text-sm text-gray-700 dark:border-dark-600 dark:bg-dark-700 dark:text-gray-200"
            >
              <PlatformIcon :platform="g.platform" size="xs" />
              <span>{{ g.name }}</span>
              <span
                v-if="activeDetail.type === 'flash_discount' && g.multiplier"
                class="rounded bg-primary-100 px-1.5 py-0.5 text-xs font-semibold text-primary-700 dark:bg-primary-900/40 dark:text-primary-300"
              >
                {{ t('activity.detail.discountRate', { rate: g.multiplier }) }}
              </span>
            </div>
          </div>
        </div>

        <!-- 活动规则（不展示任何内部算法细节） -->
        <div class="space-y-2.5 rounded-xl bg-gray-50 p-4 dark:bg-dark-800">
          <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
            {{ t('activity.detail.rules') }}
          </h3>

          <template v-if="activeDetail.type === 'lottery'">
            <p class="text-sm text-gray-600 dark:text-gray-300">
              {{ t('activity.detail.lotteryHint') }}
            </p>
            <p
              v-if="activeDetail.config.lottery_mode === 'random_pool'"
              class="text-sm font-medium text-gray-900 dark:text-white"
            >
              {{
                t('activity.detail.lotteryRandomSummary', {
                  count: activeDetail.config.winner_count || 0,
                  amount: formatAmount(activeDetail.config.total_amount || 0)
                })
              }}
            </p>
            <p
              v-else-if="activeDetail.config.lottery_mode === 'fixed_amount'"
              class="text-sm font-medium text-gray-900 dark:text-white"
            >
              {{
                t('activity.detail.lotteryFixedSummary', {
                  count: activeDetail.config.winner_count || 0,
                  amount: formatAmount(activeDetail.config.fixed_amount || 0)
                })
              }}
            </p>
            <template v-else-if="activeDetail.config.lottery_mode === 'tiered'">
              <p class="text-sm text-gray-600 dark:text-gray-300">
                {{ t('activity.detail.lotteryTieredHint') }}
              </p>
              <div class="space-y-1.5">
                <div
                  v-for="tier in activeDetail.config.prize_tiers || []"
                  :key="tier.rank"
                  class="flex items-center justify-between rounded-lg bg-white px-3 py-2 text-sm dark:bg-dark-700"
                >
                  <span class="font-medium text-gray-900 dark:text-white">{{ tier.name }}</span>
                  <div class="flex items-center gap-3 text-gray-600 dark:text-gray-300">
                    <span>{{ t('activity.detail.quotaUnit', { count: tier.count }) }}</span>
                    <span class="font-semibold text-primary-600 dark:text-primary-400">
                      {{ t('activity.detail.rewardAmount', { amount: formatAmount(tier.amount) }) }}
                    </span>
                  </div>
                </div>
              </div>
            </template>
          </template>

          <template v-else-if="activeDetail.type === 'usage_ranking'">
            <p class="text-sm text-gray-600 dark:text-gray-300">
              {{ t('activity.detail.rankingHint') }}
            </p>
            <div class="space-y-1.5">
              <div
                v-for="tier in activeDetail.config.prize_tiers || []"
                :key="tier.rank"
                class="flex items-center justify-between rounded-lg bg-white px-3 py-2 text-sm dark:bg-dark-700"
              >
                <span class="font-medium text-gray-900 dark:text-white">{{ tier.name }}</span>
                <div class="flex items-center gap-3 text-gray-600 dark:text-gray-300">
                  <span>{{ t('activity.detail.quotaUnit', { count: tier.count }) }}</span>
                  <span class="font-semibold text-primary-600 dark:text-primary-400">
                    {{ t('activity.detail.rewardAmount', { amount: formatAmount(tier.amount) }) }}
                  </span>
                </div>
              </div>
            </div>
          </template>

          <template v-else>
            <p class="text-sm text-gray-600 dark:text-gray-300">
              {{ t('activity.detail.discountHint') }}
            </p>
            <div class="space-y-1.5">
              <div
                v-for="g in activeDetail.groups"
                :key="g.id"
                class="flex items-center justify-between rounded-lg bg-white px-3 py-2 text-sm dark:bg-dark-700"
              >
                <span class="inline-flex items-center gap-1.5 font-medium text-gray-900 dark:text-white">
                  <PlatformIcon :platform="g.platform" size="xs" />
                  <span>{{ g.name }}</span>
                </span>
                <span class="font-semibold text-primary-600 dark:text-primary-400">
                  {{ t('activity.detail.discountRate', { rate: g.multiplier ?? 1 }) }}
                </span>
              </div>
            </div>
          </template>
        </div>

        <!-- 获奖名单：仅在活动结束后显示头像与用户名，绝不显示邮箱 -->
        <div
          v-if="
            getPhase(activeDetail) === 'ended' &&
            (activeDetail.type === 'lottery' || activeDetail.type === 'usage_ranking')
          "
          class="space-y-2.5"
        >
          <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
            {{ t('activity.detail.winners') }}
          </h3>
          <div
            v-if="activeDetail.winners.length === 0"
            class="rounded-xl border border-dashed border-gray-200 py-6 text-center text-sm text-gray-500 dark:border-dark-600 dark:text-gray-400"
          >
            {{ t('activity.empty.winners') }}
          </div>
          <div v-else class="space-y-2">
            <div
              v-for="(winner, idx) in activeDetail.winners"
              :key="`${winner.rank}-${winner.username}-${idx}`"
              class="flex items-center justify-between gap-3 rounded-xl border border-gray-200 px-3 py-2.5 dark:border-dark-600"
            >
              <div class="flex min-w-0 items-center gap-3">
                <img
                  v-if="winner.avatar_url"
                  :src="winner.avatar_url"
                  :alt="winner.username"
                  class="h-8 w-8 shrink-0 rounded-full object-cover"
                />
                <div
                  v-else
                  class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-primary-100 text-xs font-semibold text-primary-700 dark:bg-primary-900/40 dark:text-primary-300"
                >
                  {{ getInitial(winner.username) }}
                </div>
                <div class="min-w-0">
                  <p class="truncate text-sm font-medium text-gray-900 dark:text-white">
                    {{ winner.username }}
                  </p>
                  <p class="text-xs text-gray-500 dark:text-gray-400">
                    {{ winner.tier_name || t('activity.detail.winnerRank', { rank: winner.rank || idx + 1 }) }}
                  </p>
                </div>
              </div>
              <span class="shrink-0 text-sm font-semibold text-green-600 dark:text-green-400">
                +{{ t('activity.detail.rewardAmount', { amount: formatAmount(winner.amount) }) }}
              </span>
            </div>
          </div>
        </div>
      </div>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { activityAPI } from '@/api/activity'
import { formatDateTime } from '@/utils/format'
import {
  formatActivityDurationParts,
  getActivityPhase,
  getActivityTimeProgress,
  type ActivityPhase
} from '@/utils/activityProgress'
import type { ActivityType, PublicActivityDetail, PublicActivitySummary } from '@/types/activity'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Icon from '@/components/icons/Icon.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import Select from '@/components/common/Select.vue'

const { t } = useI18n()
const appStore = useAppStore()

const activities = ref<PublicActivitySummary[]>([])
const loading = ref(false)
const phaseFilter = ref('all')
const typeFilter = ref('all')
const nowMs = ref(Date.now())
let clockTimer: ReturnType<typeof setInterval> | null = null

const detailVisible = ref(false)
const detailLoading = ref(false)
const activeDetail = ref<PublicActivityDetail | null>(null)

const phaseFilterOptions = computed(() => [
  { value: 'all', label: t('activity.phase.all') },
  { value: 'running', label: t('activity.phase.running') },
  { value: 'upcoming', label: t('activity.phase.upcoming') },
  { value: 'ended', label: t('activity.phase.ended') }
])

const typeFilterOptions = computed(() => [
  { value: 'all', label: t('activity.types.all') },
  { value: 'lottery', label: t('activity.types.lottery') },
  { value: 'usage_ranking', label: t('activity.types.usage_ranking') },
  { value: 'flash_discount', label: t('activity.types.flash_discount') }
])

const getPhase = (item: PublicActivitySummary): ActivityPhase =>
  getActivityPhase(item.starts_at, item.ends_at, item.status, nowMs.value)

const getProgress = (item: PublicActivitySummary): number =>
  getActivityTimeProgress(item.starts_at, item.ends_at, nowMs.value)

const filteredActivities = computed(() =>
  activities.value.filter((item) => {
    if (typeFilter.value !== 'all' && item.type !== typeFilter.value) {
      return false
    }
    if (phaseFilter.value !== 'all' && getPhase(item) !== phaseFilter.value) {
      return false
    }
    return true
  })
)

const formatDuration = (ms: number): string => {
  const parts = formatActivityDurationParts(ms)
  if (parts.days > 0) {
    return t('activity.time.daysHours', { days: parts.days, hours: parts.hours })
  }
  if (parts.hours > 0) {
    return t('activity.time.hoursMinutes', { hours: parts.hours, minutes: parts.minutes })
  }
  return t('activity.time.minutes', { minutes: Math.max(1, parts.minutes) })
}

const formatTimeHint = (item: PublicActivitySummary): string => {
  const phase = getPhase(item)
  if (phase === 'upcoming') {
    return t('activity.time.startsIn', {
      duration: formatDuration(new Date(item.starts_at).getTime() - nowMs.value)
    })
  }
  if (phase === 'running') {
    return t('activity.time.endsIn', {
      duration: formatDuration(new Date(item.ends_at).getTime() - nowMs.value)
    })
  }
  return t('activity.time.ended')
}

const formatAmount = (amount: number): string => {
  return Number.isInteger(amount) ? String(amount) : amount.toFixed(2)
}

const cardHighlight = (item: PublicActivitySummary): string => {
  if (item.type === 'lottery') {
    if (item.config.lottery_mode === 'random_pool') {
      return t('activity.card.poolHighlight', {
        amount: formatAmount(item.config.total_amount || 0),
        count: item.config.winner_count || 0
      })
    }
    if (item.config.lottery_mode === 'fixed_amount') {
      return t('activity.card.fixedHighlight', {
        amount: formatAmount(item.config.fixed_amount || 0),
        count: item.config.winner_count || 0
      })
    }
    const tiers = item.config.prize_tiers || []
    const totalWinners = tiers.reduce((sum, tier) => sum + tier.count, 0)
    return t('activity.card.tieredHighlight', { tiers: tiers.length, count: totalWinners })
  }
  if (item.type === 'usage_ranking') {
    const tiers = item.config.prize_tiers || []
    const totalWinners = tiers.reduce((sum, tier) => sum + tier.count, 0)
    return t('activity.card.tieredHighlight', { tiers: tiers.length, count: totalWinners })
  }
  return t('activity.card.discountHighlight', { count: item.groups.length })
}

const typeBadgeClass = (type: ActivityType): string => {
  if (type === 'lottery') {
    return 'badge-primary'
  }
  if (type === 'usage_ranking') {
    return 'badge-warning'
  }
  return 'badge-success'
}

const phaseBadgeClass = (phase: ActivityPhase): string => {
  if (phase === 'running') {
    return 'badge-success'
  }
  if (phase === 'upcoming') {
    return 'badge-primary'
  }
  return 'badge-gray'
}

const progressBarClass = (phase: ActivityPhase): string => {
  if (phase === 'running') {
    return 'bg-primary-500'
  }
  if (phase === 'upcoming') {
    return 'bg-blue-400'
  }
  return 'bg-gray-400 dark:bg-dark-500'
}

const getInitial = (name: string): string => {
  const trimmed = name.trim()
  return trimmed ? trimmed.charAt(0).toUpperCase() : '?'
}

const loadActivities = async () => {
  loading.value = true
  try {
    activities.value = await activityAPI.list()
    nowMs.value = Date.now()
  } catch (error: any) {
    appStore.showError(error?.message || t('activity.loadFailed'))
  } finally {
    loading.value = false
  }
}

const openDetail = async (item: PublicActivitySummary) => {
  detailVisible.value = true
  detailLoading.value = true
  activeDetail.value = { ...item, winners: [] }
  try {
    activeDetail.value = await activityAPI.getDetail(item.id)
  } catch (error: any) {
    appStore.showError(error?.message || t('activity.loadFailed'))
  } finally {
    detailLoading.value = false
  }
}

const closeDetail = () => {
  detailVisible.value = false
}

onMounted(() => {
  void loadActivities()
  clockTimer = setInterval(() => {
    nowMs.value = Date.now()
  }, 60 * 1000)
})

onUnmounted(() => {
  if (clockTimer !== null) {
    clearInterval(clockTimer)
    clockTimer = null
  }
})
</script>
