<template>
  <AppLayout>
    <div class="mx-auto max-w-[1440px] space-y-5">
      <!-- Hero Banner Card -->
      <Card :bordered="true" class="rounded-2xl">
        <div class="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
          <div>
            <h1 class="text-2xl font-bold tracking-tight text-gray-900 dark:text-white">
              鹈鹕测智
            </h1>
            <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
              各分组定时随机抽测账号生成「鹈鹕骑自行车」SVG，由裁判模型视觉评估并原样展示结果
            </p>
          </div>

          <div class="flex flex-wrap items-center gap-3">
            <div
              class="rounded-2xl border border-gray-200/90 bg-gray-50 px-4 py-2.5 text-xs leading-relaxed text-gray-600 dark:border-dark-700 dark:bg-dark-800/80 dark:text-gray-300"
            >
              各分组的模型定时完成同一道绘图题，<br class="hidden sm:inline" />
              直接看生成的作品，直观比较模型水平
            </div>
          </div>
        </div>
      </Card>

      <!-- Notice Banner -->
      <div
        class="flex items-center gap-2.5 rounded-xl border border-gray-200/80 bg-white/80 px-4 py-2.5 text-xs text-gray-500 dark:border-dark-700/80 dark:bg-dark-900/70 dark:text-dark-300"
      >
        <Icon name="infoCircle" size="sm" class="shrink-0 text-gray-400" />
        <span>作品受模型输出长度限制，部分细节或动画可能不完整。悬浮卡片可查看裁判评价原因，点击可查看大图。</span>
      </div>

      <!-- Filter & Retention Bar -->
      <div
        class="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-gray-200/80 bg-white px-4 py-3 dark:border-dark-700/80 dark:bg-dark-900"
      >
        <div class="flex flex-wrap items-center gap-2">
          <Button
            :variant="selectedGroupId === null ? 'primary' : 'ghost'"
            size="sm"
            @click="selectedGroupId = null"
          >
            全部分组
          </Button>
          <Button
            v-for="group in showcaseGroups"
            :key="group.group_id"
            :variant="selectedGroupId === group.group_id ? 'primary' : 'ghost'"
            size="sm"
            @click="selectedGroupId = group.group_id"
          >
            <span>{{ group.group_name }}</span>
            <span class="ml-1.5 text-xs opacity-70">{{ group.item_count }}</span>
          </Button>
        </div>

        <div class="flex items-center gap-3 text-xs text-gray-500 dark:text-dark-400">
          <span>每组保留最近 {{ retentionPerGroup }} 张 · 超过 {{ retentionDays }} 天自动清理</span>
          <Button
            variant="secondary"
            size="sm"
            icon-only
            :loading="loading"
            aria-label="刷新"
            @click="fetchShowcase()"
          >
            <Icon name="refresh" size="sm" />
          </Button>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading && showcaseGroups.length === 0" class="flex items-center justify-center py-20">
        <LoadingSpinner size="lg" />
      </div>

      <!-- Empty State -->
      <Card v-else-if="visibleGroups.length === 0" :bordered="true" class="rounded-2xl">
        <EmptyState
          title="暂无鹈鹕测智作品"
          description="请先在「分组管理」中为目标分组启用鹈鹕测智，等待定时抽测或手动触发一次测试。"
        />
      </Card>

      <!-- Per-Group Galleries -->
      <section
        v-for="group in visibleGroups"
        :key="group.group_id"
        class="space-y-3"
      >
        <!-- Group Header -->
        <div class="flex flex-wrap items-center justify-between gap-2 px-1">
          <div class="flex items-center gap-3">
            <div
              class="flex h-9 w-9 items-center justify-center rounded-xl border border-gray-200 bg-white dark:border-dark-700 dark:bg-dark-900"
            >
              <PlatformIcon :platform="group.platform" size="sm" />
            </div>
            <div>
              <div class="flex items-center gap-2">
                <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                  {{ group.group_name }}
                </h2>
                <Tag v-if="group.enabled" size="small" color="gray">定时测智中</Tag>
                <Tag v-if="group.mode === 'ciallo'" size="small" color="arcoblue">Ciallo 测智</Tag>
              </div>
              <p class="text-xs text-gray-500 dark:text-dark-400">
                {{ formatPlatformName(group.platform) }} · {{ group.item_count }} 条
                <template v-if="group.last_updated_at">
                  · 最近更新 {{ formatRelativeTime(group.last_updated_at) }}
                </template>
              </p>
            </div>
          </div>

          <div v-if="isAdmin" class="flex items-center gap-2">
            <Button
              variant="secondary"
              size="sm"
              :loading="runningGroupId === group.group_id"
              @click="handleRunGroup(group.group_id)"
            >
              立即抽测
            </Button>
          </div>
        </div>

        <!-- Empty group notice -->
        <div
          v-if="!group.items || group.items.length === 0"
          class="rounded-2xl border border-dashed border-gray-200 bg-white/60 py-10 text-center text-sm text-gray-500 dark:border-dark-700 dark:bg-dark-900/40 dark:text-dark-400"
        >
          该分组已启用测智，等待首次抽测结果…
        </div>

        <!-- Horizontal Scroll Gallery -->
        <div v-else class="space-y-2.5">
          <div
            :ref="(el) => setGalleryRef(group.group_id, el as HTMLElement | null)"
            class="pelican-gallery-strip flex gap-4 overflow-x-auto pb-1 scroll-smooth"
            @scroll="updateScrollProgress(group.group_id)"
          >
            <DshOverlaySafe
              v-for="item in group.items"
              :key="item.id"
            >
              <Popover trigger="hover" position="top">
                <div
                  role="button"
                  tabindex="0"
                  class="group relative w-[290px] shrink-0 cursor-pointer overflow-hidden rounded-2xl border border-gray-200/90 bg-white transition-all duration-200 hover:-translate-y-0.5 hover:border-gray-400 hover:shadow-md dark:border-dark-700 dark:bg-dark-900 dark:hover:border-dark-500 sm:w-[310px]"
                  @click="openDetail(item, group)"
                  @keydown.enter="openDetail(item, group)"
                >
                  <!-- Artwork / Ciallo Text Preview -->
                  <div class="relative aspect-[4/3] w-full overflow-hidden bg-neutral-950">
                    <div
                      v-if="item.mode === 'ciallo'"
                      class="flex h-full w-full flex-col justify-between p-4 text-left"
                    >
                      <div class="flex items-center justify-between gap-2">
                        <span class="rounded-md bg-white/10 px-2 py-0.5 font-mono text-[10px] font-medium text-neutral-300">
                          Ciallo 测智
                        </span>
                      </div>
                      <div class="my-auto max-h-[145px] overflow-hidden whitespace-pre-wrap break-words [overflow-wrap:anywhere] font-mono text-xs leading-relaxed text-neutral-100">
                        {{ item.raw_output || '（模型输出为空）' }}
                      </div>
                    </div>
                    <iframe
                      v-else-if="item.svg_content"
                      sandbox=""
                      :srcdoc="buildSvgDoc(item.svg_content)"
                      class="pointer-events-none h-full w-full border-0"
                      loading="lazy"
                      :title="`Pelican SVG #${item.id}`"
                    />
                    <img
                      v-else-if="item.screenshot_data_url"
                      :src="item.screenshot_data_url"
                      :alt="`Pelican #${item.id}`"
                      class="h-full w-full object-contain"
                    />
                    <div
                      v-else-if="item.raw_output"
                      class="flex h-full w-full items-center p-4 text-left"
                    >
                      <div class="max-h-[160px] overflow-hidden whitespace-pre-wrap break-words [overflow-wrap:anywhere] font-mono text-xs leading-relaxed text-neutral-300">
                        {{ item.raw_output }}
                      </div>
                    </div>
                    <div
                      v-else
                      class="flex h-full w-full items-center justify-center text-xs text-neutral-400"
                    >
                      未生成有效 SVG
                    </div>

                    <!-- Disabled / Error Badge -->
                    <div
                      v-if="item.disable"
                      class="absolute right-2.5 top-2.5 rounded-full bg-red-600/90 px-2.5 py-0.5 text-[11px] font-medium text-white shadow-sm"
                    >
                      降智已禁用
                    </div>
                  </div>

                  <!-- Card Footer Metadata -->
                  <div class="flex items-end justify-between gap-2 px-3.5 py-3">
                    <div class="min-w-0">
                      <div class="truncate font-mono text-xs font-semibold text-gray-900 dark:text-white">
                        {{ item.model_id || 'unknown-model' }}
                      </div>
                      <div class="mt-0.5 text-[11px] text-gray-500 dark:text-dark-400">
                        {{ formatDateTime(item.created_at) }}
                      </div>
                    </div>
                    <div class="shrink-0 text-right text-[11px] text-gray-500 dark:text-dark-400">
                      <div v-if="item.reasoning_effort">
                        思考强度 {{ formatEffort(item.reasoning_effort) }}
                      </div>
                      <div>延时 {{ (item.duration_ms / 1000).toFixed(1) }} 秒</div>
                    </div>
                  </div>
                </div>

                <!-- Hover Popover showing reason -->
                <template #content>
                  <div class="max-w-xs space-y-1.5 text-xs">
                    <div class="flex items-center justify-between gap-2 font-semibold">
                      <span>裁判评价</span>
                      <Tag :color="item.disable ? 'red' : 'green'" size="small">
                        {{ item.disable ? '判定禁用' : '通过' }}
                      </Tag>
                    </div>
                    <p class="leading-relaxed text-gray-600 dark:text-gray-300">
                      {{ item.reason || '暂无评价说明' }}
                    </p>
                    <p class="text-[11px] text-gray-400">点击卡片查看大图与详细数据</p>
                  </div>
                </template>
              </Popover>
            </DshOverlaySafe>
          </div>

          <!-- Progress bar & Left/Right buttons -->
          <div class="flex items-center gap-3 px-1">
            <div class="h-1 flex-1 overflow-hidden rounded-full bg-gray-200 dark:bg-dark-800">
              <div
                class="h-full rounded-full bg-gray-900 transition-all duration-150 dark:bg-white"
                :style="{ width: `${scrollProgress[group.group_id] ?? 32}%` }"
              />
            </div>
            <div class="flex items-center gap-1.5">
              <Button
                variant="secondary"
                size="sm"
                icon-only
                aria-label="向左滚动"
                @click="scrollGallery(group.group_id, -1)"
              >
                <Icon name="chevronLeft" size="sm" />
              </Button>
              <Button
                variant="secondary"
                size="sm"
                icon-only
                aria-label="向右滚动"
                @click="scrollGallery(group.group_id, 1)"
              >
                <Icon name="chevronRight" size="sm" />
              </Button>
            </div>
          </div>
        </div>
      </section>
    </div>

    <!-- Lightbox Detail Modal -->
    <BaseDialog
      :show="Boolean(activeItem)"
      :title="activeItem ? `${activeGroupName} · ${activeItem.model_id}` : '作品详情'"
      width="wide"
      @close="activeItem = null"
    >
      <div v-if="activeItem" class="space-y-4">
        <!-- Ciallo Mode: Full Model Output Display -->
        <div
          v-if="activeItem.mode === 'ciallo'"
          class="rounded-2xl border border-gray-200 bg-neutral-950 p-5 dark:border-dark-700"
        >
          <div class="mb-3 flex items-center justify-between gap-2">
            <span class="text-xs font-semibold uppercase tracking-wider text-neutral-400">
              模型完整输出（Ciallo 测智）
            </span>
            <Tag :color="activeItem.disable ? 'red' : 'green'" size="small">
              {{ activeItem.disable ? '未匹配 · 降智' : '匹配通过 · 正常' }}
            </Tag>
          </div>
          <pre class="max-h-[360px] overflow-y-auto whitespace-pre-wrap break-words [overflow-wrap:anywhere] font-mono text-sm leading-relaxed text-neutral-100">{{ activeItem.raw_output || '（模型输出为空）' }}</pre>
        </div>

        <!-- Pelican SVG Mode: View mode switch & Large Artwork Display -->
        <template v-else>
          <div
            v-if="activeItem.svg_content && activeItem.screenshot_data_url"
            class="flex items-center justify-end gap-2"
          >
            <Button
              :variant="detailViewMode === 'svg' ? 'primary' : 'secondary'"
              size="sm"
              @click="detailViewMode = 'svg'"
            >
              原样 SVG
            </Button>
            <Button
              :variant="detailViewMode === 'png' ? 'primary' : 'secondary'"
              size="sm"
              @click="detailViewMode = 'png'"
            >
              裁判截图 PNG
            </Button>
          </div>

          <div
            class="relative flex aspect-[16/10] w-full items-center justify-center overflow-hidden rounded-2xl border border-gray-200 bg-neutral-950 dark:border-dark-700"
          >
            <iframe
              v-if="detailViewMode === 'svg' && activeItem.svg_content"
              sandbox=""
              :srcdoc="buildSvgDoc(activeItem.svg_content)"
              class="h-full w-full border-0"
              :title="`Pelican Large SVG #${activeItem.id}`"
            />
            <img
              v-else-if="activeItem.screenshot_data_url"
              :src="activeItem.screenshot_data_url"
              :alt="`Pelican Screenshot #${activeItem.id}`"
              class="h-full w-full object-contain"
            />
            <div v-else class="text-sm text-neutral-400">暂无可展示图像</div>
          </div>

          <!-- Full Model Output for SVG mode when available -->
          <details
            v-if="activeItem.raw_output"
            class="rounded-xl border border-gray-200 bg-gray-50 p-3 dark:border-dark-700 dark:bg-dark-800/50"
          >
            <summary class="cursor-pointer text-xs font-medium text-gray-600 dark:text-gray-300">
              查看模型完整输出
            </summary>
            <pre class="mt-2 max-h-60 overflow-y-auto whitespace-pre-wrap break-words [overflow-wrap:anywhere] rounded-lg bg-neutral-950 p-3 font-mono text-xs leading-relaxed text-neutral-100">{{ activeItem.raw_output }}</pre>
          </details>
        </template>

        <!-- Judge Reason Section (always shown below large image / output) -->
        <div
          class="rounded-xl border border-gray-200 bg-gray-50 p-4 dark:border-dark-700 dark:bg-dark-800/70"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex items-center gap-2">
              <span class="text-sm font-semibold text-gray-900 dark:text-white">判定评价 (reason)</span>
              <Tag :color="activeItem.disable ? 'red' : 'green'" size="small">
                {{ activeItem.disable ? 'disable: true（降智）' : 'disable: false（正常）' }}
              </Tag>
            </div>
            <span class="text-xs text-gray-500 dark:text-dark-400">
              {{ formatDateTime(activeItem.created_at) }} · 延时 {{ (activeItem.duration_ms / 1000).toFixed(2) }} 秒
            </span>
          </div>
          <p class="mt-2 whitespace-pre-wrap break-words [overflow-wrap:anywhere] text-sm leading-relaxed text-gray-700 dark:text-gray-200">
            {{ activeItem.reason || '暂无评价说明' }}
          </p>
        </div>

        <!-- Admin-Only Extended Telemetry -->
        <div
          v-if="isAdmin"
          class="rounded-xl border border-gray-200 bg-white p-4 dark:border-dark-700 dark:bg-dark-900"
        >
          <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
            <div class="flex items-center gap-2">
              <span class="text-xs font-semibold uppercase tracking-wider text-gray-500 dark:text-dark-400">
                管理员专属数据
              </span>
              <Tag size="small" color="gray">Admin Only</Tag>
            </div>
            <Tag
              v-if="activeItem.account_id"
              size="small"
              :color="isActiveItemAccountDisabled ? 'red' : 'green'"
            >
              {{ isActiveItemAccountDisabled ? '账号当前状态：降智已禁用' : '账号当前状态：正常' }}
            </Tag>
          </div>

          <div class="grid grid-cols-1 gap-3 text-sm sm:grid-cols-2 lg:grid-cols-3">
            <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-800/70">
              <div class="text-xs text-gray-500 dark:text-dark-400">账号邮箱（OpenAI OAuth）</div>
              <div class="mt-1 truncate font-mono text-xs font-medium text-gray-900 dark:text-white">
                {{ activeItem.account_email || activeItem.account_name || `#${activeItem.account_id || '-'}` }}
              </div>
              <div v-if="activeItem.account_name" class="mt-0.5 text-[11px] text-gray-400">
                账号：{{ activeItem.account_name }} (ID: {{ activeItem.account_id }})
              </div>
            </div>

            <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-800/70">
              <div class="text-xs text-gray-500 dark:text-dark-400">本次消耗 Token</div>
              <div class="mt-1 font-mono text-xs font-semibold text-gray-900 dark:text-white">
                总计 {{ (activeItem.total_tokens || 0).toLocaleString() }}
              </div>
              <div class="mt-0.5 font-mono text-[11px] text-gray-400">
                输入 {{ (activeItem.input_tokens || 0).toLocaleString() }} / 输出 {{ (activeItem.output_tokens || 0).toLocaleString() }}
              </div>
            </div>

            <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-800/70">
              <div class="text-xs text-gray-500 dark:text-dark-400">OpenAI OAuth 用量快照</div>
              <div v-if="activeItem.account_usage" class="mt-1 space-y-0.5 font-mono text-xs text-gray-900 dark:text-white">
                <div v-if="activeItem.account_usage.codex_5h_used_percent !== undefined">
                  5h 窗口：{{ activeItem.account_usage.codex_5h_used_percent.toFixed(1) }}%
                </div>
                <div v-if="activeItem.account_usage.codex_7d_used_percent !== undefined">
                  7d 窗口：{{ activeItem.account_usage.codex_7d_used_percent.toFixed(1) }}%
                </div>
                <div v-if="activeItem.account_usage.plan_type" class="text-[11px] text-gray-400">
                  套餐：{{ activeItem.account_usage.plan_type }}
                </div>
              </div>
              <div v-else class="mt-1 text-xs text-gray-400">无 OAuth 用量快照</div>
            </div>
          </div>
        </div>
      </div>

      <template #footer>
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div v-if="isAdmin && activeItem?.account_id" class="flex items-center gap-2">
            <Button
              v-if="isActiveItemAccountDisabled"
              variant="secondary"
              :loading="togglingAccountStatus"
              @click="handleToggleAccountStatus(false)"
            >
              恢复账号
            </Button>
            <Button
              v-else
              variant="danger"
              :loading="togglingAccountStatus"
              @click="handleToggleAccountStatus(true)"
            >
              禁用账号（降智）
            </Button>
          </div>
          <div class="ml-auto">
            <Button variant="primary" @click="activeItem = null">关闭</Button>
          </div>
        </div>
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Button, Card, Popover, Tag } from '@dsh-plugin/dsh-ui-components-vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import DshOverlaySafe from '@/components/common/DshOverlaySafe.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import { pelicanAPI, type PelicanShowcaseGroup, type PelicanTestResult } from '@/api/pelican'
import { useAppStore, useAuthStore } from '@/stores'
import { formatDateTime } from '@/utils/format'

