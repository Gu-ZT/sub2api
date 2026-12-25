<template>
  <div class="card">
    <div
      class="flex flex-wrap items-start justify-between gap-3 border-b border-gray-100 px-6 py-4 dark:border-dark-700"
    >
      <div>
        <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
          鹈鹕测智 · 全局裁判与提示词配置
        </h2>
        <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
          配置用于视觉评估「鹈鹕骑自行车」SVG 作品的全局裁判模型、提示词、参考图与数据保留策略
        </p>
      </div>
      <router-link to="/pelican-showcase" class="btn btn-secondary btn-sm">
        前往鹈鹕测智展示页
      </router-link>
    </div>

    <div class="p-6">
      <div v-if="loading" class="flex items-center justify-center py-12">
        <LoadingSpinner size="md" />
      </div>

      <div v-else class="space-y-5">
        <Alert type="info">
          裁判接口固定使用 OpenAI Responses API 格式，要求裁判模型仅返回包含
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

        <!-- Token Limits: Test Model & Judge Model -->
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <Input
            v-model="testContextSizeStr"
            type="number"
            label="测试模型上下文大小"
            hint="默认 32768（范围 1024 - 2000000）"
          />
          <Input
            v-model="testMaxOutputTokensStr"
            type="number"
            label="测试模型最大输出 Token"
            hint="默认 8192（范围 256 - 131072）"
          />
          <Input
            v-model="judgeContextSizeStr"
            type="number"
            label="裁判模型上下文大小"
            hint="默认 128000（范围 1024 - 2000000）"
          />
          <Input
            v-model="judgeMaxOutputTokensStr"
            type="number"
            label="裁判模型最大输出 Token"
            hint="默认 2048（范围 128 - 65536）"
          />
        </div>

        <TextArea
          v-model="form.test_prompt"
          label="测试提示词（鹈鹕 SVG 模式发给待测账号）"
          :rows="2"
          placeholder="生成一个 SVG ，内容是一只鹈鹕在骑自行车"
        />

        <TextArea
          v-model="form.ciallo_prompt"
          label="Ciallo 测智提示词（Ciallo 模式发给待测账号）"
          :rows="2"
          placeholder="Ciallo"
          hint="若模型完整回复未命中下方任意匹配条件，则直接判定为降智并禁用（无需裁判模型）"
        />

        <TextArea
          v-model="form.ciallo_match_rules"
          label="Ciallo 测智匹配条件（每行一条规则，任意命中一条即通过）"
          :rows="3"
          :placeholder="DEFAULT_CIALLO_MATCH_RULES"
          hint="每行一个条件，任意匹配一行即算通过；一行内可用分号（; 或 ；）分隔多个条件，必须全部包含才算该行通过。留空则恢复默认条件。"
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

        <div class="flex justify-end border-t border-gray-100 pt-4 dark:border-dark-700">
          <Button variant="primary" :loading="saving" @click="handleSave">
            保存鹈鹕测智配置
          </Button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Alert, Button } from '@dsh-plugin/dsh-ui-components-vue'
import Input from '@/components/common/Input.vue'
import TextArea from '@/components/common/TextArea.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { pelicanAPI } from '@/api/pelican'
import { useAppStore } from '@/stores'

const DEFAULT_CIALLO_MATCH_RULES = 'Ciallo～(∠・ω< )⌒☆\nCiallo～(∠・ω< )⌒★'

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
  ciallo_prompt: 'Ciallo',
  ciallo_match_rules: DEFAULT_CIALLO_MATCH_RULES,
  judge_prompt: ''
})
const retentionPerGroupStr = ref('20')
const retentionDaysStr = ref('7')
const testContextSizeStr = ref('32768')
const testMaxOutputTokensStr = ref('8192')
const judgeContextSizeStr = ref('128000')
const judgeMaxOutputTokensStr = ref('2048')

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
      ciallo_prompt: cfg.ciallo_prompt || 'Ciallo',
      ciallo_match_rules: cfg.ciallo_match_rules || DEFAULT_CIALLO_MATCH_RULES,
      judge_prompt: cfg.judge_prompt || ''
    }
    retentionPerGroupStr.value = String(cfg.retention_per_group || 20)
    retentionDaysStr.value = String(cfg.retention_days || 7)
    testContextSizeStr.value = String(cfg.test_context_size || 32768)
    testMaxOutputTokensStr.value = String(cfg.test_max_output_tokens || 8192)
    judgeContextSizeStr.value = String(cfg.judge_context_size || 128000)
    judgeMaxOutputTokensStr.value = String(cfg.judge_max_output_tokens || 2048)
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
    const submittedKey = form.value.api_key.trim()
    const saved = await pelicanAPI.updateJudgeConfig({
      base_url: form.value.base_url.trim(),
      api_key: submittedKey || undefined,
      model: form.value.model.trim(),
      reference_image: form.value.reference_image.trim(),
      test_prompt: form.value.test_prompt.trim(),
      ciallo_prompt: form.value.ciallo_prompt.trim(),
      ciallo_match_rules: form.value.ciallo_match_rules.trim(),
      judge_prompt: form.value.judge_prompt.trim(),
      retention_per_group: Number(retentionPerGroupStr.value) || 20,
      retention_days: Number(retentionDaysStr.value) || 7,
      test_context_size: Number(testContextSizeStr.value) || 32768,
      test_max_output_tokens: Number(testMaxOutputTokensStr.value) || 8192,
      judge_context_size: Number(judgeContextSizeStr.value) || 128000,
      judge_max_output_tokens: Number(judgeMaxOutputTokensStr.value) || 2048
    })
    form.value.ciallo_match_rules = saved.ciallo_match_rules || DEFAULT_CIALLO_MATCH_RULES
    if (submittedKey) {
      apiKeyConfigured.value = true
      form.value.api_key = ''
    }
    appStore.showSuccess('鹈鹕测智全局配置已保存')
  } catch (err: any) {
    appStore.showError(err?.message || '保存配置失败')
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  loadConfig()
})
</script>
