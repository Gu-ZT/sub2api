<template>
  <Tag :color="tagColor" size="small" class="inline-flex items-center gap-1.5 rounded-full">
    <span :class="['inline-block h-1.5 w-1.5 rounded-full', dotClass]"></span>
    <span>{{ label }}</span>
  </Tag>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Tag } from '@dsh-plugin/dsh-ui-components-vue'

const props = defineProps<{
  status: string
  label: string
}>()

const tagColor = computed(() => {
  switch (props.status) {
    case 'active':
    case 'success':
      return 'green'
    case 'disabled':
    case 'inactive':
    case 'warning':
      return 'orange'
    case 'error':
    case 'danger':
      return 'red'
    default:
      return 'gray'
  }
})

const dotClass = computed(() => {
  switch (props.status) {
    case 'active':
    case 'success':
      return 'bg-emerald-500'
    case 'disabled':
    case 'inactive':
    case 'warning':
      return 'bg-amber-500'
    case 'error':
    case 'danger':
      return 'bg-red-500'
    default:
      return 'bg-gray-400'
  }
})
</script>
