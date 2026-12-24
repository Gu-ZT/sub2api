<template>
  <div class="dsh-full-width w-full">
    <DshInput
      :model-value="modelValue"
      :placeholder="placeholder"
      allow-clear
      @update:model-value="handleInput"
      @clear="handleInput('')"
    >
      <template #prefix>
        <Icon name="search" size="sm" class="text-gray-400" />
      </template>
    </DshInput>
  </div>
</template>

<script setup lang="ts">
import { useDebounceFn } from '@vueuse/core'
import { Input as DshInput } from '@dsh-plugin/dsh-ui-components-vue'
import Icon from '@/components/icons/Icon.vue'

const props = withDefaults(defineProps<{
  modelValue: string
  placeholder?: string
  debounceMs?: number
}>(), {
  placeholder: 'Search...',
  debounceMs: 300
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
  (e: 'search', value: string): void
}>()

const debouncedEmitSearch = useDebounceFn((value: string) => {
  emit('search', value)
}, props.debounceMs)

function handleInput(value: string) {
  emit('update:modelValue', value)
  debouncedEmitSearch(value)
}
</script>
