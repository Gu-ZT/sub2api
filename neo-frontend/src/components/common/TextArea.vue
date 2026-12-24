<template>
  <div class="dsh-full-width w-full">
    <Label v-if="label" :for="id" :required="required" class="mb-1.5 block text-sm font-medium">
      {{ label }}
    </Label>

    <DshTextArea
      ref="textAreaRef"
      :model-value="normalizedValue"
      :disabled="disabled"
      :readonly="readonly"
      :error="Boolean(error)"
      :placeholder="placeholderText"
      :auto-size="autoSizeConfig"
      :textarea-attrs="nativeTextAreaAttrs"
      @update:model-value="onUpdate"
      @change="onChange"
      @blur="emit('blur', $event)"
      @focus="emit('focus', $event)"
    />

    <FieldError v-if="error" class="mt-1.5 block text-xs">
      {{ error }}
    </FieldError>
    <Description v-else-if="hint" class="mt-1.5 block text-xs">
      {{ hint }}
    </Description>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  TextArea as DshTextArea,
  Label,
  FieldError,
  Description
} from '@dsh-plugin/dsh-ui-components-vue'

interface Props {
  modelValue: string | null | undefined
  label?: string
  placeholder?: string
  disabled?: boolean
  required?: boolean
  readonly?: boolean
  error?: string
  hint?: string
  id?: string
  rows?: number | string
}

const props = withDefaults(defineProps<Props>(), {
  disabled: false,
  required: false,
  readonly: false,
  rows: 3
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
  (e: 'change', value: string): void
  (e: 'blur', event: FocusEvent): void
  (e: 'focus', event: FocusEvent): void
}>()

const textAreaRef = ref<InstanceType<typeof DshTextArea> | null>(null)
const placeholderText = computed(() => props.placeholder || '')
const normalizedValue = computed(() => props.modelValue ?? '')

const autoSizeConfig = computed(() => {
  const minRows = Number(props.rows) || 3
  return { minRows }
})

const nativeTextAreaAttrs = computed(() => ({
  id: props.id,
  required: props.required || undefined
}))

const onUpdate = (value: string) => {
  emit('update:modelValue', value)
}

const onChange = (value: string) => {
  emit('change', value)
}

defineExpose({
  focus: () => textAreaRef.value?.focus?.(),
  select: () => {
    const el = (textAreaRef.value as unknown as { $el?: HTMLElement } | null)?.$el?.querySelector('textarea')
    el?.select()
  }
})
</script>
