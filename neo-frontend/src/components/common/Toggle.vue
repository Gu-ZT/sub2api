<template>
  <Switch
    :model-value="modelValue"
    :disabled="disabled"
    @update:model-value="handleChange"
  />
</template>

<script setup lang="ts">
import { Switch } from '@dsh-plugin/dsh-ui-components-vue'

defineProps<{
  modelValue: boolean
  disabled?: boolean
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
}>()

function handleChange(value: string | number | boolean) {
  emit('update:modelValue', Boolean(value))
}
</script>
