<template>
  <div class="dsh-full-width w-full">
    <Label v-if="label" :for="id" :required="required" class="mb-1.5 block text-sm font-medium">
      {{ label }}
    </Label>

    <DshInput
      ref="inputRef"
      :model-value="normalizedValue"
      :disabled="disabled"
      :readonly="readonly"
      :error="Boolean(error)"
      :placeholder="placeholderText"
      :input-attrs="nativeInputAttrs"
      @update:model-value="onUpdate"
      @change="onChange"
      @blur="emit('blur', $event)"
      @focus="emit('focus', $event)"
      @press-enter="emit('enter', $event)"
    >
      <template v-if="$slots.prefix" #prefix>
        <slot name="prefix" />
      </template>
      <template v-if="$slots.suffix" #suffix>
        <slot name="suffix" />
      </template>
    </DshInput>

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
  Input as DshInput,
  Label,
  FieldError,
  Description
} from '@dsh-plugin/dsh-ui-components-vue'

interface Props {
  modelValue: string | number | null | undefined
  type?: string
  label?: string
  placeholder?: string
  disabled?: boolean
  required?: boolean
  readonly?: boolean
  error?: string
  hint?: string
  id?: string
  autocomplete?: string
}

const props = withDefaults(defineProps<Props>(), {
  type: 'text',
  disabled: false,
  required: false,
  readonly: false
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
  (e: 'change', value: string): void
  (e: 'blur', event: FocusEvent): void
  (e: 'focus', event: FocusEvent): void
  (e: 'enter', event: KeyboardEvent): void
}>()

const inputRef = ref<InstanceType<typeof DshInput> | null>(null)
const placeholderText = computed(() => props.placeholder || '')
const normalizedValue = computed(() =>
  props.modelValue === null || props.modelValue === undefined ? '' : String(props.modelValue)
)

const nativeInputAttrs = computed(() => ({
  id: props.id,
  type: props.type,
  required: props.required || undefined,
  autocomplete: props.autocomplete
}))

const onUpdate = (value: string) => {
  emit('update:modelValue', value)
}

const onChange = (value: string) => {
  emit('change', value)
}

defineExpose({
  focus: () => inputRef.value?.focus?.(),
  select: () => {
    const el = (inputRef.value as unknown as { $el?: HTMLElement } | null)?.$el?.querySelector('input')
    el?.select()
  }
})
</script>
