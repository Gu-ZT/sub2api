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

        <!-- 参与情况与实时排名（所有可见用户可见；具体用量仅管理员由后端下发并展示） -->
        <div
          v-if="activeDetail.participation"
          class="space-y-3 rounded-xl border border-gray-200 p-4 dark:border-dark-600"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
              {{
                activeDetail.type === 'usage_ranking'
                  ? t('activity.detail.liveRankingTitle')
                  : t('activity.detail.participationTitle')
              }}
            </h3>
            <button
              type="button"
              class="inline-flex items-center gap-1 rounded-lg border border-gray-200 px-2.5 py-1 text-xs font-medium text-gray-600 transition-colors hover:bg-gray-50 disabled:opacity-50 dark:border-dark-600 dark:text-gray-300 dark:hover:bg-dark-700"
              :disabled="participationRefreshing"
              @click="refreshActiveDetail"
            >
              <Icon name="refresh" size="xs" :class="participationRefreshing ? 'animate-spin' : ''" />
              <span>{{ t('activity.detail.refreshParticipation') }}</span>
            </button>
          </div>

          <div class="flex flex-wrap items-center gap-2 text-xs">
            <span class="rounded-md bg-gray-100 px-2 py-1 font-medium text-gray-700 dark:bg-dark-700 dark:text-gray-200">
              {{ t('activity.detail.participantCount', { count: activeDetail.participation.participant_count }) }}
            </span>
            <span
              :class="[
                'badge',
                activeDetail.participation.current_user_joined ? 'badge-success' : 'badge-gray'
              ]"
            >
              {{
                activeDetail.participation.current_user_joined
                  ? t('activity.detail.joined')
                  : t('activity.detail.notJoined')
              }}
            </span>
            <span
              v-if="
                activeDetail.type === 'usage_ranking' &&
                activeDetail.participation.current_user_rank
              "
              class="badge badge-primary"
            >
              {{ t('activity.detail.myRank', { rank: activeDetail.participation.current_user_rank }) }}
            </span>
            <span
              v-if="typeof activeDetail.participation.total_usage_cost === 'number'"
              class="rounded-md bg-amber-50 px-2 py-1 font-medium text-amber-800 dark:bg-amber-900/30 dark:text-amber-300"
            >
              {{
                t('activity.detail.totalUsage', {
                  amount: formatUsageCost(activeDetail.participation.total_usage_cost)
                })
              }}
            </span>
            <span
              v-if="typeof activeDetail.participation.current_user_usage_cost === 'number'"
              class="rounded-md bg-primary-50 px-2 py-1 font-medium text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
            >
              {{
                t('activity.detail.usageAmount', {
                  amount: formatUsageCost(activeDetail.participation.current_user_usage_cost)
                })
              }}
            </span>
          </div>

          <div
            v-if="getPhase(activeDetail) === 'upcoming'"
            class="rounded-lg border border-dashed border-gray-200 py-5 text-center text-xs text-gray-500 dark:border-dark-600 dark:text-gray-400"
          >
            {{ t('activity.detail.upcomingParticipation') }}
          </div>
          <div
            v-else-if="activeDetail.participation.participants.length === 0"
            class="rounded-lg border border-dashed border-gray-200 py-5 text-center text-xs text-gray-500 dark:border-dark-600 dark:text-gray-400"
          >
            {{ t('activity.detail.noParticipants') }}
          </div>
          <template v-else>
            <div class="max-h-72 space-y-2 overflow-y-auto pr-1">
              <div
                v-for="(p, idx) in activeDetail.participation.participants"
                :key="`${p.rank || 0}-${p.username}-${idx}`"
                :class="[
                  'flex items-center justify-between gap-3 rounded-xl border px-3 py-2 transition-colors',
                  getParticipantCardClass(p)
                ]"
              >
                <div class="flex min-w-0 items-center gap-2.5">
                  <span
                    v-if="activeDetail.type === 'usage_ranking' && p.rank"
                    :class="[
                      'flex h-6 w-6 shrink-0 items-center justify-center rounded-full text-xs font-bold',
                      rankBadgeClassByValue(toPodiumRank(p.rank))
                    ]"
                  >
                    {{ p.rank }}
                  </span>
                  <img
                    v-if="p.avatar_url"
                    :src="p.avatar_url"
                    :alt="p.username"
                    :class="[
                      'h-7 w-7 shrink-0 rounded-full object-cover',
                      activeDetail.type === 'usage_ranking'
                        ? avatarRingClassByValue(toPodiumRank(p.rank))
                        : ''
                    ]"
                  />
                  <div
                    v-else
                    class="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-primary-100 text-xs font-semibold text-primary-700 dark:bg-primary-900/40 dark:text-primary-300"
                  >
                    {{ getInitial(p.username) }}
                  </div>
                  <div class="flex min-w-0 items-center gap-1.5">
                    <p class="truncate text-sm font-medium text-gray-900 dark:text-white">
                      {{ p.username }}
                    </p>
                    <span
                      v-if="p.is_current_user"
                      class="shrink-0 rounded bg-primary-100 px-1.5 py-0.5 text-[11px] font-semibold text-primary-700 dark:bg-primary-900/40 dark:text-primary-300"
                    >
                      {{ t('activity.detail.meTag') }}
                    </span>
                    <span
                      v-if="activeDetail.type === 'usage_ranking' && toPodiumRank(p.rank)"
                      :class="[
                        'shrink-0 rounded px-1.5 py-0.5 text-[11px] font-semibold',
                        podiumTagClass(toPodiumRank(p.rank)!)
                      ]"
                    >
                      {{ getPodiumLabel(toPodiumRank(p.rank)!) }}
                    </span>
                  </div>
                </div>
                <span
                  v-if="typeof p.usage_cost === 'number'"
                  :class="[
                    'shrink-0 text-xs font-semibold',
                    activeDetail.type === 'usage_ranking' && toPodiumRank(p.rank)
                      ? podiumAmountClass(toPodiumRank(p.rank)!)
                      : 'text-gray-700 dark:text-gray-200'
                  ]"
                >
                  ${{ formatUsageCost(p.usage_cost) }}
                </span>
              </div>
            </div>
            <p
              v-if="activeDetail.participation.participants.length < activeDetail.participation.participant_count"
              class="text-center text-xs text-gray-400 dark:text-gray-500"
            >
              {{
                t('activity.detail.truncatedHint', {
                  shown: activeDetail.participation.participants.length,
                  total: activeDetail.participation.participant_count
                })
              }}
            </p>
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
              v-for="(winner, idx) in displayedWinners"
              :key="`${winner.rank}-${winner.username}-${idx}`"
              :class="[
                'flex items-center justify-between gap-3 rounded-xl border px-3 py-2.5 transition-colors',
                getWinnerCardClass(winner, idx)
              ]"
            >
              <div class="flex min-w-0 items-center gap-3">
                <span
                  :class="[
                    'flex h-6 w-6 shrink-0 items-center justify-center rounded-full text-xs font-bold',
                    getWinnerRankBadgeClass(winner, idx)
                  ]"
                >
                  {{ getDisplayRank(winner, idx) }}
                </span>
                <img
                  v-if="winner.avatar_url"
                  :src="winner.avatar_url"
                  :alt="winner.username"
                  :class="[
                    'h-8 w-8 shrink-0 rounded-full object-cover',
                    getWinnerAvatarRingClass(winner, idx)
                  ]"
                />
                <div
                  v-else
                  class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-primary-100 text-xs font-semibold text-primary-700 dark:bg-primary-900/40 dark:text-primary-300"
                >
                  {{ getInitial(winner.username) }}
                </div>
                <div class="min-w-0">
                  <div class="flex items-center gap-1.5">
                    <p class="truncate text-sm font-medium text-gray-900 dark:text-white">
                      {{ winner.username }}
                    </p>
                    <span
                      v-if="getWinnerPodiumRank(winner, idx)"
                      :class="[
                        'shrink-0 rounded px-1.5 py-0.5 text-[11px] font-semibold',
                        podiumTagClass(getWinnerPodiumRank(winner, idx)!)
                      ]"
                    >
                      {{ getPodiumLabel(getWinnerPodiumRank(winner, idx)!) }}
                    </span>
                  </div>
                  <p class="text-xs text-gray-500 dark:text-gray-400">
                    {{
                      winner.tier_name ||
                      t('activity.detail.winnerRank', { rank: getDisplayRank(winner, idx) })
                    }}
                  </p>
                </div>
              </div>
              <span
                :class="[
                  'shrink-0 text-sm font-semibold',
                  getWinnerPodiumRank(winner, idx)
                    ? podiumAmountClass(getWinnerPodiumRank(winner, idx)!)
                    : 'text-green-600 dark:text-green-400'
                ]"
              >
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
import type {
  ActivityType,
  PublicActivityDetail,
  PublicActivityParticipant,
  PublicActivitySummary,
  PublicActivityWinner
} from '@/types/activity'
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
const participationRefreshing = ref(false)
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

