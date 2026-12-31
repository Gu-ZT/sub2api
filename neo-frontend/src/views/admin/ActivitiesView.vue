<template>
  <AppLayout>
    <TablePageLayout>
      <template #filters>
        <div class="flex flex-wrap items-center gap-3">
          <div class="w-40">
            <Select v-model="typeFilter" :options="typeFilterOptions" :searchable="false" @change="loadActivities" />
          </div>
          <div class="w-40">
            <Select v-model="statusFilter" :options="statusFilterOptions" :searchable="false" @change="loadActivities" />
          </div>
          <div class="flex flex-1 items-center justify-end gap-2">
            <button type="button" class="btn btn-secondary" :disabled="loading" @click="loadActivities">
              <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
            </button>
            <button type="button" class="btn btn-primary" @click="openCreateDialog">
              {{ t('activity.createActivity') }}
            </button>
          </div>
        </div>
      </template>

      <template #table>
        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-dark-700">
            <thead class="bg-gray-50 dark:bg-dark-800">
              <tr>
                <th class="px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                  {{ t('activity.admin.columns.name') }}
                </th>
                <th class="px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                  {{ t('activity.admin.columns.type') }}
                </th>
                <th class="px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                  {{ t('activity.admin.columns.status') }}
                </th>
                <th class="px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                  {{ t('activity.admin.columns.groups') }}
                </th>
                <th class="px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                  {{ t('activity.admin.columns.schedule') }}
                </th>
                <th class="px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                  {{ t('activity.admin.columns.summary') }}
                </th>
                <th class="px-4 py-3 text-right text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                  {{ t('activity.admin.columns.actions') }}
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-200 bg-white dark:divide-dark-700 dark:bg-dark-900">
              <tr v-if="loading">
                <td colspan="7" class="py-12 text-center">
                  <LoadingSpinner />
                </td>
              </tr>
              <tr v-else-if="activities.length === 0">
                <td colspan="7" class="py-12">
                  <EmptyState
                    :title="t('activity.empty.adminTitle')"
                    :description="t('activity.empty.adminDescription')"
                  />
                </td>
              </tr>
              <tr v-for="act in activities" :key="act.id" class="hover:bg-gray-50 dark:hover:bg-dark-800/60">
                <td class="px-4 py-3">
                  <div class="font-medium text-gray-900 dark:text-white">{{ act.name }}</div>
                  <div v-if="act.description" class="max-w-xs truncate text-xs text-gray-500 dark:text-gray-400">
                    {{ act.description }}
                  </div>
                </td>
                <td class="whitespace-nowrap px-4 py-3">
                  <span class="badge badge-primary">{{ t(`activity.types.${act.type}`) }}</span>
                </td>
                <td class="whitespace-nowrap px-4 py-3">
                  <span :class="['badge', statusBadgeClass(act.status)]">
                    {{ t(`activity.phase.${act.status === 'active' ? getPhase(act) : act.status}`) }}
                  </span>
                </td>
                <td class="px-4 py-3">
                  <div class="flex max-w-xs flex-wrap gap-1">
                    <span
                      v-for="gid in act.group_ids.slice(0, 3)"
                      :key="gid"
                      class="rounded bg-gray-100 px-1.5 py-0.5 text-xs text-gray-700 dark:bg-dark-700 dark:text-gray-200"
                    >
                      {{ getGroupName(gid) }}
                    </span>
                    <span v-if="act.group_ids.length > 3" class="text-xs text-gray-400">
                      +{{ act.group_ids.length - 3 }}
                    </span>
                  </div>
                </td>
                <td class="whitespace-nowrap px-4 py-3 text-xs text-gray-600 dark:text-gray-300">
                  <div>{{ formatDateTime(act.starts_at) }}</div>
                  <div class="text-gray-400">{{ formatDateTime(act.ends_at) }}</div>
                </td>
                <td class="px-4 py-3 text-xs text-gray-700 dark:text-gray-200">
                  {{ formatSummary(act) }}
                </td>
                <td class="whitespace-nowrap px-4 py-3 text-right">
                  <div class="inline-flex items-center gap-1.5">
                    <button
                      type="button"
                      class="btn btn-secondary btn-sm"
                      @click="openParticipationDialog(act)"
                    >
                      {{ t('activity.admin.actions.participation') }}
                    </button>
                    <button
                      v-if="act.type !== 'flash_discount'"
                      type="button"
                      class="btn btn-secondary btn-sm"
                      @click="openRewardsDialog(act)"
                    >
                      {{ t('activity.admin.actions.rewards') }}
                    </button>
                    <button
                      v-if="act.status === 'active'"
                      type="button"
                      class="btn btn-secondary btn-sm"
                      @click="promptSettle(act)"
                    >
                      {{ t('activity.admin.actions.settle') }}
                    </button>
                    <button
                      type="button"
                      class="btn btn-secondary btn-sm"
                      @click="openEditDialog(act)"
                    >
                      {{ t('activity.admin.actions.edit') }}
                    </button>
                    <button
                      type="button"
                      class="btn btn-danger btn-sm"
                      @click="promptDelete(act)"
                    >
                      {{ t('activity.admin.actions.delete') }}
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
    </TablePageLayout>

    <!-- 创建/编辑活动弹窗 -->
    <BaseDialog
      :show="formVisible"
      :title="editingActivity ? t('activity.editActivity') : t('activity.createActivity')"
      width="wide"
      @close="formVisible = false"
    >
      <form id="activity-admin-form" class="space-y-5" @submit.prevent="handleSave">
        <div
          v-if="isEditingSettled"
          class="rounded-lg bg-blue-50 p-3 text-sm text-blue-700 dark:bg-blue-900/20 dark:text-blue-300"
        >
          {{ t('activity.admin.form.settledEditHint') }}
        </div>

        <div class="grid gap-4 md:grid-cols-2">
          <div>
            <label class="input-label">{{ t('activity.admin.form.name') }}</label>
            <input
              v-model="form.name"
              type="text"
              maxlength="200"
              required
              class="input"
              :placeholder="t('activity.admin.form.namePlaceholder')"
            />
          </div>
          <div>
            <label class="input-label">{{ t('activity.admin.form.type') }}</label>
            <Select
              v-model="form.type"
              :options="typeOptions"
              :searchable="false"
              :disabled="isEditingSettled"
            />
          </div>
        </div>

        <div>
          <label class="input-label">{{ t('activity.admin.form.description') }}</label>
          <textarea
            v-model="form.description"
            rows="3"
            class="input"
            :placeholder="t('activity.admin.form.descriptionPlaceholder')"
          ></textarea>
        </div>

        <template v-if="!isEditingSettled">
          <div class="grid gap-4 md:grid-cols-3">
            <div>
              <label class="input-label">{{ t('activity.admin.form.startsAt') }}</label>
              <input v-model="form.starts_at_local" type="datetime-local" required class="input" />
            </div>
            <div>
              <label class="input-label">{{ t('activity.admin.form.endsAt') }}</label>
              <input v-model="form.ends_at_local" type="datetime-local" required class="input" />
            </div>
            <div>
              <label class="input-label">{{ t('activity.admin.form.status') }}</label>
              <Select v-model="form.status" :options="statusOptions" :searchable="false" />
            </div>
          </div>

          <!-- 分组选择（抽奖 & 用量排名） -->
          <div v-if="form.type === 'lottery' || form.type === 'usage_ranking'" class="space-y-2">
            <label class="input-label">{{ t('activity.admin.form.groups') }}</label>
            <div class="grid max-h-52 gap-2 overflow-y-auto rounded-xl border border-gray-200 p-3 sm:grid-cols-2 dark:border-dark-600">
              <label
                v-for="g in groups"
                :key="g.id"
                class="flex cursor-pointer items-center gap-2 rounded-lg border border-gray-200 px-3 py-2 text-sm hover:bg-gray-50 dark:border-dark-600 dark:hover:bg-dark-700"
              >
                <input
                  type="checkbox"
                  :checked="form.group_ids.includes(g.id)"
                  class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                  @change="toggleGroup(g.id)"
                />
                <PlatformIcon :platform="g.platform" size="xs" />
                <span class="truncate font-medium text-gray-800 dark:text-gray-100">{{ g.name }}</span>
                <span class="ml-auto text-xs text-gray-400">{{ g.rate_multiplier }}x</span>
              </label>
            </div>
          </div>

          <!-- 抽奖活动专属配置 -->
          <div v-if="form.type === 'lottery'" class="space-y-4 rounded-xl border border-gray-200 p-4 dark:border-dark-600">
            <div>
              <label class="input-label mb-2">{{ t('activity.admin.form.lotteryMode') }}</label>
              <ToggleButtonGroup
                :model-value="form.lottery_mode"
                :options="lotteryModeOptions"
                :allow-empty="false"
                orientation="horizontal"
                :label="t('activity.admin.form.lotteryMode')"
                @update:model-value="handleLotteryModeChange"
              />
            </div>

            <div v-if="form.lottery_mode === 'random_pool'" class="space-y-2">
              <div class="grid gap-4 md:grid-cols-2">
                <div>
                  <label class="input-label">{{ t('activity.admin.form.winnerCount') }}</label>
                  <input v-model.number="form.winner_count" type="number" min="1" step="1" class="input" />
                </div>
                <div>
                  <label class="input-label">{{ t('activity.admin.form.totalAmount') }}</label>
                  <input v-model.number="form.total_amount" type="number" min="0.01" step="0.01" class="input" />
                </div>
                <div>
                  <label class="input-label">{{ t('activity.admin.form.fluctuation') }}</label>
                  <input
                    v-model.number="form.fluctuation"
                    type="number"
                    min="0"
                    max="0.9999"
                    step="any"
                    class="input"
                  />
                </div>
                <div>
                  <label class="input-label">{{ t('activity.admin.form.minAmount') }}</label>
                  <input
                    v-model.number="form.min_amount"
                    type="number"
                    min="0.01"
                    step="0.01"
                    class="input"
                  />
                </div>
              </div>
              <p class="text-xs text-gray-500 dark:text-gray-400">
                {{ t('activity.admin.form.fluctuationHint') }}
              </p>
            </div>

            <div v-else-if="form.lottery_mode === 'fixed_amount'" class="grid gap-4 md:grid-cols-2">
              <div>
                <label class="input-label">{{ t('activity.admin.form.winnerCount') }}</label>
                <input v-model.number="form.winner_count" type="number" min="1" step="1" class="input" />
              </div>
              <div>
                <label class="input-label">{{ t('activity.admin.form.fixedAmount') }}</label>
                <input v-model.number="form.fixed_amount" type="number" min="0.01" step="0.01" class="input" />
              </div>
            </div>

            <div v-else class="space-y-3">
              <div class="flex items-center justify-between">
                <label class="input-label mb-0">{{ t('activity.admin.form.prizeTiers') }}</label>
                <button type="button" class="btn btn-secondary btn-sm" @click="addTier">
                  {{ t('activity.admin.form.addTier') }}
                </button>
              </div>
              <div v-for="(tier, idx) in form.prize_tiers" :key="idx" class="grid gap-2 md:grid-cols-12">
                <input
                  v-model="tier.name"
                  type="text"
                  class="input md:col-span-5"
                  :placeholder="t('activity.admin.form.tierName')"
                />
                <input
                  v-model.number="tier.count"
                  type="number"
                  min="1"
                  step="1"
                  class="input md:col-span-3"
                  :placeholder="t('activity.admin.form.tierCount')"
                />
                <input
                  v-model.number="tier.amount"
                  type="number"
                  min="0.01"
                  step="0.01"
                  class="input md:col-span-3"
                  :placeholder="t('activity.admin.form.tierAmount')"
                />
                <button
                  type="button"
                  class="btn btn-secondary md:col-span-1"
                  :disabled="form.prize_tiers.length <= 1"
                  @click="removeTier(idx)"
                >
                  ×
                </button>
              </div>
            </div>
          </div>

          <!-- 用量排名专属配置 -->
          <div v-if="form.type === 'usage_ranking'" class="space-y-3 rounded-xl border border-gray-200 p-4 dark:border-dark-600">
            <div class="flex items-center justify-between">
              <label class="input-label mb-0">{{ t('activity.admin.form.prizeTiers') }}</label>
              <button type="button" class="btn btn-secondary btn-sm" @click="addTier">
                {{ t('activity.admin.form.addTier') }}
              </button>
            </div>
            <div v-for="(tier, idx) in form.prize_tiers" :key="idx" class="grid gap-2 md:grid-cols-12">
              <input
                v-model="tier.name"
                type="text"
                class="input md:col-span-5"
                :placeholder="t('activity.admin.form.tierName')"
              />
              <input
                v-model.number="tier.count"
                type="number"
                min="1"
                step="1"
                class="input md:col-span-3"
                :placeholder="t('activity.admin.form.tierCount')"
              />
              <input
                v-model.number="tier.amount"
                type="number"
                min="0.01"
                step="0.01"
                class="input md:col-span-3"
                :placeholder="t('activity.admin.form.tierAmount')"
              />
              <button
                type="button"
                class="btn btn-secondary md:col-span-1"
                :disabled="form.prize_tiers.length <= 1"
                @click="removeTier(idx)"
              >
                ×
              </button>
            </div>
          </div>

          <!-- 限时折扣专属配置 -->
          <div v-if="form.type === 'flash_discount'" class="space-y-3 rounded-xl border border-gray-200 p-4 dark:border-dark-600">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div>
                <label class="input-label mb-0">{{ t('activity.admin.form.groupDiscounts') }}</label>
                <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
                  {{ t('activity.admin.form.multiplierHint') }}
                </p>
              </div>
              <div class="flex items-center gap-2">
                <input
                  v-model="bulkMultiplier"
                  type="number"
                  min="0.01"
                  step="0.01"
                  class="input w-28"
                  :placeholder="t('activity.admin.form.applyAllMultiplier')"
                />
                <button type="button" class="btn btn-secondary btn-sm" @click="applyBulkMultiplier">
                  {{ t('activity.admin.form.applyAll') }}
                </button>
              </div>
            </div>
            <div class="grid max-h-64 gap-2 overflow-y-auto sm:grid-cols-2">
              <div
                v-for="g in groups"
                :key="g.id"
                class="flex items-center gap-2 rounded-lg border border-gray-200 px-3 py-2 dark:border-dark-600"
              >
                <input
                  type="checkbox"
                  :checked="form.group_ids.includes(g.id)"
                  class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                  @change="toggleGroup(g.id)"
                />
                <PlatformIcon :platform="g.platform" size="xs" />
                <div class="min-w-0 flex-1">
                  <p class="truncate text-sm font-medium text-gray-800 dark:text-gray-100">{{ g.name }}</p>
                  <p class="text-[11px] text-gray-400">{{ g.rate_multiplier }}x</p>
                </div>
                <input
                  v-model="discountMultiplierMap[g.id]"
                  type="number"
                  min="0.01"
                  step="0.01"
                  class="input w-20 py-1 text-sm"
                  placeholder="0.8"
                  :disabled="!form.group_ids.includes(g.id)"
                />
              </div>
            </div>
          </div>
        </template>
      </form>

      <template #footer>
        <div class="flex justify-end gap-3">
          <button type="button" class="btn btn-secondary" @click="formVisible = false">
            {{ t('common.cancel') }}
          </button>
          <button type="submit" form="activity-admin-form" class="btn btn-primary" :disabled="saving">
            {{ t('common.save') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- 参与情况与用量弹窗 -->
    <BaseDialog
      :show="participationVisible"
      :title="participationActivity ? `${t('activity.admin.participation.title')} - ${participationActivity.name}` : t('activity.admin.participation.title')"
      width="wide"
      @close="participationVisible = false"
    >
      <div v-if="participationLoading" class="flex justify-center py-10">
        <LoadingSpinner />
      </div>
      <div v-else-if="participationData" class="space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="grid flex-1 grid-cols-2 gap-3 sm:max-w-md">
            <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-800">
              <p class="text-xs text-gray-500">{{ t('activity.admin.participation.participantCount') }}</p>
              <p class="mt-1 text-lg font-semibold text-gray-900 dark:text-white">
                {{ participationData.participant_count }}
              </p>
            </div>
            <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-800">
              <p class="text-xs text-gray-500">{{ t('activity.admin.participation.totalUsage') }}</p>
              <p class="mt-1 text-lg font-semibold text-primary-600 dark:text-primary-400">
                ${{ (participationData.total_usage_cost ?? 0).toFixed(4) }}
              </p>
            </div>
          </div>
          <button
            type="button"
            class="btn btn-secondary btn-sm"
            :disabled="participationLoading"
            @click="refreshParticipation"
          >
            {{ t('activity.detail.refreshParticipation') }}
          </button>
        </div>

        <div
          v-if="participationData.participants.length === 0"
          class="py-10 text-center text-sm text-gray-500 dark:text-gray-400"
        >
          {{ t('activity.admin.participation.empty') }}
        </div>
        <template v-else>
          <div class="max-h-96 overflow-x-auto overflow-y-auto">
            <table class="min-w-full divide-y divide-gray-200 dark:divide-dark-700">
              <thead class="bg-gray-50 dark:bg-dark-800">
                <tr>
                  <th class="px-3 py-2 text-left text-xs font-medium text-gray-500">
                    {{ t('activity.admin.participation.rank') }}
                  </th>
                  <th class="px-3 py-2 text-left text-xs font-medium text-gray-500">
                    {{ t('activity.admin.participation.user') }}
                  </th>
                  <th class="px-3 py-2 text-right text-xs font-medium text-gray-500">
                    {{ t('activity.admin.participation.usage') }}
                  </th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-200 dark:divide-dark-700">
                <tr
                  v-for="(p, idx) in participationData.participants"
                  :key="`${p.rank || idx}-${p.username}-${idx}`"
                  :class="getParticipationRowClass(idx)"
                >
                  <td class="px-3 py-2 text-sm text-gray-900 dark:text-white">
                    <div class="inline-flex items-center gap-2">
                      <span
                        v-if="idx < 3"
                        :class="[
                          'inline-flex h-5 w-5 shrink-0 items-center justify-center rounded-full text-xs font-bold',
                          podiumBadgeClass((idx + 1) as 1 | 2 | 3)
                        ]"
                      >
                        {{ idx + 1 }}
                      </span>
                      <span v-else class="inline-block w-5 text-center text-xs text-gray-500">
                        {{ p.rank || idx + 1 }}
                      </span>
                      <span
                        v-if="idx < 3"
                        :class="[
                          'rounded px-1.5 py-0.5 text-[11px] font-semibold',
                          podiumTagClass((idx + 1) as 1 | 2 | 3)
                        ]"
                      >
                        {{ getPodiumLabel((idx + 1) as 1 | 2 | 3) }}
                      </span>
                    </div>
                  </td>
                  <td class="px-3 py-2">
                    <div class="flex items-center gap-2">
                      <img
                        v-if="p.avatar_url"
                        :src="p.avatar_url"
                        :alt="p.username"
                        class="h-6 w-6 rounded-full object-cover"
                      />
                      <span class="text-sm text-gray-800 dark:text-gray-200">{{ p.username }}</span>
                    </div>
                  </td>
                  <td
                    :class="[
                      'px-3 py-2 text-right text-sm font-semibold',
                      idx < 3
                        ? podiumAmountClass((idx + 1) as 1 | 2 | 3)
                        : 'text-gray-700 dark:text-gray-200'
                    ]"
                  >
                    ${{ (p.usage_cost ?? 0).toFixed(4) }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <p
            v-if="participationData.participants.length < participationData.participant_count"
            class="text-center text-xs text-gray-400 dark:text-gray-500"
          >
            {{
              t('activity.detail.truncatedHint', {
                shown: participationData.participants.length,
                total: participationData.participant_count
              })
            }}
          </p>
        </template>
      </div>
    </BaseDialog>

    <!-- 奖励明细弹窗 -->
    <BaseDialog
      :show="rewardsVisible"
      :title="rewardsActivity ? `${t('activity.admin.rewards.title')} - ${rewardsActivity.name}` : t('activity.admin.rewards.title')"
      width="wide"
      @close="rewardsVisible = false"
    >
      <div v-if="rewardsLoading" class="flex justify-center py-10">
        <LoadingSpinner />
      </div>
      <div v-else class="space-y-4">
        <div
          v-if="rewardsActivity?.settlement_summary"
          class="grid grid-cols-2 gap-3 sm:grid-cols-5"
        >
          <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-800">
            <p class="text-xs text-gray-500">{{ t('activity.admin.rewards.activeUsers') }}</p>
            <p class="mt-1 text-lg font-semibold text-gray-900 dark:text-white">
              {{ rewardsActivity.settlement_summary.active_user_count }}
            </p>
          </div>
          <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-800">
            <p class="text-xs text-gray-500">{{ t('activity.admin.rewards.winners') }}</p>
            <p class="mt-1 text-lg font-semibold text-gray-900 dark:text-white">
              {{ rewardsActivity.settlement_summary.winner_count }}
            </p>
          </div>
          <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-800">
            <p class="text-xs text-gray-500">{{ t('activity.admin.rewards.paidCount') }}</p>
            <p class="mt-1 text-lg font-semibold text-green-600 dark:text-green-400">
              {{ rewardsActivity.settlement_summary.paid_count }}
            </p>
          </div>
          <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-800">
            <p class="text-xs text-gray-500">{{ t('activity.admin.rewards.failedCount') }}</p>
            <p class="mt-1 text-lg font-semibold text-red-600 dark:text-red-400">
              {{ rewardsActivity.settlement_summary.failed_count }}
            </p>
          </div>
          <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-800">
            <p class="text-xs text-gray-500">{{ t('activity.admin.rewards.totalPaid') }}</p>
            <p class="mt-1 text-lg font-semibold text-primary-600 dark:text-primary-400">
              ${{ rewardsActivity.settlement_summary.total_paid_amount.toFixed(2) }}
            </p>
          </div>
        </div>

        <div v-if="hasFailedRewards" class="flex justify-end">
          <button type="button" class="btn btn-primary btn-sm" :disabled="retrying" @click="handleRetryRewards">
            {{ t('activity.admin.actions.retry') }}
          </button>
        </div>

        <div v-if="rewards.length === 0" class="py-10 text-center text-sm text-gray-500 dark:text-gray-400">
          {{ t('activity.admin.rewards.empty') }}
        </div>
        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-dark-700">
            <thead class="bg-gray-50 dark:bg-dark-800">
              <tr>
                <th class="px-3 py-2 text-left text-xs font-medium text-gray-500">{{ t('activity.admin.rewards.tier') }}</th>
                <th class="px-3 py-2 text-left text-xs font-medium text-gray-500">{{ t('activity.admin.rewards.user') }}</th>
                <th class="px-3 py-2 text-right text-xs font-medium text-gray-500">{{ t('activity.admin.rewards.usage') }}</th>
                <th class="px-3 py-2 text-right text-xs font-medium text-gray-500">{{ t('activity.admin.rewards.amount') }}</th>
                <th class="px-3 py-2 text-left text-xs font-medium text-gray-500">{{ t('activity.admin.rewards.status') }}</th>
                <th class="px-3 py-2 text-left text-xs font-medium text-gray-500">{{ t('activity.admin.rewards.error') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-200 dark:divide-dark-700">
              <tr
                v-for="(rw, idx) in displayedRewards"
                :key="rw.id"
                :class="getRewardRowClass(rw, idx)"
              >
                <td class="px-3 py-2 text-sm text-gray-900 dark:text-white">
                  <div class="inline-flex items-center gap-2">
                    <span
                      v-if="getRewardPodiumRank(rw, idx)"
                      :class="['inline-flex h-5 w-5 shrink-0 items-center justify-center rounded-full text-xs font-bold', podiumBadgeClass(getRewardPodiumRank(rw, idx)!)]"
                    >
                      {{ getRewardPodiumRank(rw, idx) }}
                    </span>
                    <span class="font-medium">
                      {{
                        rw.tier_name ||
                        t('activity.detail.winnerRank', {
                          rank: isRandomPoolRewards ? idx + 1 : rw.rank
                        })
                      }}
                    </span>
                    <span
                      v-if="getRewardPodiumRank(rw, idx)"
                      :class="['rounded px-1.5 py-0.5 text-[11px] font-semibold', podiumTagClass(getRewardPodiumRank(rw, idx)!)]"
                    >
                      {{ getPodiumLabel(getRewardPodiumRank(rw, idx)!) }}
                    </span>
                  </div>
                </td>
                <td class="px-3 py-2">
                  <div class="flex items-center gap-2">
                    <img
                      v-if="rw.avatar_url"
                      :src="rw.avatar_url"
                      :alt="rw.username"
                      class="h-6 w-6 rounded-full object-cover"
                    />
                    <span class="text-sm text-gray-800 dark:text-gray-200">
                      {{ rw.username || `#${rw.user_id}` }}
                    </span>
                  </div>
                </td>
                <td class="px-3 py-2 text-right text-sm text-gray-600 dark:text-gray-300">
                  ${{ rw.usage_cost.toFixed(4) }}
                </td>
                <td
                  :class="[
                    'px-3 py-2 text-right text-sm font-semibold',
                    getRewardPodiumRank(rw, idx)
                      ? podiumAmountClass(getRewardPodiumRank(rw, idx)!)
                      : 'text-green-600 dark:text-green-400'
                  ]"
                >
                  ${{ rw.amount.toFixed(2) }}
                </td>
                <td class="px-3 py-2">
                  <span
                    :class="[
                      'badge',
                      rw.status === 'paid'
                        ? 'badge-success'
                        : rw.status === 'failed'
                          ? 'badge-danger'
                          : 'badge-gray'
                    ]"
                  >
                    {{
                      rw.status === 'paid'
                        ? t('activity.admin.rewards.statusPaid')
                        : rw.status === 'failed'
                          ? t('activity.admin.rewards.statusFailed')
                          : t('activity.admin.rewards.statusPending')
                    }}
                  </span>
                </td>
                <td class="px-3 py-2 text-xs text-red-500">{{ rw.error_message || '-' }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </BaseDialog>

    <ConfirmDialog
      :show="deleteVisible"
      :title="t('activity.admin.actions.delete')"
      :message="t('activity.admin.confirmDelete', { name: pendingTarget?.name || '' })"
      :confirm-text="t('common.delete')"
      :cancel-text="t('common.cancel')"
      danger
      @confirm="confirmDelete"
      @cancel="deleteVisible = false"
    />

    <ConfirmDialog
      :show="settleVisible"
      :title="t('activity.admin.actions.settle')"
      :message="t('activity.admin.confirmSettle', { name: pendingTarget?.name || '' })"
      :confirm-text="t('activity.admin.actions.settle')"
      :cancel-text="t('common.cancel')"
      @confirm="confirmSettle"
      @cancel="settleVisible = false"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ToggleButtonGroup, type SelectionOption, type SelectionValue } from '@dsh-plugin/dsh-ui-components-vue'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import { adminActivityAPI } from '@/api/activity'
import { formatDateTime } from '@/utils/format'
import { getActivityPhase } from '@/utils/activityProgress'
import type { Group } from '@/types'
import type {
  Activity,
  ActivityLotteryMode,
  ActivityPrizeTier,
  ActivityReward,
  ActivityStatus,
  ActivityType,
  ActivityWritePayload,
  PublicActivityParticipation
} from '@/types/activity'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Icon from '@/components/icons/Icon.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import Select from '@/components/common/Select.vue'

const { t } = useI18n()
const appStore = useAppStore()

const activities = ref<Activity[]>([])
const groups = ref<Group[]>([])
const loading = ref(false)
const saving = ref(false)
const typeFilter = ref('')
const statusFilter = ref('')

const formVisible = ref(false)
const editingActivity = ref<Activity | null>(null)
const bulkMultiplier = ref('0.8')
const discountMultiplierMap = reactive<Record<number, string>>({})

const participationVisible = ref(false)
const participationLoading = ref(false)
const participationActivity = ref<Activity | null>(null)
const participationData = ref<PublicActivityParticipation | null>(null)

const rewardsVisible = ref(false)
const rewardsLoading = ref(false)
const retrying = ref(false)
const rewardsActivity = ref<Activity | null>(null)
const rewards = ref<ActivityReward[]>([])

const deleteVisible = ref(false)
const settleVisible = ref(false)
const pendingTarget = ref<Activity | null>(null)

const defaultTiers = (): ActivityPrizeTier[] => [
  { rank: 1, name: t('activity.admin.form.defaultTier1'), count: 1, amount: 100 },
  { rank: 2, name: t('activity.admin.form.defaultTier2'), count: 2, amount: 50 },
  { rank: 3, name: t('activity.admin.form.defaultTier3'), count: 3, amount: 20 }
]

const toDatetimeLocal = (date: Date): string => {
  const pad = (v: number) => String(v).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

const form = reactive({
  name: '',
  description: '',
  type: 'lottery' as ActivityType,
  status: 'active' as 'active' | 'disabled',
  group_ids: [] as number[],
  starts_at_local: '',
  ends_at_local: '',
  lottery_mode: 'random_pool' as ActivityLotteryMode,
  winner_count: 5,
  total_amount: 100,
  fluctuation: 0.5,
  min_amount: 0.01,
  fixed_amount: 20,
  prize_tiers: defaultTiers()
})

const isEditingSettled = computed(
  () => editingActivity.value?.status === 'settled' || editingActivity.value?.status === 'settling'
)

const hasFailedRewards = computed(() => rewards.value.some((rw) => rw.status === 'failed'))

const isRandomPoolRewards = computed(
  () =>
    rewardsActivity.value?.type === 'lottery' &&
    rewardsActivity.value?.config.lottery_mode === 'random_pool'
)

const displayedRewards = computed(() => {
  if (!isRandomPoolRewards.value) {
    return rewards.value
  }
  return [...rewards.value].sort((a, b) => b.amount - a.amount)
})

const getRewardPodiumRank = (rw: ActivityReward, idx: number): 1 | 2 | 3 | null => {
  if (!rewardsActivity.value) {
    return null
  }
  if (
    rewardsActivity.value.type === 'lottery' &&
    rewardsActivity.value.config.lottery_mode === 'fixed_amount'
  ) {
    return null
  }
  const rank = isRandomPoolRewards.value ? idx + 1 : rw.rank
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

const podiumBadgeClass = (rank: 1 | 2 | 3): string => {
  if (rank === 1) {
    return 'bg-amber-400 text-amber-950 shadow-sm dark:bg-amber-500 dark:text-amber-950'
  }
  if (rank === 2) {
    return 'bg-slate-300 text-slate-900 shadow-sm dark:bg-slate-400 dark:text-slate-950'
  }
  return 'bg-orange-400 text-orange-950 shadow-sm dark:bg-orange-500 dark:text-orange-950'
}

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

const getRewardRowClass = (rw: ActivityReward, idx: number): string => {
  const rank = getRewardPodiumRank(rw, idx)
  if (rank === 1) {
    return 'bg-amber-50/70 dark:bg-amber-950/30'
  }
  if (rank === 2) {
    return 'bg-slate-50/90 dark:bg-slate-800/40'
  }
  if (rank === 3) {
    return 'bg-orange-50/60 dark:bg-orange-950/25'
  }
  return ''
}

const typeFilterOptions = computed(() => [
  { value: '', label: t('activity.types.all') },
  { value: 'lottery', label: t('activity.types.lottery') },
  { value: 'usage_ranking', label: t('activity.types.usage_ranking') },
  { value: 'flash_discount', label: t('activity.types.flash_discount') }
])

const statusFilterOptions = computed(() => [
  { value: '', label: t('activity.phase.all') },
  { value: 'active', label: t('activity.admin.form.enabled') },
  { value: 'disabled', label: t('activity.phase.disabled') },
  { value: 'settled', label: t('activity.phase.settled') }
])

const typeOptions = computed(() => [
  { value: 'lottery', label: t('activity.types.lottery') },
  { value: 'usage_ranking', label: t('activity.types.usage_ranking') },
  { value: 'flash_discount', label: t('activity.types.flash_discount') }
])

const statusOptions = computed(() => [
  { value: 'active', label: t('activity.admin.form.enabled') },
  { value: 'disabled', label: t('activity.admin.form.disabled') }
])

const lotteryModeOptions = computed<SelectionOption[]>(() => [
  { value: 'random_pool', label: t('activity.lotteryModes.random_pool') },
  { value: 'fixed_amount', label: t('activity.lotteryModes.fixed_amount') },
  { value: 'tiered', label: t('activity.lotteryModes.tiered') }
])

const handleLotteryModeChange = (value: SelectionValue) => {
  if (value === 'random_pool' || value === 'fixed_amount' || value === 'tiered') {
    form.lottery_mode = value
  }
}

const getGroupName = (groupId: number): string => {
  const g = groups.value.find((item) => item.id === groupId)
  return g ? g.name : `#${groupId}`
}

const getPhase = (act: Activity) => getActivityPhase(act.starts_at, act.ends_at, act.status)

const statusBadgeClass = (status: ActivityStatus): string => {
  if (status === 'active') {
    return 'badge-success'
  }
  if (status === 'settling') {
    return 'badge-warning'
  }
  if (status === 'disabled') {
    return 'badge-danger'
  }
  return 'badge-gray'
}

const formatSummary = (act: Activity): string => {
  if (act.type === 'lottery') {
    if (act.config.lottery_mode === 'random_pool') {
      return t('activity.card.poolHighlight', {
        amount: act.config.total_amount || 0,
        count: act.config.winner_count || 0
      })
    }
    if (act.config.lottery_mode === 'fixed_amount') {
      return t('activity.card.fixedHighlight', {
        amount: act.config.fixed_amount || 0,
        count: act.config.winner_count || 0
      })
    }
    const tiers = act.config.prize_tiers || []
    return t('activity.card.tieredHighlight', {
      tiers: tiers.length,
      count: tiers.reduce((s, item) => s + item.count, 0)
    })
  }
  if (act.type === 'usage_ranking') {
    const tiers = act.config.prize_tiers || []
    return t('activity.card.tieredHighlight', {
      tiers: tiers.length,
      count: tiers.reduce((s, item) => s + item.count, 0)
    })
  }
  return (act.config.group_discounts || [])
    .map((d) => `${getGroupName(d.group_id)}: ${d.multiplier}x`)
    .join(', ')
}

const resetForm = () => {
  const now = new Date()
  const nextDay = new Date(now.getTime() + 24 * 60 * 60 * 1000)
  form.name = ''
  form.description = ''
  form.type = 'lottery'
  form.status = 'active'
  form.group_ids = []
  form.starts_at_local = toDatetimeLocal(now)
  form.ends_at_local = toDatetimeLocal(nextDay)
  form.lottery_mode = 'random_pool'
  form.winner_count = 5
  form.total_amount = 100
  form.fluctuation = 0.5
  form.min_amount = 0.01
  form.fixed_amount = 20
  form.prize_tiers = defaultTiers()
  for (const key of Object.keys(discountMultiplierMap)) {
    delete discountMultiplierMap[Number(key)]
  }
}

const openCreateDialog = () => {
  editingActivity.value = null
  resetForm()
  formVisible.value = true
}

const openEditDialog = (act: Activity) => {
  editingActivity.value = act
  resetForm()
  form.name = act.name
  form.description = act.description
  form.type = act.type
  form.status = act.status === 'disabled' ? 'disabled' : 'active'
  form.group_ids = [...act.group_ids]
  form.starts_at_local = toDatetimeLocal(new Date(act.starts_at))
  form.ends_at_local = toDatetimeLocal(new Date(act.ends_at))
  if (act.config.lottery_mode) {
    form.lottery_mode = act.config.lottery_mode
  }
  if (act.config.winner_count) {
    form.winner_count = act.config.winner_count
  }
  if (act.config.total_amount) {
    form.total_amount = act.config.total_amount
  }
  if (typeof act.config.fluctuation === 'number') {
    form.fluctuation = act.config.fluctuation
  }
  if (typeof act.config.min_amount === 'number' && act.config.min_amount > 0) {
    form.min_amount = act.config.min_amount
  }
  if (act.config.fixed_amount) {
    form.fixed_amount = act.config.fixed_amount
  }
  if (act.config.prize_tiers && act.config.prize_tiers.length > 0) {
    form.prize_tiers = act.config.prize_tiers.map((tier) => ({ ...tier }))
  }
  for (const gd of act.config.group_discounts || []) {
    discountMultiplierMap[gd.group_id] = String(gd.multiplier)
  }
  formVisible.value = true
}

const toggleGroup = (groupId: number) => {
  const idx = form.group_ids.indexOf(groupId)
  if (idx > -1) {
    form.group_ids.splice(idx, 1)
    return
  }
  form.group_ids.push(groupId)
  if (!discountMultiplierMap[groupId]) {
    discountMultiplierMap[groupId] = bulkMultiplier.value || '0.8'
  }
}

const applyBulkMultiplier = () => {
  const num = Number(bulkMultiplier.value)
  if (!Number.isFinite(num) || num <= 0) {
    return
  }
  for (const gid of form.group_ids) {
    discountMultiplierMap[gid] = String(num)
  }
}

const addTier = () => {
  const nextRank = form.prize_tiers.length + 1
  form.prize_tiers.push({
    rank: nextRank,
    name: t('activity.admin.form.tierNameTemplate', { rank: nextRank }),
    count: 1,
    amount: 10
  })
}

const removeTier = (idx: number) => {
  if (form.prize_tiers.length <= 1) {
    return
  }
  form.prize_tiers.splice(idx, 1)
}

const handleSave = async () => {
  if (!form.name.trim()) {
    appStore.showError(t('activity.admin.validationName'))
    return
  }

  let payload: ActivityWritePayload
  if (isEditingSettled.value && editingActivity.value) {
    payload = {
      name: form.name.trim(),
      description: form.description.trim(),
      type: editingActivity.value.type,
      status: 'active',
      group_ids: editingActivity.value.group_ids,
      starts_at: editingActivity.value.starts_at,
      ends_at: editingActivity.value.ends_at,
      config: editingActivity.value.config
    }
  } else {
    const startDate = new Date(form.starts_at_local)
    const endDate = new Date(form.ends_at_local)
    if (Number.isNaN(startDate.getTime()) || Number.isNaN(endDate.getTime()) || endDate <= startDate) {
      appStore.showError(t('activity.admin.validationTime'))
      return
    }
    if (form.group_ids.length === 0) {
      appStore.showError(t('activity.admin.validationGroups'))
      return
    }

    const config: ActivityWritePayload['config'] = {}
    if (form.type === 'lottery') {
      config.lottery_mode = form.lottery_mode
      if (form.lottery_mode === 'random_pool') {
        const xInt = Math.round(form.fluctuation * 10000)
        if (
          !Number.isFinite(form.fluctuation) ||
          form.fluctuation < 0 ||
          form.fluctuation >= 1 ||
          xInt >= 10000
        ) {
          appStore.showError(t('activity.admin.validationFluctuation'))
          return
        }
        const minCents = Math.round(form.min_amount * 100)
        const totalCents = Math.round(form.total_amount * 100)
        if (
          !Number.isFinite(form.min_amount) ||
          minCents < 1 ||
          minCents * form.winner_count > totalCents
        ) {
          appStore.showError(t('activity.admin.validationMinAmount'))
          return
        }
        config.winner_count = form.winner_count
        config.total_amount = form.total_amount
        config.fluctuation = xInt / 10000
        config.min_amount = minCents / 100
      } else if (form.lottery_mode === 'fixed_amount') {
        config.winner_count = form.winner_count
        config.fixed_amount = form.fixed_amount
      } else {
        config.prize_tiers = form.prize_tiers.map((tier, idx) => ({
          rank: idx + 1,
          name: tier.name.trim(),
          count: tier.count,
          amount: tier.amount
        }))
      }
    } else if (form.type === 'usage_ranking') {
      config.prize_tiers = form.prize_tiers.map((tier, idx) => ({
        rank: idx + 1,
        name: tier.name.trim(),
        count: tier.count,
        amount: tier.amount
      }))
    } else {
      const discounts = []
      for (const gid of form.group_ids) {
        const mult = Number(discountMultiplierMap[gid])
        if (!Number.isFinite(mult) || mult <= 0) {
          appStore.showError(t('activity.admin.validationDiscount'))
          return
        }
        discounts.push({ group_id: gid, multiplier: mult })
      }
      config.group_discounts = discounts
    }

    payload = {
      name: form.name.trim(),
      description: form.description.trim(),
      type: form.type,
      status: form.status,
      group_ids: [...form.group_ids],
      starts_at: startDate.toISOString(),
      ends_at: endDate.toISOString(),
      config
    }
  }

  saving.value = true
  try {
    if (editingActivity.value) {
      await adminActivityAPI.update(editingActivity.value.id, payload)
      appStore.showSuccess(t('activity.admin.updated'))
    } else {
      await adminActivityAPI.create(payload)
      appStore.showSuccess(t('activity.admin.created'))
    }
    formVisible.value = false
    await loadActivities()
  } catch (error: any) {
    appStore.showError(error?.message || t('activity.saveFailed'))
  } finally {
    saving.value = false
  }
}

const promptDelete = (act: Activity) => {
  pendingTarget.value = act
  deleteVisible.value = true
}

const confirmDelete = async () => {
  if (!pendingTarget.value) {
    return
  }
  try {
    await adminActivityAPI.delete(pendingTarget.value.id)
    appStore.showSuccess(t('activity.admin.deleted'))
    deleteVisible.value = false
    pendingTarget.value = null
    await loadActivities()
  } catch (error: any) {
    appStore.showError(error?.message || t('activity.deleteFailed'))
  }
}

const promptSettle = (act: Activity) => {
  pendingTarget.value = act
  settleVisible.value = true
}

const confirmSettle = async () => {
  if (!pendingTarget.value) {
    return
  }
  try {
    await adminActivityAPI.settle(pendingTarget.value.id)
    appStore.showSuccess(t('activity.admin.settled'))
    settleVisible.value = false
    pendingTarget.value = null
    await loadActivities()
  } catch (error: any) {
    appStore.showError(error?.message || t('activity.settleFailed'))
  }
}

const getParticipationRowClass = (idx: number): string => {
  if (idx === 0) {
    return 'bg-amber-50/70 dark:bg-amber-950/30'
  }
  if (idx === 1) {
    return 'bg-slate-50/90 dark:bg-slate-800/40'
  }
  if (idx === 2) {
    return 'bg-orange-50/60 dark:bg-orange-950/25'
  }
  return ''
}

const openParticipationDialog = async (act: Activity) => {
  participationActivity.value = act
  participationVisible.value = true
  await refreshParticipation()
}

const refreshParticipation = async () => {
  if (!participationActivity.value) {
    return
  }
  participationLoading.value = true
  try {
    participationData.value = await adminActivityAPI.getParticipation(participationActivity.value.id)
  } catch (error: any) {
    appStore.showError(error?.message || t('activity.loadFailed'))
  } finally {
    participationLoading.value = false
  }
}

const openRewardsDialog = async (act: Activity) => {
  rewardsActivity.value = act
  rewardsVisible.value = true
  rewardsLoading.value = true
  try {
    rewards.value = await adminActivityAPI.listRewards(act.id)
  } catch (error: any) {
    appStore.showError(error?.message || t('activity.loadFailed'))
  } finally {
    rewardsLoading.value = false
  }
}

const handleRetryRewards = async () => {
  if (!rewardsActivity.value) {
    return
  }
  retrying.value = true
  try {
    rewardsActivity.value = await adminActivityAPI.retryRewards(rewardsActivity.value.id)
    rewards.value = await adminActivityAPI.listRewards(rewardsActivity.value.id)
    appStore.showSuccess(t('activity.admin.retried'))
    await loadActivities()
  } catch (error: any) {
    appStore.showError(error?.message || t('activity.settleFailed'))
  } finally {
    retrying.value = false
  }
}

const loadActivities = async () => {
  loading.value = true
  try {
    activities.value = await adminActivityAPI.list({
      type: (typeFilter.value || undefined) as ActivityType | undefined,
      status: (statusFilter.value || undefined) as ActivityStatus | undefined
    })
  } catch (error: any) {
    appStore.showError(error?.message || t('activity.loadFailed'))
  } finally {
    loading.value = false
  }
}

const loadGroups = async () => {
  try {
    const all = await adminAPI.groups.getAll()
    groups.value = all.filter((g) => g.status === 'active')
  } catch (error) {
    console.error('Failed to load groups:', error)
  }
}

onMounted(() => {
  void loadGroups()
  void loadActivities()
})
</script>
