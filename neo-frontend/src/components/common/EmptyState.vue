<template>
  <div class="empty-state py-10">
    <DshEmptyState>
      <template #image>
        <div
          class="mx-auto mb-3 flex h-16 w-16 items-center justify-center rounded-2xl bg-gray-100/80 dark:bg-dark-800/80"
        >
          <slot name="icon">
            <component v-if="icon" :is="icon" class="empty-state-icon h-8 w-8" aria-hidden="true" />
            <svg
              v-else
              class="empty-state-icon h-8 w-8"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
              stroke-width="1.5"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                d="M20 13V6a2 2 0 00-2-2H6a2 2 0 00-2 2v7m16 0v5a2 2 0 01-2 2H6a2 2 0 01-2-2v-5m16 0h-2.586a1 1 0 00-.707.293l-2.414 2.414a1 1 0 01-.707.293h-3.172a1 1 0 01-.707-.293l-2.414-2.414A1 1 0 006.586 13H4"
              />
            </svg>
          </slot>
        </div>
      </template>

      <div class="space-y-1.5">
        <h3 class="empty-state-title text-base font-semibold text-gray-900 dark:text-white">
          {{ displayTitle }}
        </h3>
        <p v-if="description || message" class="empty-state-description text-sm text-gray-500 dark:text-dark-400">
          {{ description || message }}
        </p>
      </div>
    </DshEmptyState>

    <div v-if="actionText || $slots.action" class="mt-5 flex justify-center">
      <slot name="action">
        <RouterLink v-if="actionText && actionTo" :to="actionTo">
          <Button variant="primary">
            <template v-if="actionIcon" #icon>
              <Icon name="plus" size="sm" />
            </template>
            {{ actionText }}
          </Button>
        </RouterLink>
        <Button v-else-if="actionText" variant="primary" @click="$emit('action')">
          <template v-if="actionIcon" #icon>
            <Icon name="plus" size="sm" />
          </template>
          {{ actionText }}
        </Button>
      </slot>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Component } from 'vue'
import { Button, EmptyState as DshEmptyState } from '@dsh-plugin/dsh-ui-components-vue'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()

interface Props {
  icon?: Component | string
  title?: string
  description?: string
  actionText?: string
  actionTo?: string | object
  actionIcon?: boolean
  message?: string
}

const props = withDefaults(defineProps<Props>(), {
  description: '',
  actionIcon: true
})

const displayTitle = computed(() => props.title || t('common.noData'))

defineEmits(['action'])
</script>