const appStore = useAppStore()
const authStore = useAuthStore()

const loading = ref(false)
const showcaseGroups = ref<PelicanShowcaseGroup[]>([])
const retentionPerGroup = ref(20)
const retentionDays = ref(7)
const selectedGroupId = ref<number | null>(null)
const runningGroupId = ref<number | null>(null)

const activeItem = ref<PelicanTestResult | null>(null)
const activeGroupName = ref('')
const detailViewMode = ref<'svg' | 'png'>('svg')
const togglingAccountStatus = ref(false)

const galleryRefs = new Map<number, HTMLElement>()
const scrollProgress = reactive<Record<number, number>>({})

const isAdmin = computed(() => authStore.isAdmin)
const isActiveItemAccountDisabled = computed(() => {
  if (!activeItem.value) return false
  if (activeItem.value.account_status) {
    return activeItem.value.account_status === 'disabled'
  }
  return Boolean(activeItem.value.disable)
})

const visibleGroups = computed(() => {
  if (selectedGroupId.value === null) return showcaseGroups.value
  return showcaseGroups.value.filter((g) => g.group_id === selectedGroupId.value)
})

function setGalleryRef(groupId: number, el: HTMLElement | null) {
  if (el) {
    galleryRefs.set(groupId, el)
    updateScrollProgress(groupId)
  } else {
    galleryRefs.delete(groupId)
  }
}