const formatUsageCost = (amount: number): string => {
  return amount.toFixed(4)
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

const isRandomPoolDetail = computed(
  () =>
    activeDetail.value?.type === 'lottery' &&
    activeDetail.value?.config.lottery_mode === 'random_pool'
)

const displayedWinners = computed<PublicActivityWinner[]>(() => {
  const winners = activeDetail.value?.winners || []
  if (!isRandomPoolDetail.value) {
    return winners
  }
  return [...winners].sort((a, b) => b.amount - a.amount)
})

const getDisplayRank = (winner: PublicActivityWinner, idx: number): number => {
  if (isRandomPoolDetail.value) {
    return idx + 1
  }
  return winner.rank || idx + 1
}

const getWinnerPodiumRank = (winner: PublicActivityWinner, idx: number): 1 | 2 | 3 | null => {
  if (!activeDetail.value) {
    return null
  }
  if (
    activeDetail.value.type === 'lottery' &&
    activeDetail.value.config.lottery_mode === 'fixed_amount'
  ) {
    return null
  }
  const rank = getDisplayRank(winner, idx)
  if (rank === 1 || rank === 2 || rank === 3) {
    return rank
  }
  return null
}

const getPodiumLabel = (rank: 1 | 2 | 3): string => {
  if (rank === 1) {
    return t('activity.detail.podiumGold')
  }
  if (rank === 2) {
    return t('activity.detail.podiumSilver')
  }
  return t('activity.detail.podiumBronze')
}

const toPodiumRank = (rank?: number): 1 | 2 | 3 | null => {
  if (rank === 1 || rank === 2 || rank === 3) {
    return rank
  }
  return null
}

const cardClassByPodium = (rank: 1 | 2 | 3 | null): string => {
  if (rank === 1) {
    return 'border-amber-300 bg-gradient-to-r from-amber-50/90 to-yellow-50/40 dark:border-amber-500/50 dark:from-amber-950/40 dark:to-amber-900/10'
  }
  if (rank === 2) {
    return 'border-slate-300 bg-gradient-to-r from-slate-100/90 to-gray-50/40 dark:border-slate-400/50 dark:from-slate-800/70 dark:to-slate-900/20'
  }
  if (rank === 3) {
    return 'border-orange-300 bg-gradient-to-r from-orange-50/90 to-amber-50/30 dark:border-orange-500/50 dark:from-orange-950/40 dark:to-orange-900/10'
  }
  return 'border-gray-200 dark:border-dark-600'
}

const rankBadgeClassByValue = (rank: 1 | 2 | 3 | null): string => {
  if (rank === 1) {
    return 'bg-amber-400 text-amber-950 shadow-sm dark:bg-amber-500 dark:text-amber-950'
  }
  if (rank === 2) {
    return 'bg-slate-300 text-slate-900 shadow-sm dark:bg-slate-400 dark:text-slate-950'
  }
  if (rank === 3) {
    return 'bg-orange-400 text-orange-950 shadow-sm dark:bg-orange-500 dark:text-orange-950'
  }
  return 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'
}

const avatarRingClassByValue = (rank: 1 | 2 | 3 | null): string => {
  if (rank === 1) {
    return 'ring-2 ring-amber-400 dark:ring-amber-500'
  }
  if (rank === 2) {
    return 'ring-2 ring-slate-300 dark:ring-slate-400'
  }
  if (rank === 3) {
    return 'ring-2 ring-orange-400 dark:ring-orange-500'
  }
  return ''
}

const getParticipantCardClass = (p: PublicActivityParticipant): string => {
  if (activeDetail.value?.type === 'usage_ranking') {
    const podium = toPodiumRank(p.rank)
    if (podium) {
      return cardClassByPodium(podium)
    }
  }
  if (p.is_current_user) {
    return 'border-primary-300 bg-primary-50/40 dark:border-primary-500/50 dark:bg-primary-950/20'
  }
  return 'border-gray-200 dark:border-dark-600'
}

const getWinnerCardClass = (winner: PublicActivityWinner, idx: number): string =>
  cardClassByPodium(getWinnerPodiumRank(winner, idx))

const getWinnerRankBadgeClass = (winner: PublicActivityWinner, idx: number): string =>
  rankBadgeClassByValue(getWinnerPodiumRank(winner, idx))

const getWinnerAvatarRingClass = (winner: PublicActivityWinner, idx: number): string =>
  avatarRingClassByValue(getWinnerPodiumRank(winner, idx))

const podiumTagClass = (rank: 1 | 2 | 3): string => {
  if (rank === 1) {
    return 'bg-amber-100 text-amber-800 dark:bg-amber-500/20 dark:text-amber-300'
  }
  if (rank === 2) {
    return 'bg-slate-200 text-slate-700 dark:bg-slate-500/25 dark:text-slate-200'
  }
  return 'bg-orange-100 text-orange-800 dark:bg-orange-500/20 dark:text-orange-300'
}

const podiumAmountClass = (rank: 1 | 2 | 3): string => {
  if (rank === 1) {
    return 'text-amber-600 dark:text-amber-400'
  }
  if (rank === 2) {
    return 'text-slate-600 dark:text-slate-300'
  }
  return 'text-orange-600 dark:text-orange-400'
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

const refreshActiveDetail = async () => {
  if (!activeDetail.value) {
    return
  }
  participationRefreshing.value = true
  try {
    activeDetail.value = await activityAPI.getDetail(activeDetail.value.id)
    nowMs.value = Date.now()
  } catch (error: any) {
    appStore.showError(error?.message || t('activity.loadFailed'))
  } finally {
    participationRefreshing.value = false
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
