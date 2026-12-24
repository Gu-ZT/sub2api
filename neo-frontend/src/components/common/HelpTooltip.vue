<script setup lang="ts">
import { Popover } from '@dsh-plugin/dsh-ui-components-vue'
import DshOverlaySafe from './DshOverlaySafe.vue'

withDefaults(defineProps<{
  content?: string
  trigger?: 'hover' | 'click'
  widthClass?: string
}>(), {
  trigger: 'hover',
  widthClass: 'w-64'
})
</script>

<template>
  <DshOverlaySafe>
    <Popover :trigger="trigger" position="top">
      <span class="group relative ml-1 inline-flex cursor-help items-center align-middle">
        <slot name="trigger">
          <svg
            class="h-4 w-4 text-gray-400 transition-colors hover:text-primary-600 dark:text-gray-500 dark:hover:text-primary-400"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
            stroke-width="2"
          >
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
            />
          </svg>
        </slot>
      </span>
      <template #content>
        <div :class="['text-xs leading-relaxed', widthClass]">
          <slot>{{ content }}</slot>
        </div>
      </template>
    </Popover>
  </DshOverlaySafe>
</template>