function updateScrollProgress(groupId: number) {
  const el = galleryRefs.get(groupId)
  if (!el) return
  const maxScroll = el.scrollWidth - el.clientWidth
  if (maxScroll <= 0) {
    scrollProgress[groupId] = 100
    return
  }
  const ratio = (el.scrollLeft + el.clientWidth) / el.scrollWidth
  scrollProgress[groupId] = Math.min(100, Math.max(15, Math.round(ratio * 100)))
}

function scrollGallery(groupId: number, direction: -1 | 1) {
  const el = galleryRefs.get(groupId)
  if (!el) return
  el.scrollBy({ left: direction * 340, behavior: 'smooth' })
}

function buildSvgDoc(svg: string): string {
  return `<!DOCTYPE html><html><head><meta charset="utf-8"><style>html,body{margin:0;padding:0;width:100%;height:100%;display:flex;align-items:center;justify-content:center;background:#0a0a0c;overflow:hidden}svg{max-width:100%;max-height:100%;width:100%;height:100%;display:block}</style></head><body>${svg}</body></html>`
}

function openDetail(item: PelicanTestResult, group: PelicanShowcaseGroup) {
  activeItem.value = item
  activeGroupName.value = group.group_name
  detailViewMode.value = item.svg_content ? 'svg' : 'png'
}

