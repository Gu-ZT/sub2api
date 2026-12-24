<template>
  <BaseDialog
    :show="show"
    title="鹈鹕测智 · 全局裁判与提示词配置"
    width="wide"
    @close="emit('close')"
  >
    <div v-if="loading" class="flex items-center justify-center py-12">
      <LoadingSpinner size="md" />
    </div>

    <form v-else class="space-y-5" @submit.prevent="handleSave">
      <Alert type="info">
        裁判接口固定使用 OpenAI Responses API 格式（上下文上限 128k，最大输出 2048 tokens），要求裁判模型仅返回包含
        <code class="font-mono">disable: bool</code> 与 <code class="font-mono">reson / reason: string</code> 的 JSON。
      </Alert>

      <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
        <Input
          v-model="form.base_url"
          label="裁判模型 Base URL"
          placeholder="https://api.openai.com/v1"
          hint="自动拼接 /responses（若已含 /responses 则直接使用）"
          required
        />
        <Input
          v-model="form.model"
          label="裁判模型 ID"
          placeholder="例如 gpt-5.2 / gpt-4.1"
          required
        />
      </div>

      <Input
        v-model="form.api_key"
        type="password"
        label="裁判模型 API Key"
        :placeholder="apiKeyConfigured ? '已配置（留空则保持不变）' : 'sk-...'"
        :hint="apiKeyConfigured ? '当前已安全保存 API Key，仅在需要更换时填写' : '用于鉴权裁判模型的 Bearer Token'"
      />

      <TextArea
        v-model="form.test_prompt"
        label="测试提示词（发给待测账号）"
        :rows="2"
        placeholder="生成一个 SVG ，内容是一只鹈鹕在骑自行车"
      />

      <TextArea
        v-model="form.judge_prompt"
        label="裁判提示词（发给裁判模型）"
        :rows="5"
        placeholder="请对比参考图与 SVG 渲染截图，仅返回包含 disable 与 reson 字段的 JSON"
      />

      <!-- Reference Image Upload / URL -->
      <div class="space-y-2">
        <label class="block text-sm font-medium text-gray-800 dark:text-gray-200">
          参考图（上传图片或填写图片 URL / Data URL）
        </label>
        <div class="flex flex-col gap-3 sm:flex-row sm:items-center">
          <div class="flex-1">
            <Input
              v-model="form.reference_image"
              placeholder="https://... 或点击右侧上传图片"
            />
          </div>
          <label class="inline-flex cursor-pointer">
            <input
              type="file"
              accept="image/*"
              class="hidden"
              @change="handleFileUpload"
            />
            <span class="btn btn-secondary">上传参考图</span>
          </label>
          <Button
            v-if="form.reference_image"
            variant="ghost"
            size="sm"
            @click="form.reference_image = ''"
          >
            清除
          </Button>
        </div>
        <div
          v-if="form.reference_image"
          class="mt-2 flex items-center justify-center overflow-hidden rounded-xl border border-gray-200 bg-gray-50 p-3 dark:border-dark-700 dark:bg-dark-900"
        >
          <img
            :src="form.reference_image"
            alt="Reference Preview"
            class="max-h-44 rounded-lg object-contain"
          />
        </div>
      </div>

      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <Input
          v-model="retentionPerGroupStr"
          type="number"
          label="每组保留最近张数"
          hint="默认 20 张（最大 100）"
        />
        <Input
          v-model="retentionDaysStr"
          type="number"
          label="自动清理天数"
          hint="默认 7 天（最大 90）"
        />
      </div>
    </form>

    <template #footer>
      <div class="flex justify-end gap-2.5">
        <Button variant="secondary" @click="emit('close')">取消</Button>
        <Button variant="primary" :loading="saving" @click="handleSave">保存配置</Button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { Alert, Button } from '@dsh-plugin/dsh-ui-components-vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Input from '@/components/common/Input.vue'
import TextArea from '@/components/common/TextArea.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { pelicanAPI } from '@/api/pelican'
import { useAppStore } from '@/stores'

const props = defineProps<{
  show: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'saved'): void
}>()

const appStore = useAppStore()
const loading = ref(false)
const saving = ref(false)
const apiKeyConfigured = ref(false)

const form = ref({
  base_url: '',
  api_key: '',
  model: '',
  reference_image: '',
  test_prompt: '生成一个 SVG ，内容是一只鹈鹕在骑自行车',
  judge_prompt: ''
})
const retentionPerGroupStr = ref('20')
const retentionDaysStr = ref('7')

async function loadConfig() {
  loading.value = true
  try {
    const cfg = await pelicanAPI.getJudgeConfig()
    apiKeyConfigured.value = Boolean(cfg.api_key_configured)
    form.value = {
      base_url: cfg.base_url || '',
      api_key: '',
      model: cfg.model || '',
      reference_image: cfg.reference_image || '',
      test_prompt: cfg.test_prompt || '生成一个 SVG ，内容是一只鹈鹕在骑自行车',
      judge_prompt: cfg.judge_prompt || ''
    }
    retentionPerGroupStr.value = String(cfg.retention_per_group || 20)
    retentionDaysStr.value = String(cfg.retention_days || 7)
  } catch (err: any) {
    appStore.showError(err?.message || '加载鹈鹕裁判配置失败')
  } finally {
    loading.value = false
  }
}

function handleFileUpload(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  if (file.size > 4 * 1024 * 1024) {
    appStore.showError('参考图大小不能超过 4MB')
    return
  }
  const reader = new FileReader()
  reader.onload = () => {
    if (typeof reader.result === 'string') {
      form.value.reference_image = reader.result
    }
  }
  reader.readAsDataURL(file)
}

async function handleSave() {
  saving.value = true
  try {
    await pelicanAPI.updateJudgeConfig({
      base_url: form.value.base_url.trim(),
      api_key: form.value.api_key.trim() || undefined,
      model: form.value.model.trim(),
      reference_image: form.value.reference_image.trim(),
      test_prompt: form.value.test_prompt.trim(),
      judge_prompt: form.value.judge_prompt.trim(),
      retention_per_group: Number(retentionPerGroupStr.value) || 20,
      retention_days: Number(retentionDaysStr.value) || 7
    })
    appStore.showSuccess('鹈鹕测智全局配置已保存')
    emit('saved')
    emit('close')
  } catch (err: any) {
    appStore.showError(err?.message || '保存配置失败')
  } finally {
    saving.value = false
  }
}

watch(
  () => props.show,
  (visible) => {
    if (visible) {
      loadConfig()
    }
  }
)
</script>
