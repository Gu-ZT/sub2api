<template>
  <div class="rounded-2xl border border-gray-200 bg-gray-50/70 p-4 dark:border-dark-700 dark:bg-dark-800/50">
    <div class="flex items-center justify-between gap-3">
      <div>
        <h4 class="text-sm font-semibold text-gray-900 dark:text-white">
          鹈鹕测智（定时抽测）
        </h4>
        <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
          按带抖动的时间间隔，衰减加权随机抽取该分组账号执行「鹈鹕骑自行车」SVG 测智与裁判自动禁用
        </p>
      </div>
      <Toggle v-model="config.enabled" />
    </div>

    <div v-if="loading" class="mt-3 flex items-center gap-2 text-xs text-gray-500">
      <LoadingSpinner size="sm" />
      <span>加载配置中…</span>
    </div>

    <div v-else-if="config.enabled" class="mt-4 space-y-3 border-t border-gray-200/80 pt-4 dark:border-dark-700">
      <div class="space-y-1.5">
        <label class="block text-xs font-medium text-gray-700 dark:text-gray-300">
          测智模式
        </label>
        <Select
          v-model="config.mode"
          :options="modeOptions"
        />
        <p class="text-[11px] text-gray-500 dark:text-dark-400">
          {{ config.mode === 'ciallo' ? 'Ciallo 测智：无需裁判模型，直接检查回复是否包含完整「Ciallo～(∠・ω< )⌒★」' : '鹈鹕 SVG 测智：生成「鹈鹕骑自行车」SVG 并交由全局裁判模型评估' }}
        </p>
      </div>

      <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
        <Input
          v-model="intervalStr"
          type="number"
          label="测试间隔（分钟）"
          hint="默认 120 分钟（最小 5）"
        />
        <Input
          v-model="jitterStr"
          type="number"
          label="随机抖动（%）"
          hint="0–50%，如 20% 表示 ±20%"
        />
        <Input
          v-model="sampleCountStr"
          type="number"
          label="每次随机抽测账号数"
          hint="已测账号权重自动衰减"
        />
      </div>

      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <Input
          v-model="config.model_id"
          label="测试模型 ID（可选）"
          placeholder="留空则使用平台默认测试模型"
        />
        <Input
          v-model="config.reasoning_effort"
          label="思考强度标注（可选）"
          placeholder="如 low / medium / high"
        />
      </div>
    </div>

    <div class="mt-4 flex flex-wrap items-center justify-between gap-2 border-t border-gray-200/70 pt-3 dark:border-dark-700">
      <span class="text-xs text-gray-500 dark:text-dark-400">
        {{ config.last_run_at ? `上次执行：${formatDateTime(config.last_run_at)}` : '尚未执行过鹈鹕测智' }}
      </span>
      <div class="flex items-center gap-2">
        <Button
          v-if="config.enabled"
          variant="secondary"
          size="sm"
          :loading="running"
          @click="handleRunNow"
        >
          立即抽测一次
        </Button>
        <Button
          variant="primary"
          size="sm"
          :loading="saving"
          @click="handleSave"
        >
          保存测智配置
        </Button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { Button } from '@dsh-plugin/dsh-ui-components-vue'
import Input from '@/components/common/Input.vue'
import Select from '@/components/common/Select.vue'
import Toggle from '@/components/common/Toggle.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { pelicanAPI, type PelicanGroupConfig } from '@/api/pelican'
import { useAppStore } from '@/stores'
import { formatDateTime } from '@/utils/format'

const props = defineProps<{
  groupId: number
}>()

const appStore = useAppStore()
const loading = ref(false)
const saving = ref(false)
const running = ref(false)

const modeOptions = [
  { value: 'pelican', label: '鹈鹕 SVG 测智（裁判模型评估）' },
  { value: 'ciallo', label: 'Ciallo 测智（直接字符串匹配）' }
]

const config = ref<PelicanGroupConfig>({
  group_id: props.groupId,
  enabled: false,
  mode: 'pelican',
  interval_minutes: 120,
  jitter_percent: 20,
  sample_count: 2,
  model_id: '',
  reasoning_effort: ''
})
const intervalStr = ref('120')
const jitterStr = ref('20')
const sampleCountStr = ref('2')

async function load() {
  if (!props.groupId) return
  loading.value = true
  try {
    const data = await pelicanAPI.getGroupConfig(props.groupId)
    config.value = {
      ...data,
      mode: data.mode === 'ciallo' ? 'ciallo' : 'pelican'
    }
    intervalStr.value = String(data.interval_minutes || 120)
    jitterStr.value = String(data.jitter_percent ?? 20)
    sampleCountStr.value = String(data.sample_count || 2)
  } catch {
    // Keep defaults if not yet configured
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  saving.value = true
  try {
    const saved = await pelicanAPI.updateGroupConfig(props.groupId, {
      enabled: config.value.enabled,
      mode: config.value.mode === 'ciallo' ? 'ciallo' : 'pelican',
      interval_minutes: Math.max(5, Number(intervalStr.value) || 120),
      jitter_percent: Math.min(50, Math.max(0, Number(jitterStr.value) || 0)),
      sample_count: Math.min(20, Math.max(1, Number(sampleCountStr.value) || 1)),
      model_id: config.value.model_id.trim(),
      reasoning_effort: config.value.reasoning_effort.trim()
    })
    config.value = saved
    appStore.showSuccess('分组鹈鹕测智配置已保存')
  } catch (err: any) {
    appStore.showError(err?.message || '保存分组鹈鹕测智配置失败')
  } finally {
    saving.value = false
  }
}

async function handleRunNow() {
  running.value = true
  try {
    const res = await pelicanAPI.runGroupBenchmark(props.groupId)
    appStore.showSuccess(`已完成抽测，新增 ${res.count} 条结果`)
    await load()
  } catch (err: any) {
    appStore.showError(err?.message || '触发抽测失败')
  } finally {
    running.value = false
  }
}

watch(
  () => props.groupId,
  () => {
    load()
  },
  { immediate: true }
)
</script>