function formatPlatformName(platform: string): string {
  const map: Record<string, string> = {
    openai: 'OpenAI',
    anthropic: 'Anthropic',
    gemini: 'Gemini',
    antigravity: 'Antigravity',
    grok: 'Grok'
  }
  return map[platform?.toLowerCase()] || platform || 'Unknown'
}

function formatEffort(effort: string): string {
  const map: Record<string, string> = {
    low: '低',
    medium: '中',
    high: '高',
    xhigh: '极高'
  }
  return map[effort.toLowerCase()] || effort
}

function formatRelativeTime(iso: string): string {
  const diffMs = Date.now() - new Date(iso).getTime()
  const mins = Math.max(1, Math.floor(diffMs / 60000))
  if (mins < 60) return `${mins} 分钟前`
  const hours = Math.floor(mins / 60)
  if (hours < 24) return `${hours} 小时前`
  return `${Math.floor(hours / 24)} 天前`
}

async function fetchShowcase(options: { silent?: boolean; retries?: number } = {}) {
  const { silent = false, retries = 0 } = options
  loading.value = true
  try {
    let lastErr: any = null
    for (let attempt = 0; attempt <= retries; attempt++) {
      try {
        const data = await pelicanAPI.getShowcase()
        showcaseGroups.value = (data.groups || []).map((g) => ({
          ...g,
          items: Array.isArray(g.items) ? g.items : []
        }))
        retentionPerGroup.value = data.retention_per_group || 20
        retentionDays.value = data.retention_days || 7
        return
      } catch (err: any) {
        lastErr = err
        if (attempt < retries) {
          await new Promise((resolve) => setTimeout(resolve, 800))
        }
      }
    }
    if (!silent) {
      appStore.showError(lastErr?.message || '加载鹈鹕测智数据失败')
    }
  } finally {
    loading.value = false
  }
}

async function handleRunGroup(groupId: number) {
  if (!isAdmin.value) return
  runningGroupId.value = groupId
  try {
    const res = await pelicanAPI.runGroupBenchmark(groupId)
    appStore.showSuccess(`抽测完成，共产生 ${res.count} 条结果`)
    await fetchShowcase({ silent: true, retries: 2 })
  } catch (err: any) {
    appStore.showError(err?.message || '触发抽测失败')
    await fetchShowcase({ silent: true, retries: 1 })
  } finally {
    runningGroupId.value = null
  }
}

async function handleToggleAccountStatus(disable: boolean) {
  if (!isAdmin.value || !activeItem.value) return
  togglingAccountStatus.value = true
  try {
    const res = await pelicanAPI.setResultAccountStatus(activeItem.value.id, disable)
    activeItem.value.account_status = res.account_status
    activeItem.value.disable = res.disable
    for (const group of showcaseGroups.value) {
      for (const item of group.items || []) {
        if (item.account_id === res.account_id) {
          item.account_status = res.account_status
        }
        if (item.id === res.result_id) {
          item.disable = res.disable
        }
      }
    }
    appStore.showSuccess(disable ? '已禁用该账号（标记降智）' : '已恢复该账号为正常状态')
  } catch (err: any) {
    appStore.showError(err?.message || '操作账号状态失败')
  } finally {
    togglingAccountStatus.value = false
  }
}

onMounted(() => {
  fetchShowcase()
})
</script>

<style scoped>
.pelican-gallery-strip {
  scrollbar-width: none;
}
.pelican-gallery-strip::-webkit-scrollbar {
  display: none;
}
</style>
